// Package units is a unit converter without a screen.
package units

// Unit is something to measure in.
type Unit struct {
	Name   string
	Symbol string  // only one in its category has it, and saved data goes by it
	Size   float64 // compared to the other units; not used for temperatures
}

// Category is a kind of units that can be converted into each other.
type Category struct {
	Name     string
	Units    []Unit
	from, to string // the symbols to start with
	// Negative values make sense. That is so for temperatures, which are also
	// the only units that don't all start at the same zero.
	Negative bool
}

// The sizes are exact, not rounded, except that a month and a year are
// averages. They come from:
//
//   - The international yard and pound agreement of 1959: a yard is 0.9144 m
//     and a pound 0.45359237 kg.
//   - NIST Handbook 44, appendix C, for what is made from those: a US gallon is
//     231 cubic inches and an acre 4840 square yards. It has the cooking units
//     too, of which 16 tablespoons or 48 teaspoons are a cup.
//   - The UK's Weights and Measures Act 1985: a gallon is 4.54609 l.
//   - The SI brochure, 9th edition, for metric units, the nautical mile and the
//     electronvolt.
//   - NIST SP 811, appendix B, for the thermochemical calorie, 4.184 J, the
//     Btu (IT), 1055.05585262 J, the atmosphere, 101325 Pa, the standard
//     gravity, 9.80665 m/s², and mercury with a density of 13595.1 kg/m³.
//   - The IAU for the light year: 365.25 days at 299792458 m/s.
//   - IEC 80000-13 for KiB and so on, which are powers of 1024.
//
// Metric cooking units are 5, 15 and 250 ml.
const (
	inch = 0.0254 // in meters
	foot = 12 * inch
	yard = 3 * foot
	mile = 1760 * yard

	pound   = 0.45359237 // in kilograms
	gravity = 9.80665

	cubicInch = inch * inch * inch * 1000 // in liters
	gallon    = 231 * cubicInch
	imperial  = 4.54609

	minute = 60 // in seconds
	hour   = 60 * minute
	day    = 24 * hour
	year   = 365.2425 * day // the Gregorian calendar's average

	mercury = 13.5951 * gravity // a millimeter of it, in pascals
)

