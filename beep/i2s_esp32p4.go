//go:build esp32p4

package beep

import (
	"device/esp"
	"errors"
	"machine"
	"runtime/volatile"
	"unsafe"
)

// This is the part of tinymusic's driver that starts the sound chip. It follows
// ESP-IDF 5.5.1 (i2s_ll.h, i2s_hal.c, i2s_common.c, ahb_dma_ll.h,
// gdma_hal_ahb_v2.c), from Espressif, under the Apache License 2.0.

// The pins, from the board's schematic and the maker's examples.
const (
	pinMCLK = machine.GPIO13
	pinBCLK = machine.GPIO12
	pinLRCK = machine.GPIO10
	pinData = machine.GPIO9  // to the codec
	pinAmp  = machine.GPIO11 // high turns the amplifier on

	rate = 24000 // frames a second; all the clocks come out even with it
)

var errI2S = errors.New("the I2S unit doesn't start")

func readCodec(reg byte) (byte, error) {
	var v [1]byte
	err := machine.I2C0.Tx(codecAddress, []byte{reg}, v[:])
	return v[0], err
}

func writeCodec(reg, value byte) error {
	return machine.I2C0.Tx(codecAddress, []byte{reg, value}, nil)
}

// Which inputs of the pin matrix the I2S unit's signals are, from
// gpio_sig_map.h.
const (
	signalBCLK = 25
	signalMCLK = 26
	signalLRCK = 27
	signalData = 28
)

func startI2S(first uint32) error {
	div, ok := dividerFor(rate)
	if !ok {
		return errI2S
	}
	clk, i2s := esp.HP_SYS_CLKRST, esp.I2S0

	// Power and clocks: i2s_ll_enable_bus_clock, i2s_ll_reset_register, and
	// i2s_hal_set_tx_clock with the crystal as the source.
	clk.SetSOC_CLK_CTRL2_REG_I2S0_APB_CLK_EN(1)
	esp.LP_AON_CLKRST.SetLP_AONCLKRST_HP_CLK_CTRL_LP_AONCLKRST_HP_PAD_I2S0_MCLK_EN(1)
	clk.SetHP_RST_EN2_REG_RST_EN_I2S0_APB(1)
	clk.SetHP_RST_EN2_REG_RST_EN_I2S0_APB(0)
	clk.SetPERI_CLK_CTRL13_REG_I2S0_TX_CLK_EN(1)
	clk.SetPERI_CLK_CTRL14_REG_I2S0_MST_CLK_SEL(1) // the pin gets the clock for sending
	clk.SetPERI_CLK_CTRL13_REG_I2S0_TX_CLK_SRC_SEL(0)
	// i2s_ll_tx_set_raw_clk_div: in this order, by way of a small divider.
	clk.SetPERI_CLK_CTRL13_REG_I2S0_TX_DIV_N(2)
	clk.SetPERI_CLK_CTRL14_REG_I2S0_TX_DIV_YN1(0)
	clk.SetPERI_CLK_CTRL14_REG_I2S0_TX_DIV_Y(1)
	clk.SetPERI_CLK_CTRL14_REG_I2S0_TX_DIV_Z(0)
	clk.SetPERI_CLK_CTRL13_REG_I2S0_TX_DIV_X(0)
	clk.SetPERI_CLK_CTRL14_REG_I2S0_TX_DIV_YN1(div.yn1)
	clk.SetPERI_CLK_CTRL14_REG_I2S0_TX_DIV_Z(div.z)
	clk.SetPERI_CLK_CTRL14_REG_I2S0_TX_DIV_Y(div.y)
	clk.SetPERI_CLK_CTRL13_REG_I2S0_TX_DIV_X(div.x)
	clk.SetPERI_CLK_CTRL13_REG_I2S0_TX_DIV_N(div.whole)
	i2s.SetTX_CONF_TX_BCK_DIV_NUM(mclk/bclk - 1)

	// The format: i2s_hal_std_set_tx_slot, "Philips" with two times 16 bits.
	resetTX()
	i2s.SetTX_CONF_TX_SLAVE_MOD(0)
	i2s.SetTX_CONF1_TX_BITS_MOD(15)
	i2s.SetTX_CONF1_TX_TDM_CHAN_BITS(15)
	i2s.SetTX_CONF_TX_MSB_SHIFT(1)
	i2s.SetTX_CONF1_TX_TDM_WS_WIDTH(15)
	i2s.SetTX_CONF_TX_MONO(0)
	i2s.SetTX_CONF_TX_CHAN_EQUAL(0)
	i2s.SetTX_TDM_CTRL_TX_TDM_TOT_CHAN_NUM(1)
	i2s.TX_TDM_CTRL.ReplaceBits(3, 0xFFFF, 0) // the first two channels
	i2s.SetTX_TDM_CTRL_TX_TDM_SKIP_MSK_EN(0)
	i2s.SetTX_CONF1_TX_HALF_SAMPLE_BITS(15)
	i2s.SetTX_CONF_TX_WS_IDLE_POL(0)
	i2s.SetTX_CONF_TX_BIT_ORDER(0)
	i2s.SetTX_CONF_TX_LEFT_ALIGN(1)
	i2s.SetTX_CONF_TX_BIG_ENDIAN(0)
	i2s.SetTX_CONF_TX_PDM_EN(0)
	i2s.SetTX_CONF_TX_TDM_EN(1)
	i2s.SetTX_PCM2PDM_CONF_PCM2PDM_CONV_EN(0)
	i2s.SetTX_CONF_SIG_LOOPBACK(0)

	route(pinMCLK, signalMCLK)
	route(pinBCLK, signalBCLK)
	route(pinLRCK, signalLRCK)
	route(pinData, signalData)

	// i2s_tx_channel_start.
	resetTX()
	startDMA(first)
	i2s.SetTX_CONF_TX_UPDATE(1)
	for wait := 0; i2s.TX_CONF.Get()&esp.I2S_TX_CONF_TX_UPDATE != 0; wait++ {
		if wait == 1_000_000 {
			return errI2S
		}
	}
	i2s.SetTX_CONF_TX_START(1)
	return nil
}

