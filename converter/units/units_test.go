package units

import (
	"math"
	"testing"
)

func kind(t *testing.T, name string) *Category {
	t.Helper()
	i := named(name)
	if i < 0 {
		t.Fatal("no category", name)
	}
	return &Categories[i]
}

// known are equal amounts, from the places that units.go names or worked out
// by hand from the definitions.
var known = []struct {
	category string
	a        float64
	from     string
	b        float64
	to       string
}{
	{"Length", 1, "in", 2.54, "cm"},
	{"Length", 1, "mi", 1.609344, "km"},
	{"Length", 1, "yd", 0.9144, "m"},
	{"Length", 6, "ft", 72, "in"},
	{"Length", 1, "nmi", 1.852, "km"},
	{"Length", 1, "ly", 9460730472580.8, "km"},
	{"Length", 1, "mm", 1000, "µm"},
	{"Weight", 1, "lb", 453.59237, "g"},
	{"Weight", 1, "oz", 28.349523125, "g"},
	{"Weight", 1, "st", 14, "lb"},
	{"Weight", 1, "US ton", 907.18474, "kg"},
	{"Weight", 1, "long ton", 1016.0469088, "kg"},
	{"Weight", 1, "t", 1e9, "mg"},
	{"Temperature", 100, "°C", 212, "°F"},
	{"Temperature", -40, "°C", -40, "°F"},
	{"Temperature", 37, "°C", 98.6, "°F"},
	{"Temperature", 0, "K", -273.15, "°C"},
	{"Temperature", 0, "K", -459.67, "°F"},
	{"Temperature", 273.15, "K", 0, "°C"},
	{"Temperature", 273.15, "K", 32, "°F"},
	{"Volume", 1, "gal", 3.785411784, "l"},
	{"Volume", 1, "cup", 236.5882365, "ml"},
	{"Volume", 1, "tbsp", 14.78676478125, "ml"},
	{"Volume", 1, "tsp", 4.92892159375, "ml"},
	{"Volume", 1, "fl oz", 29.5735295625, "ml"},
	{"Volume", 1, "cup", 16, "tbsp"},
	{"Volume", 1, "tbsp", 3, "tsp"},
	{"Volume", 1, "qt", 2, "pt"},
	{"Volume", 1, "250 ml", 2.5, "dl"},
	{"Volume", 1, "15 ml", 3, "5 ml"},
	{"Volume", 1, "imp gal", 4.54609, "l"},
	{"Volume", 1, "imp pt", 568.26125, "ml"},
	{"Volume", 1, "imp fl oz", 28.4130625, "ml"},
	{"Volume", 1, "gal", 231, "in³"},
	{"Volume", 1, "ft³", 28.316846592, "l"},
	{"Volume", 1, "m³", 1000, "l"},
	{"Area", 1, "ac", 4046.8564224, "m²"},
	{"Area", 1, "ha", 10000, "m²"},
	{"Area", 1, "mi²", 640, "ac"},
	{"Area", 1, "ft²", 929.0304, "cm²"},
	{"Area", 1, "yd²", 1296, "in²"},
	{"Area", 1, "km²", 100, "ha"},
	{"Speed", 1, "mph", 1.609344, "km/h"},
	{"Speed", 1, "mph", 0.44704, "m/s"},
	{"Speed", 1, "kn", 1.852, "km/h"},
	{"Speed", 15, "mph", 22, "ft/s"},
	{"Time", 1, "wk", 168, "h"},
	{"Time", 1, "d", 1440, "min"},
	{"Time", 1, "yr", 365.2425, "d"},
	{"Time", 1, "yr", 12, "mo"},
	{"Time", 1, "s", 1000, "ms"},
	{"Time", 1, "ms", 1000, "µs"},
	{"Data", 1, "GiB", 1073741824, "B"},
	{"Data", 1, "TiB", 1024, "GiB"},
	{"Data", 1, "MiB", 1024, "KiB"},
	{"Data", 1, "TB", 1000, "GB"},
	{"Data", 100, "Mbit", 12.5, "MB"},
	{"Data", 1, "Gbit", 1e6, "kbit"},
	{"Data", 1, "kB", 8000, "bit"},
	{"Pressure", 1, "psi", 6894.757293168361, "Pa"},
	{"Pressure", 1, "atm", 1013.25, "mbar"},
	{"Pressure", 1, "atm", 101.325, "kPa"},
	{"Pressure", 1, "mmHg", 133.322387415, "Pa"},
	{"Pressure", 1, "inHg", 25.4, "mmHg"},
	{"Pressure", 1, "MPa", 10, "bar"},
	{"Pressure", 1, "hPa", 1, "mbar"},
	{"Energy", 1, "kcal", 4.184, "kJ"},
	{"Energy", 1, "cal", 4.184, "J"},
	{"Energy", 1, "kWh", 3.6, "MJ"},
	{"Energy", 1, "kWh", 1000, "Wh"},
	{"Energy", 1, "Btu", 1055.05585262, "J"},
	{"Energy", 1, "ft·lb", 1.3558179483314004, "J"},
	{"Energy", 1, "J", 6.241509074460763e18, "eV"},
}