// Categories are all there are. Their order can change, but Save goes by
// their names.
var Categories = [...]Category{
	{Name: "Length", from: "in", to: "cm", Units: []Unit{
		{"Micrometers", "µm", 1e-6},
		{"Millimeters", "mm", 0.001},
		{"Centimeters", "cm", 0.01},
		{"Meters", "m", 1},
		{"Kilometers", "km", 1000},
		{"Inches", "in", inch},
		{"Feet", "ft", foot},
		{"Yards", "yd", yard},
		{"Miles", "mi", mile},
		{"Nautical miles", "nmi", 1852},
		{"Light years", "ly", 299792458 * 365.25 * day},
	}},
	{Name: "Weight", from: "lb", to: "kg", Units: []Unit{
		{"Milligrams", "mg", 1e-6},
		{"Grams", "g", 0.001},
		{"Kilograms", "kg", 1},
		{"Metric tons", "t", 1000},
		{"Ounces", "oz", pound / 16},
		{"Pounds", "lb", pound},
		{"Stones", "st", 14 * pound},
		{"US tons", "US ton", 2000 * pound},
		{"Imperial tons", "long ton", 2240 * pound},
	}},
	{Name: "Temperature", from: "°F", to: "°C", Negative: true, Units: []Unit{
		{Name: "Celsius", Symbol: "°C"},
		{Name: "Fahrenheit", Symbol: "°F"},
		{Name: "Kelvin", Symbol: "K"},
	}},
	{Name: "Volume", from: "cup", to: "ml", Units: []Unit{
		{"Milliliters", "ml", 0.001},
		{"Deciliters", "dl", 0.1},
		{"Liters", "l", 1},
		{"Cubic meters", "m³", 1000},
		{"US teaspoons", "tsp", gallon / 768},
		{"US tablespoons", "tbsp", gallon / 256},
		{"US fluid ounces", "fl oz", gallon / 128},
		{"US cups", "cup", gallon / 16},
		{"US pints", "pt", gallon / 8},
		{"US quarts", "qt", gallon / 4},
		{"US gallons", "gal", gallon},
		{"Metric teaspoons", "5 ml", 0.005},
		{"Metric tablespoons", "15 ml", 0.015},
		{"Metric cups", "250 ml", 0.25},
		{"Imperial fl. ounces", "imp fl oz", imperial / 160},
		{"Imperial pints", "imp pt", imperial / 8},
		{"Imperial gallons", "imp gal", imperial},
		{"Cubic inches", "in³", cubicInch},
		{"Cubic feet", "ft³", 1728 * cubicInch},
	}},
	{Name: "Area", from: "ft²", to: "m²", Units: []Unit{
		{"Square centimeters", "cm²", 0.0001},
		{"Square meters", "m²", 1},
		{"Hectares", "ha", 10000},
		{"Square kilometers", "km²", 1e6},
		{"Square inches", "in²", inch * inch},
		{"Square feet", "ft²", foot * foot},
		{"Square yards", "yd²", yard * yard},
		{"Acres", "ac", 4840 * yard * yard},
		{"Square miles", "mi²", mile * mile},
	}},
	{Name: "Speed", from: "mph", to: "km/h", Units: []Unit{
		{"Meters per second", "m/s", 1},
		{"Kilometers per hour", "km/h", 1000.0 / hour},
		{"Miles per hour", "mph", mile / hour},
		{"Feet per second", "ft/s", foot},
		{"Knots", "kn", 1852.0 / hour},
	}},
	{Name: "Time", from: "h", to: "min", Units: []Unit{
		{"Microseconds", "µs", 1e-6},
		{"Milliseconds", "ms", 0.001},
		{"Seconds", "s", 1},
		{"Minutes", "min", minute},
		{"Hours", "h", hour},
		{"Days", "d", day},
		{"Weeks", "wk", 7 * day},
		{"Months, on average", "mo", year / 12},
		{"Years, on average", "yr", year},
	}},
	{Name: "Data", from: "GB", to: "GiB", Units: []Unit{
		{"Bits", "bit", 1.0 / 8},
		{"Kilobits", "kbit", 1e3 / 8},
		{"Megabits", "Mbit", 1e6 / 8},
		{"Gigabits", "Gbit", 1e9 / 8},
		{"Bytes", "B", 1},
		{"Kilobytes", "kB", 1e3},
		{"Megabytes", "MB", 1e6},
		{"Gigabytes", "GB", 1e9},
		{"Terabytes", "TB", 1e12},
		{"Kibibytes", "KiB", 1 << 10},
		{"Mebibytes", "MiB", 1 << 20},
		{"Gibibytes", "GiB", 1 << 30},
		{"Tebibytes", "TiB", 1 << 40},
	}},
	{Name: "Pressure", from: "psi", to: "bar", Units: []Unit{
		{"Pascals", "Pa", 1},
		{"Hectopascals", "hPa", 100},
		{"Kilopascals", "kPa", 1000},
		{"Megapascals", "MPa", 1e6},
		{"Millibars", "mbar", 100},
		{"Bars", "bar", 1e5},
		{"Pounds per sq. inch", "psi", pound * gravity / (inch * inch)},
		{"Atmospheres", "atm", 101325},
		{"Millimeters of mercury", "mmHg", mercury},
		{"Inches of mercury", "inHg", 25.4 * mercury},
	}},
	{Name: "Energy", from: "kcal", to: "kJ", Units: []Unit{
		{"Joules", "J", 1},
		{"Kilojoules", "kJ", 1000},
		{"Megajoules", "MJ", 1e6},
		{"Calories", "cal", 4.184},
		{"Kilocalories", "kcal", 4184},
		{"Watt hours", "Wh", hour},
		{"Kilowatt hours", "kWh", 1000 * hour},
		{"British thermal units", "Btu", 1055.05585262},
		{"Foot-pounds", "ft·lb", foot * pound * gravity},
		{"Electronvolts", "eV", 1.602176634e-19},
	}},
}

// find returns the number of the unit with a symbol, or -1.
func (c *Category) find(symbol string) int {
	for i := range c.Units {
		if c.Units[i].Symbol == symbol {
			return i
		}
	}
	return -1
}

// convert returns v in another unit. ok is false below absolute zero.
func (c *Category) convert(v float64, from, to int) (result float64, ok bool) {
	if c.Negative {
		return convertTemperature(v, c.Units[from].Symbol, c.Units[to].Symbol)
	}
	if from == to {
		return v, true
	}
	return v * c.Units[from].Size / c.Units[to].Size, true
}

func convertTemperature(v float64, from, to string) (result float64, ok bool) {
	const (
		zero = -273.15
		// noise is more than what is left of the rounding when a result should
		// be 0. No real result is that small.
		noise = 1e-9
	)
	celsius := v
	switch from {
	case "°F":
		celsius = (v - 32) * 5 / 9
	case "K":
		celsius = v + zero
	}
	if celsius < zero-noise {
		return 0, false
	}
	if from == to {
		return v, true
	}
	switch to {
	case "°C":
		v = celsius
	case "°F":
		v = celsius*9/5 + 32
	case "K":
		v = celsius - zero
	}
	if v < noise && v > -noise {
		v = 0
	}
	return v, true
}
