package csscolorparser

import (
	"image/color"
	"math"
	"testing"
)

// --- Helper functions

func test(t *testing.T, a, b interface{}) {
	if a != b {
		t.Helper()
		t.Errorf("left: %v, right: %v", a, b)
	}
}

func testTrue(t *testing.T, b bool) {
	if !b {
		t.Helper()
		t.Errorf("it false")
	}
}

func testColor(t *testing.T, a, b Color) {
	x := arr8(a.RGBA255())
	y := arr8(b.RGBA255())
	if x == y {
		return
	}
	t.Helper()
	t.Errorf("left: %v, right: %v", x, y)
}

func testGoColor(t *testing.T, a, b color.Color) {
	x := arr32(a.RGBA())
	y := arr32(b.RGBA())
	if x == y {
		return
	}
	t.Helper()
	t.Errorf("left: %v, right: %v", x, y)
}

func arr8(r, g, b, a uint8) [4]uint8 {
	return [4]uint8{r, g, b, a}
}

func arr32(r, g, b, a uint32) [4]uint32 {
	return [4]uint32{r, g, b, a}
}

// ---

func Test_Color(t *testing.T) {
	var c Color

	c = Color{0, 0, 1, 1}
	test(t, c.HexString(), "#0000ff")
	test(t, c.RGBString(), "rgb(0 0 255)")
	testGoColor(t, c, color.NRGBA{0, 0, 255, 255})

	c = Color{0, 0, 1, 0.5}
	test(t, c.HexString(), "#0000ff80")
	test(t, c.RGBString(), "rgb(0 0 255 / 50%)")
	//testGoColor(t, c, color.NRGBA{0,0,255,127})

	// The alpha percent is rounded, not truncated: 0.29*100 is 28.999...
	// in floating point, which truncates to 28 instead of 29.
	c = Color{0, 0, 1, 0.29}
	test(t, c.RGBString(), "rgb(0 0 255 / 29%)")

	c = Color{0, 0, 1, 0.58}
	test(t, c.RGBString(), "rgb(0 0 255 / 58%)")

	testGoColor(t, Color{A: 1}, color.Gray{0})

	c = Color{1.2001, 0.999, -0.001, 0.001}.Clamp()
	testColor(t, c, Color{1, 0.999, 0, 0.001})

	c = FromLinearRGB(0, 0, 0, 1)
	test(t, c.HexString(), "#000000")

	c = FromLinearRGB(1, 1, 1, 1)
	test(t, c.HexString(), "#ffffff")

	c = FromHwb(0, 0, 0, 1)
	test(t, c.HexString(), "#ff0000")

	c = FromHwb(360, 0, 0, 1)
	test(t, c.HexString(), "#ff0000")

	c = FromHsv(120, 1, 1, 1)
	test(t, c.HexString(), "#00ff00")

	c = FromHsl(180, 1, 0.5, 1)
	test(t, c.HexString(), "#00ffff")

	c = FromOklab(0.62796, 0.22486, 0.12585, 1)
	test(t, c.HexString(), "#ff0000")

	c = FromOklch(0.62796, 0.25768, 0.51, 1)
	test(t, c.HexString(), "#ff0000")

	c = FromOklch(0.86644, 0.29483, 2.487, 1)
	test(t, c.HexString(), "#00ff00")

	c = FromLab(0, 0, 0, 1)
	test(t, c.HexString(), "#000000")

	c = FromLab(100, 0, 0, 1)
	test(t, c.HexString(), "#ffffff")

	c = FromLch(0, 0, 0, 1)
	test(t, c.HexString(), "#000000")

	c = FromLch(100, 0, 0, 1)
	test(t, c.HexString(), "#ffffff")
}

