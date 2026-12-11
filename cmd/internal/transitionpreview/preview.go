package transitionpreview

import (
	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/cmd/internal/previewwindow"
	"github.com/chinmay-sawant/ownframe/internal/motion"
)

const targetCap = 8

func spec() previewwindow.MotionSpec {
	return previewwindow.MotionSpec{
		Title:      "OwnFrame CSS transitions",
		FixtureDir: "testdata/transition",
		Targets:    makeTargets(),
		Readout: func(_ *ownframe.Page, _ previewwindow.MotionTarget, box ownframe.Box) any {
			return map[string]any{"box": box, "transitions": box.Transitions}
		},
		Bind: func(page *ownframe.Page, boxes []ownframe.Box, target previewwindow.MotionTarget, item *previewwindow.Sample, _ bool) (previewwindow.Stepper, error) {
			box, ok := previewwindow.FindBox(boxes, target.ID)
			if !ok {
				return nil, nil
			}
			return motion.BindTransition(page.Probe().Display(), box, target.Property, item.Indices, item.Base, item.Start)
		},
	}
}

func makeTargets() []previewwindow.MotionTarget {
	out := make([]previewwindow.MotionTarget, 0, targetCap)
	for _, engine := range []string{"standard", "webkit"} {
		for _, property := range []string{"left", "width", "opacity", "background"} {
			key := engine + "-" + property
			name := property
			if property == "background" {
				name = "background-color"
			}
			out = append(out, previewwindow.MotionTarget{
				Key:      key,
				ID:       key + "-target",
				Button:   "start-" + key + "-transition",
				Property: name,
			})
		}
	}
	return out
}

// Run opens the standalone transition fixture window.
func Run() error { return previewwindow.RunMotion(spec()) }
