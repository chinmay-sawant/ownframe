package animationpreview

import (
	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/cmd/internal/previewwindow"
	"github.com/chinmay-sawant/ownframe/internal/motion"
)

func spec() previewwindow.MotionSpec {
	return previewwindow.MotionSpec{
		Title:      "OwnFrame CSS animations",
		FixtureDir: "testdata/animation",
		Targets: []previewwindow.MotionTarget{
			{Key: "standard", ID: "animation-standard-target", Button: "start-standard-animation", Trigger: "--standard-start"},
			{Key: "webkit", ID: "animation-webkit-target", Button: "start-webkit-animation"},
		},
		Readout: func(page *ownframe.Page, _ previewwindow.MotionTarget, box ownframe.Box) any {
			var keyframes []any
			for _, record := range box.Animations {
				for _, rule := range page.Probe().Display().Keyframes {
					if rule.Name == record.Name {
						keyframes = append(keyframes, rule)
					}
				}
			}
			return map[string]any{"box": box, "keyframes": keyframes}
		},
		Bind: func(page *ownframe.Page, boxes []ownframe.Box, target previewwindow.MotionTarget, item *previewwindow.Sample, isPending bool) (previewwindow.Stepper, error) {
			boxIndex, ok := previewwindow.FindBoxIndex(boxes, target.ID)
			if !ok {
				return nil, nil
			}
			player, err := motion.BindAnimation(page.Probe().Display(), boxes[boxIndex], item.Indices, item.Base, item.Start)
			if err != nil {
				return nil, err
			}
			if isPending && target.Trigger != "" {
				if source, found := previewwindow.FindBoxIndex(boxes, target.Button); found {
					if err := motion.DispatchTrigger(boxes, motion.TriggerEvent{Name: target.Trigger, Source: source, Active: true}, map[int]*motion.Player{boxIndex: player}, item.Start); err != nil {
						return nil, err
					}
				}
			}
			return player, nil
		},
	}
}

// Run opens the standalone animation fixture window.
func Run() error { return previewwindow.RunMotion(spec()) }