func Test_ParseColor(t *testing.T) {
	data0 := []struct {
		s     string
		rgba8 [4]uint8
	}{
		{"transparent", [4]uint8{0, 0, 0, 0}},
		{"rebeccapurple", [4]uint8{102, 51, 153, 255}},
		{"#ff00ff64", [4]uint8{255, 0, 255, 100}},
		{"ff00ff64", [4]uint8{255, 0, 255, 100}},
		{"rgb(247,179,99)", [4]uint8{247, 179, 99, 255}},
		{"rgb(50% 50% 50%)", [4]uint8{128, 128, 128, 255}},
		{"rgb(247,179,99,0.37)", [4]uint8{247, 179, 99, 94}},
		{"rgb(0 255 0 / none )", [4]uint8{0, 255, 0, 0}},
		//{"oklab(64.3% 52.6% 40% 2.5%)", [4]uint8{6, 26, 133, 6}},
		//{"oklch(0.46212, 80.9%, 29.23388, 17.33713)", [4]uint8{214, 206, 150, 255}},
		{"hsl(270 0% 50%)", [4]uint8{128, 128, 128, 255}},
		{"hwb(0 50% 50%)", [4]uint8{128, 128, 128, 255}},
		// whiteness + blackness > 100% is normalized, not clamped
		{"hwb(0 200% 100%)", [4]uint8{170, 170, 170, 255}},
		{"hwb(0 100% 200%)", [4]uint8{85, 85, 85, 255}},
		{"hwb(0 150% 50%)", [4]uint8{191, 191, 191, 255}},
		{"hwb(0 50% 150%)", [4]uint8{64, 64, 64, 255}},
		{"hwb(0 180% 120%)", [4]uint8{153, 153, 153, 255}},
		{"hwb(0 260% 260%)", [4]uint8{128, 128, 128, 255}},
		{"hwb(0 -50% 150%)", [4]uint8{0, 0, 0, 255}},
		{"hsv(0 0% 50%)", [4]uint8{128, 128, 128, 255}},
		{"hsv(0 0% 100%)", [4]uint8{255, 255, 255, 255}},
		{"hsv(0 0% 19%)", [4]uint8{48, 48, 48, 255}},
		{"lab(0% 0 0)", [4]uint8{0, 0, 0, 255}},
		{"lab(100%,0,0)", [4]uint8{255, 255, 255, 255}},
		{"lch(0% 0 0)", [4]uint8{0, 0, 0, 255}},
		{"lch(100%,0,0)", [4]uint8{255, 255, 255, 255}},
	}
	for _, d := range data0 {
		c, err := Parse(d.s)
		test(t, err, nil)
		test(t, arr8(c.RGBA255()), d.rgba8)
	}

	data1 := []struct {
		s string
		c Color
	}{
		{"hwb(0, 0%, 0%)", FromHwb(0, 0, 0, 1)},
		{"hwb(320, 10%, 30%)", FromHwb(320, 0.1, 0.3, 1)},
		{"hsv(120, 30%, 50%)", FromHsv(120, 0.3, 0.5, 1)},
		// Numbers without a percent sign are on the 0..100 scale.
		{"hsv(120, 30, 50)", FromHsv(120, 0.3, 0.5, 1)},
		{"hsv(120 30 50%)", FromHsv(120, 0.3, 0.5, 1)},
		{"hsv(120 30% 50)", FromHsv(120, 0.3, 0.5, 1)},
		{"hsva(120 30 50 / 0.4)", FromHsv(120, 0.3, 0.5, 0.4)},
		{"hsl(120, 30%, 50%)", FromHsl(120, 0.3, 0.5, 1)},
	}
	for _, dt := range data1 {
		c, err := Parse(dt.s)
		test(t, err, nil)
		test(t, dt.c.HexString(), c.HexString())
	}

	data2 := []string{
		"#666666",
		"#ff0000",
		"#00ff7f",
	}
	for _, s := range data2 {
		c1, err := Parse(s)
		test(t, err, nil)
		c2, err2 := Parse(c1.RGBString())
		test(t, err2, nil)
		test(t, c2.HexString(), s)
	}

	// RGBString round-trips the alpha percent unchanged.
	for _, s := range []string{
		"rgb(255 0 0 / 29%)",
		"rgb(255 0 0 / 58%)",
		"rgb(255 0 0 / 99%)",
	} {
		c1, err := Parse(s)
		test(t, err, nil)
		c2, err2 := Parse(c1.RGBString())
		test(t, err2, nil)
		test(t, c2.RGBString(), c1.RGBString())
		test(t, c2.RGBString(), s)
	}

	a, err := Parse("#7654CD")
	test(t, err, nil)
	b, err := Parse("lab(44.36% 36.05 -58.99)")
	test(t, err, nil)
	test(t, a.HexString(), b.HexString())
	testColor(t, a, b)
}