func TestKnownValues(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range known {
		c := kind(t, k.category)
		from, to := c.find(k.from), c.find(k.to)
		if from < 0 || to < 0 {
			t.Fatal("no unit", k.from, k.to)
		}
		seen[k.category+k.from], seen[k.category+k.to] = true, true
		check := func(v, want float64, from, to int) {
			got, ok := c.convert(v, from, to)
			if !ok || format(got) != format(want) || math.Abs(got-want) > 1e-13*max(math.Abs(v), math.Abs(want)) {
				t.Errorf("%v %s is %v %s, want %v", v, c.Units[from].Symbol, got, c.Units[to].Symbol, want)
			}
		}
		check(k.a, k.b, from, to)
		check(k.b, k.a, to, from)
	}
	for _, c := range Categories {
		symbols := map[string]bool{}
		for _, u := range c.Units {
			if !seen[c.Name+u.Symbol] {
				t.Errorf("%s: %s isn't tested", c.Name, u.Symbol)
			}
			if symbols[u.Symbol] {
				t.Errorf("%s: two units %s", c.Name, u.Symbol)
			}
			symbols[u.Symbol] = true
		}
		if c.find(c.from) < 0 || c.find(c.to) < 0 {
			t.Error(c.Name, "starts with a unit that isn't there")
		}
	}
}

// TestThereAndBack goes from every unit to every other one and back.
func TestThereAndBack(t *testing.T) {
	for i := range Categories {
		c := &Categories[i]
		for from := range c.Units {
			for to := range c.Units {
				v, ok := c.convert(1234.5, from, to)
				back, ok2 := c.convert(v, to, from)
				if !ok || !ok2 || format(back) != "1,234.5" {
					t.Errorf("%s to %s and back: %v", c.Units[from].Symbol, c.Units[to].Symbol, back)
				}
			}
		}
	}
}

func TestFormat(t *testing.T) {
	a, b := 0.1, 0.2
	for _, k := range []struct {
		v    float64
		want string
	}{
		{0, "0"},
		{a + b, "0.3"},
		{2.54, "2.54"},
		{-40, "–40"},
		{1.0 / 3, "0.33333333"},
		{200.0 / 3, "66.666667"},
		{1234567.891, "1,234,567.9"},
		{99999999.99, "100,000,000"},
		{1073741824, "1,073,741,824"},
		{999999999999, "999,999,999,999"},
		{1e12, "1e12"},
		{1099511627776, "1.0995116e12"},
		{0.000001234, "0.000001234"},
		{1.23456789e-10, "1.2345679e–10"},
		{1e40, "1e40"},
	} {
		if got := format(k.v); got != k.want {
			t.Errorf("%g: %s, want %s", k.v, got, k.want)
		}
	}
}

