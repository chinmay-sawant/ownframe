package backdrop_test

import (
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/backdrop"
)

func TestParseValidAndCaseInsensitive(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		want backdrop.Filter
	}{
		{"blur(8px)", backdrop.Filter{BlurPx: 8, Saturation: 1}},
		{"BLUR(10PX)", backdrop.Filter{BlurPx: 10, Saturation: 1}},
		{"saturate(1.5)", backdrop.Filter{Saturation: 1.5}},
		{"Saturate(200%)", backdrop.Filter{Saturation: 2}},
		{"refract(4PX)", backdrop.Filter{Saturation: 1, RefractionPx: 4}},
		{"blur(4px) saturate(150%) refract(2px)", backdrop.Filter{BlurPx: 4, Saturation: 1.5, RefractionPx: 2}},
		{"blur(100px) saturate(500%) refract(30px)", backdrop.Filter{BlurPx: 64, Saturation: 3, RefractionPx: 16}},
	}
	for _, tc := range cases {
		got, ok := backdrop.Parse(tc.in)
		if !ok || got != tc.want {
			t.Fatalf("Parse(%q) = (%+v, %v), want (%+v, true)", tc.in, got, ok, tc.want)
		}
	}
}

func TestParseRejectsNoopNonFiniteNegativeAndMalformed(t *testing.T) {
	t.Parallel()

	rejected := []string{
		"",
		"none",
		"NONE",
		"blur(0)",
		"blur(0px)",
		"saturate(1)",
		"saturate(100%)",
		"blur(-1px)",
		"saturate(-0.5)",
		"refract(-2px)",
		"blur(NaNpx)",
		"blur(Infpx)",
		"saturate(NaN)",
		"saturate(Inf%)",
		"refract(NaNpx)",
		"blur(10)",
		"blur(1px) blur(2px)",
		"saturate(2) saturate(3)",
		"refract(1px) refract(2px)",
		"contrast(2)",
		"blur(1px",
		"(1px)",
	}
	for _, in := range rejected {
		if got, ok := backdrop.Parse(in); ok {
			t.Fatalf("Parse(%q) = (%+v, true), want false", in, got)
		}
	}
}