func Test_MarshalUnmarshal(t *testing.T) {
	var c Color
	err := c.UnmarshalText([]byte("gold"))
	test(t, err, nil)
	test(t, c.HexString(), "#ffd700")

	encoding, err := c.MarshalText()
	test(t, err, nil)
	test(t, string(encoding), "#ffd700")

	err = c.UnmarshalText([]byte("golden"))
	testTrue(t, err != nil)
}

func Test_EqualColorsBlack(t *testing.T) {
	data := []string{
		"black",
		"#000",
		"#000f",
		"#000000",
		"#000000ff",
		"rgb(0,0,0)",
		"rgb(0% 0% 0%)",
		"rgb(0 0 0 100%)",
		"hsl(270,100%,0%)",
		"hwb(90 0% 100%)",
		"hwb(120deg 0% 100% 100%)",
		"hsv(120 100% 0%)",
	}
	for _, d := range data {
		c, err := Parse(d)
		test(t, err, nil)
		testColor(t, c, Color{0, 0, 0, 1})
	}
}

func Test_EqualColorsRed(t *testing.T) {
	data := []string{
		"red",
		"#f00",
		"#f00f",
		"#ff0000",
		"#ff0000ff",
		"rgb(255,0,0)",
		"rgb(255 0 0)",
		"rgb(700, -99, 0)", // clamp to 0..255
		"rgb(100% 0% 0%)",
		"rgb(200% -10% -100%)", // clamp to 0%..100%
		"rgb(255 0 0 100%)",
		"RGB( 255 , 0 , 0 )",
		"RGB( 255   0   0 )",
		"hsl(0,100%,50%)",
		"hsl(360 100% 50%)",
		"hwb(0 0% 0%)",
		"hwb(360deg 0% 0% 100%)",
		"hsv(0 100% 100%)",
		"oklab(0.62796, 0.22486, 0.12585)",
		"oklch(0.62796, 0.25768, 29.23388)",
	}
	for _, d := range data {
		c, err := Parse(d)
		test(t, err, nil)
		testColor(t, c, Color{1, 0, 0, 1})
	}
}

func Test_EqualColorsLime(t *testing.T) {
	data := []string{
		"lime",
		"#0f0",
		"#0f0f",
		"#00ff00",
		"#00ff00ff",
		"rgb(0,255,0)",
		"rgb(0% 100% 0%)",
		"rgb(0 255 0 / 100%)",
		"rgba(0,255,0,1)",
		"hsl(120,100%,50%)",
		"hsl(120deg 100% 50%)",
		"hsl(-240 100% 50%)",
		"hsl(-240deg 100% 50%)",
		"hsl(0.3333turn 100% 50%)",
		"hsl(133.333grad 100% 50%)",
		"hsl(2.0944rad 100% 50%)",
		"hsla(120,100%,50%,100%)",
		"hwb(120 0% 0%)",
		"hwb(480deg 0% 0% / 100%)",
		"hsv(120 100% 100%)",
		"hsva(120 100% 100%)",
		"oklab(0.86644, -0.23389, 0.1795)",
		"oklch(0.86644, 0.29483, 142.49535)",
	}
	for _, d := range data {
		c, err := Parse(d)
		test(t, err, nil)
		testColor(t, c, Color{0, 1, 0, 1})
	}
}

func Test_EqualColorsLimeAlpha(t *testing.T) {
	data := []string{
		"#00ff0080",
		"rgb(0,255,0,50%)",
		"rgb(0% 100% 0% / 0.5)",
		"rgba(0%,100%,0%,50%)",
		"hsl(120,100%,50%,0.5)",
		"hsl(120deg 100% 50% / 50%)",
		"hsla(120,100%,50%,0.5)",
		"hwb(120 0% 0% / 50%)",
		"hsv(120 100% 100% / 50%)",
		"hsva(120,100%,100%,0.5)",
		"hsva(120 100% 100% / 50%)",
		// Whitespace after the alpha component.
		"rgb(0% 100% 0% / 0.5 )",
		"rgba(0%,100%,0%,50%\t)",
		"hsl(120deg 100% 50% / 50%\n)",
		"hsla(120,100%,50%,0.5\f)",
		"hwb(120 0% 0% / 50%\r)",
		"color(srgb 0 1 0 / 0.5 \t\n\f\r)",
	}
	for _, d := range data {
		c, err := Parse(d)
		test(t, err, nil)
		testColor(t, c, Color{0, 1, 0, 0.5})
	}
}

