package chadcn_test

import (
	"math"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe/components/chadcn"
)

// TestSliderNonFiniteRangeFallsBack pins PNT-M18.
func TestSliderNonFiniteRangeFallsBack(t *testing.T) {
	t.Parallel()
	for _, options := range []chadcn.SliderOptions{
		{ID: "s", Min: math.NaN()},
		{ID: "s", Max: math.NaN()},
		{ID: "s", Step: math.NaN()},
		{ID: "s", Max: math.Inf(1)},
	} {
		if got := feedbackHTML(t, chadcn.Slider(options)); strings.Contains(got, "NaN") || strings.Contains(got, "Inf") {
			t.Errorf("slider %+v leaked a non-finite number:\n%s", options, got)
		}
		if v := chadcn.SliderValueAt(10, 100, options); math.IsNaN(v) || math.IsInf(v, 0) {
			t.Errorf("SliderValueAt %+v = %v", options, v)
		}
	}
}

// TestChartHugeValueDoesNotOverflow pins PNT-N01.
func TestChartHugeValueDoesNotOverflow(t *testing.T) {
	t.Parallel()
	got := feedbackHTML(t, chadcn.Chart(chadcn.ChartOptions{
		Title:  "Big",
		Series: []chadcn.ChartSeries{{Label: "x", Values: []float64{1e20}}},
	}))
	if strings.Contains(got, "9,223,372,036,854,775,808") {
		t.Fatalf("int64 overflow rendered:\n%s", got)
	}
}
