package prefs

import (
	"testing"

	"tinyutils/clock"
	"tinyutils/keep"
)

func TestRestart(t *testing.T) {
	keep.Use(&keep.Memory{})
	Load()
	if Now != (Prefs{}) || clock.ZoneIndex() != -1 {
		t.Error("the first start:", Now)
	}
	want := Prefs{Dark: true, TwelveHour: true, Zone: "São Paulo", SSID: "Café Größe", Password: "secret 123"}
	Now = want
	Save()
	keep.Flush()
	Now = Prefs{}
	Load()
	if Now != want || clock.Zones[clock.ZoneIndex()].Name != want.Zone {
		t.Error("after a restart:", Now)
	}
	Now.SSID, Now.Password = "", ""
	if err := SaveNow(); err != nil {
		t.Error(err)
	}
	Load()
	if Now.SSID != "" || !Now.Dark {
		t.Error("after forgetting:", Now)
	}
}

func TestDamaged(t *testing.T) {
	Now = Prefs{Zone: "Denver", SSID: "a", Password: "b"}
	b := encode()
	for n := range len(b) {
		if p, ok := decode(b[:n]); ok || p != (Prefs{}) {
			t.Errorf("%d bytes: %v", n, p)
		}
	}
}

func TestLongest(t *testing.T) {
	b := []byte{version, 0, 255}
	b = append(b, make([]byte, 600)...)
	if p, ok := decode(b); !ok || len(p.Zone) != 255 {
		t.Error(ok, len(p.Zone))
	}
}