func Test_InvalidData(t *testing.T) {
	data := []string{
		"",
		"bloodred",
		"#78afzd",
		"#fffff",
		"rgb(0,255,8s)",
		"rgb(100%,z9%,75%)",
		"cmyk(1 0 0)",
		"rgba(0 0)",
		"rgb(0 255 0 / 0.5 extra )",
		"rgba(0,255,0,0.5 ,)",
		"color(srgb 0 1 0 / 0.5 /)",
		"rgb(0 255 0 / \t)",
		"hsl(90',100%,50%)",
		"hsl(deg 100% 50%)",
		"hsl(Xturn 100% 50%)",
		"hsl(Zgrad 100% 50%)",
		"hsl(180 1 x%)",
		"hsla(360)",
		"hwb(Xrad,50%,50%)",
		"hwb(270 0% 0% 0% 0%)",
		"hsv(120 100% 100% 1 50%)",
		"hsv(120 XXX 100%)",
		"oklab(0,0)",
		"oklab(0,0,x,0)",
		"oklch(0,0,0,0,0)",
		"oklch(0,0,0,x)",
		// Keywords are ASCII case-insensitive. U+212A KELVIN SIGN and
		// U+0130 LATIN CAPITAL LETTER I WITH DOT ABOVE are not "k" and "i".
		"blacK",
		"whİte",
		"oKlch(0.5 0.1 30)",
		"color(srgb-lİnear 1 0 0)",
	}
	for _, s := range data {
		c, err := Parse(s)
		testTrue(t, err != nil)
		testColor(t, c, Color{A: 1})
	}
}

func Test_InvalidNonFinite(t *testing.T) {
	data := []string{
		"rgb(NaN, 0, 0)",
		"rgb(Infinity, 0, 0)",
		"rgb(-Infinity, 0, 0)",
		"rgb(Inf, 0, 0)",
		"rgb(+Inf, 0, 0)",
		"rgb(NaN%, 0%, 0%)",
		"rgb(Infinity%, 0%, 0%)",
		"rgb(0 0 0 / NaN)",
		"rgb(0 0 0 / Infinity)",
		"hsl(NaN, 50%, 50%)",
		"hsl(NaNdeg, 50%, 50%)",
		"hsl(Infinity, 50%, 50%)",
		"hwb(NaN 0% 0%)",
		"lab(NaN% 0 0)",
		"oklab(NaN 0 0)",
		"color(srgb NaN 0 0)",
	}
	for _, s := range data {
		c, err := Parse(s)
		if err == nil {
			t.Errorf("Parse(%q) succeeded with %+v; want error", s, c)
		}
		testColor(t, c, Color{A: 1})
	}
}

func Test_LightnessClamp(t *testing.T) {
	// Lightness is clamped to 0..100% (0..1 for oklab and oklch) at
	// parsed-value time, so each color must parse the same as the clamped one.
	data := [][2]string{
		{"lab(150 20 -30)", "lab(100 20 -30)"},
		{"lab(120% 20 -30)", "lab(100 20 -30)"},
		{"lab(400 0 10/50%)", "lab(100 0 10 / 0.5)"},
		{"lab(-10 20 -30)", "lab(0 20 -30)"},
		{"lch(150 30 90)", "lch(100 30 90)"},
		{"lch(-10 30 90)", "lch(0 30 90)"},
		{"oklab(1.5 0.1 -0.1)", "oklab(1 0.1 -0.1)"},
		{"oklab(120% 0.1 -0.1)", "oklab(1 0.1 -0.1)"},
		{"oklch(1.2 0.1 30)", "oklch(1 0.1 30)"},
		{"oklch(120% 0.1 30)", "oklch(1 0.1 30)"},
		{"oklch(-0.5 0.1 30)", "oklch(0 0.1 30)"},
		{"lab(from #bad455 calc(l + 100) a b)", "lab(from #bad455 100 a b)"},
		{"lch(from #bad455 calc(l + 100) c h)", "lch(from #bad455 100 c h)"},
		{"oklab(from #bad455 calc(l + 1) a b)", "oklab(from #bad455 1 a b)"},
		{"oklch(from #bad455 calc(l + 1) c h)", "oklch(from #bad455 1 c h)"},
	}
	for _, d := range data {
		c, err := Parse(d[0])
		test(t, err, nil)
		want, err := Parse(d[1])
		test(t, err, nil)
		if c != want {
			t.Errorf("Parse(%q) = %v; want %v, same as %q", d[0], c, want, d[1])
		}
	}
}