func resetTX() {
	esp.I2S0.SetTX_CONF_TX_RESET(1)
	esp.I2S0.SetTX_CONF_TX_RESET(0)
}

// route connects a pin to a signal.
func route(pin machine.Pin, signal uint32) {
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	at := unsafe.Add(unsafe.Pointer(&esp.GPIO.FUNC0_OUT_SEL_CFG), 4*uintptr(pin))
	(*volatile.Register32)(at).Set(signal)
}

// startDMA sends the circle of blocks to the I2S unit, over channel 0 of the
// AHB DMA. TinyGo doesn't use that one: the display has the DW DMA.
func startDMA(first uint32) {
	clk, dma, i2s := esp.HP_SYS_CLKRST, esp.AHB_DMA, esp.I2S0
	clk.SetSOC_CLK_CTRL1_REG_AHB_PDMA_SYS_CLK_EN(1)
	clk.SetHP_RST_EN1_REG_RST_EN_AHB_PDMA(1)
	clk.SetHP_RST_EN1_REG_RST_EN_AHB_PDMA(0)
	dma.SetMISC_CONF_CLK_EN(1)
	dma.SetINTR_MEM_START_ADDR(0x40000000) // what it may read, as in ESP-IDF
	dma.SetINTR_MEM_END_ADDR(0x4FFC0000)

	dma.SetOUT_CONF0_CH0_OUT_RST_CH0(1)
	dma.SetOUT_CONF0_CH0_OUT_RST_CH0(0)
	const i2s0 = 3 // SOC_GDMA_TRIG_PERIPH_I2S0
	dma.SetOUT_PERI_SEL_CH0_PERI_OUT_SEL_CH(i2s0)
	dma.SetOUT_PRI_CH0_TX_PRI_CH(0)
	i2s.SetTX_CONF_TX_FIFO_RESET(1)
	i2s.SetTX_CONF_TX_FIFO_RESET(0)
	dma.SetOUT_LINK_ADDR_CH0(first)
	dma.SetOUT_LINK_CH0_OUTLINK_START_CH(1)
}

func stopI2S() {
	esp.I2S0.SetTX_CONF_TX_START(0)
	esp.AHB_DMA.SetOUT_LINK_CH0_OUTLINK_STOP_CH(1)
}