func press(c *Converter, keys string) {
	for _, r := range keys {
		if r == 'b' {
			r = '\b'
		}
		c.Press(Key(r))
	}
}

func TestTyping(t *testing.T) {
	for _, k := range []struct{ keys, want string }{
		{"", "1"},
		{"7", "7"},
		{"007", "7"},
		{".5", "0.5"},
		{"1..5", "1.5"},
		{"0.050", "0.050"},
		{"1234.50", "1,234.50"},
		{"1234567890123456", "123,456,789,012"},
		{"12345678901.23", "12,345,678,901.2"},
		{"123456789012.", "123,456,789,012."},
		{"12b", "1"},
		{"12bbbb", "0"},
		{"b", "0"},
		{"12C", "0"},
		{"12±", "12"},
	} {
		c := New()
		press(c, k.keys)
		if got := c.Input(); got != k.want {
			t.Errorf("%q: %s, want %s", k.keys, got, k.want)
		}
	}
}

func TestTemperature(t *testing.T) {
	c := New()
	c.SetCategory(named("Temperature"))
	c.Swap() // from °C
	press(c, "40±")
	if s, ok := c.Result(); c.Input() != "–40" || s != "–40" || !ok {
		t.Error(c.Input(), s)
	}
	press(c, "0") // -400
	if s, ok := c.Result(); ok || s != "Below absolute zero" {
		t.Error(c.Input(), s)
	}
	// Elsewhere there are no negative numbers.
	c.SetCategory(named("Length"))
	if c.Input() != "400" {
		t.Error(c.Input())
	}
	// Exactly absolute zero is possible.
	c.SetCategory(named("Temperature"))
	c.Choose(0, 1)
	c.Choose(1, 2)
	press(c, "459.67±")
	if s, ok := c.Result(); s != "0" || !ok {
		t.Error(c.Input(), s)
	}
}

func TestChooseAndSwap(t *testing.T) {
	c := New()
	from, to := c.Chosen(0), c.Chosen(1)
	c.Choose(0, to)
	if c.Chosen(0) != to || c.Chosen(1) != from {
		t.Error("choosing the other side's unit doesn't swap them")
	}
	c.Swap()
	if c.Chosen(0) != from || c.Chosen(1) != to {
		t.Error("not swapped")
	}
	c.Choose(0, from)
	if c.Chosen(0) != from || c.Chosen(1) != to {
		t.Error("choosing the same unit changed something")
	}
}

func TestSave(t *testing.T) {
	c := New()
	c.SetCategory(named("Volume"))
	c.Choose(0, 12)
	c.SetCategory(named("Temperature"))
	press(c, "12.50±")
	b := c.Save()
	d := Load(b)
	if d.Input() != "–12.50" || d.Kind().Name != "Temperature" || d.pairs != c.pairs {
		t.Error("lost something:", d)
	}
	press(d, "3") // starts a new number
	if d.Input() != "3" {
		t.Error(d.Input())
	}

	// Damaged data must not do harm.
	for n := range len(b) {
		use(Load(b[:n]))
	}
	for i := range b {
		for _, x := range []byte{0, 1, 0x7F, 0xFF, b[i] + 1, b[i] - 1} {
			bad := append([]byte(nil), b...)
			bad[i] = x
			use(Load(bad))
		}
	}
	for _, typed := range []string{"", "-1", "1e5", "1.2.3", "01", "1234567890123", "x", ".5"} {
		bad := appendString([]byte{version, 0}, typed)
		if d := Load(appendString(bad, "Volume")); d.Input() != "1" {
			t.Errorf("loaded %q", typed)
		}
	}
}

func use(c *Converter) {
	press(c, "5.b±C1")
	c.Result()
	c.Input()
	c.Unit(0)
	c.Unit(1)
}

func FuzzLoad(f *testing.F) {
	f.Add(New().Save())
	f.Add(append([]byte{version, 0, 255}, make([]byte, 255)...)) // 255 + 1 is no byte
	f.Fuzz(func(t *testing.T, b []byte) { use(Load(b)) })
}