func Test_ColorFunctionOutOfRange(t *testing.T) {
	// CSS Color 4 preserves out-of-range color() components for gamut mapping.
	// WPT color-computed-color-function.html covers negative and above-1 channels.
	data := []struct {
		s    string
		want Color
	}{
		{"color(srgb -0.25 0.5 0.75)", Color{-0.25, 0.5, 0.75, 1}},
		{"color(srgb 0.25 1.5 0.75)", Color{0.25, 1.5, 0.75, 1}},
		{"color(srgb-linear -0.25 0.5 0.75)", FromLinearRGB(-0.25, 0.5, 0.75, 1)},
		{"color(srgb-linear 0.25 1.5 0.75)", FromLinearRGB(0.25, 1.5, 0.75, 1)},
	}
	for _, d := range data {
		c, err := Parse(d.s)
		test(t, err, nil)
		if c != d.want {
			t.Errorf("Parse(%q) = %v; want %v", d.s, c, d.want)
		}
	}
}

func Test_Utils(t *testing.T) {
	// parseAngle

	data := []struct {
		s string
		f float64
	}{
		{"360", 360},
		{"127.356", 127.356},
		{"+120deg", 120},
		{"90deg", 90},
		{"-127deg", -127},
		{"100grad", 90},
		{"1.5707963267948966rad", 90},
		{"0.25turn", 90},
		{"-0.25turn", -90},
	}
	for _, s := range data {
		d, ok := parseAngle(s.s)
		testTrue(t, ok)
		test(t, d, s.f)
	}

	// normalizeAngle

	data2 := [][2]float64{
		{0, 0},
		{360, 0},
		{400, 40},
		{1155, 75},
		{-360, 0},
		{-90, 270},
		{-765, 315},
	}
	for _, d := range data2 {
		test(t, normalizeAngle(d[0]), d[1])
	}
}

func Test_RelativeOklchHue(t *testing.T) {
	// Halving 300 degrees gives 150, not half of the equivalent -60.
	c, err := Parse("oklch(from oklch(60% 0.1 300) l c calc(h / 2))")
	test(t, err, nil)
	want, err := Parse("oklch(60% 0.1 150)")
	test(t, err, nil)
	testColor(t, c, want)
}

func Test_OklabRoundTrip(t *testing.T) {
	// Expected values are from colorjs.io and culori. They agree to 9 digits.
	data := []struct {
		c    Color
		want [3]float64
	}{
		{Color{0, 0, 0, 1}, [3]float64{0, 0, 0}},
		{Color{1, 1, 1, 1}, [3]float64{1, 0, 0}},
		{Color{128.0 / 255, 128.0 / 255, 128.0 / 255, 1}, [3]float64{0.599870806, 0, 0}},
		{Color{1, 0, 0, 1}, [3]float64{0.627955364, 0.224863068, 0.125846277}},
		{Color{0, 1, 0, 1}, [3]float64{0.866439618, -0.233887581, 0.179498445}},
		{Color{0, 0, 1, 1}, [3]float64{0.452013718, -0.032456975, -0.311528166}},
		{Color{1, 1, 0, 1}, [3]float64{0.967982727, -0.071369083, 0.198569718}},
	}
	for _, d := range data {
		lab := d.c.Oklab()
		for i, want := range d.want {
			if math.Abs(lab[i]-want) > 1e-6 {
				t.Errorf("%v.Oklab() = %v; want %v", d.c, lab[:3], d.want)
				break
			}
		}
	}

	// White and gray have no chroma.
	for _, v := range []float64{1, 0.5} {
		if c := (Color{v, v, v, 1}).Oklch()[1]; c > 1e-6 {
			t.Errorf("gray %v has Oklch chroma %v; want 0", v, c)
		}
	}

	// A trip through Oklab or Oklch gives the same color back.
	for r := 0; r < 256; r += 15 {
		for g := 0; g < 256; g += 15 {
			for b := 0; b < 256; b += 15 {
				c := Color{float64(r) / 255, float64(g) / 255, float64(b) / 255, 1}
				lab := c.Oklab()
				testColor(t, FromOklab(lab[0], lab[1], lab[2], lab[3]), c)
				lch := c.Oklch()
				testColor(t, FromOklch(lch[0], lch[1], lch[2], lch[3]), c)
			}
		}
	}
}
