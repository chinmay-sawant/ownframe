package previewwindow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/internal/motion"
)

// Motion preview window dimensions.
const (
	MotionWidth  = 960
	MotionHeight = 860
)

// MotionView is the template data shared by animation and transition previews.
type MotionView struct {
	Started map[string]bool
	Readout string
}

// MotionTarget describes one clickable preview target in a fixture page.
type MotionTarget struct {
	Key      string
	ID       string
	Button   string
	Property string
	Trigger  string
}

// Stepper advances a bound motion sample to a timestamp.
type Stepper interface {
	Step(time.Time) bool
}

// Sample holds the captured baseline and active stepper for one target.
type Sample struct {
	Base    []motion.Paint
	Indices []int
	Start   time.Time
	Player  Stepper
	Active  bool
}

// MotionSpec parameterizes a motion preview window over its target list,
// readout builder, and player/renderer binder.
type MotionSpec struct {
	Title      string
	FixtureDir string
	Targets    []MotionTarget
	Readout    func(page *ownframe.Page, target MotionTarget, box ownframe.Box) any
	Bind       func(page *ownframe.Page, boxes []ownframe.Box, target MotionTarget, item *Sample, isPending bool) (Stepper, error)
}

// MotionDemo drives click triggers and per-frame stepping for a MotionSpec.
type MotionDemo struct {
	page    *ownframe.Page
	data    *MotionView
	spec    MotionSpec
	gen     uint64
	samples map[string]*Sample
	pending string
}

// NewMotionDemo constructs a demo controller for page and data.
func NewMotionDemo(page *ownframe.Page, data *MotionView, spec MotionSpec) *MotionDemo {
	return &MotionDemo{
		page:    page,
		data:    data,
		spec:    spec,
		gen:     page.Probe().Generation(),
		samples: map[string]*Sample{},
	}
}

// InitMotionPage builds, describes, redraws, and wires a MotionDemo page.
func InitMotionPage(ctx context.Context, fixtureDir string, spec MotionSpec) (*ownframe.Page, *MotionView, *MotionDemo, error) {
	data := &MotionView{Started: map[string]bool{}}
	page, err := New(ctx, Config{
		Title:      spec.Title,
		FixtureDir: fixtureDir,
		Data:       data,
		Width:      MotionWidth,
		Height:     MotionHeight,
	})
	if err != nil {
		return nil, nil, nil, err
	}
	data.Readout = DescribeMotion(page, spec)
	if err := Redraw(ctx, page, data); err != nil {
		return nil, nil, nil, err
	}
	demo := NewMotionDemo(page, data, spec)
	page.Handle(ownframe.Handlers{Click: demo.Click})
	return page, data, demo, nil
}

// RunMotion opens the standalone preview window for spec.
func RunMotion(spec MotionSpec) error {
	ctx := context.Background()
	page, _, _, err := InitMotionPage(ctx, spec.FixtureDir, spec)
	if err != nil {
		return err
	}
	return ownframe.Run(ctx, page)
}

// Click starts or restarts the target matching box.ID.
func (d *MotionDemo) Click(_ context.Context, box ownframe.Box) error {
	item, ok := findTargetByButton(d.spec.Targets, box.ID)
	if !ok {
		return nil
	}
	if d.samples[item.Key] == nil {
		targetBox, found := FindBox(d.page.Boxes(), item.ID)
		if !found {
			return nil
		}
		d.samples[item.Key] = &Sample{
			Base:    motion.Capture(d.page.Probe().Display(), targetBox),
			Indices: motion.OperationIndices(d.page.Probe().Display(), targetBox),
		}
	}
	d.samples[item.Key].Start = time.Now()
	d.data.Started[item.Key] = true
	d.pending = item.Key
	d.page.SetData(d.data)
	d.page.SetTick(d.Tick)
	return nil
}

// Tick rebinds any pending/redrawn targets and steps active samples.
func (d *MotionDemo) Tick(context.Context) error {
	if d.pending != "" || d.gen != d.page.Probe().Generation() {
		if err := d.rebind(); err != nil {
			return err
		}
		d.gen = d.page.Probe().Generation()
		d.pending = ""
	}
	active := false
	for _, item := range d.samples {
		if item.Active && !item.Player.Step(time.Now()) {
			item.Active = false
		}
		active = active || item.Active
	}
	if !active {
		d.page.SetTick(nil)
	}
	return nil
}

// Sample returns the captured sample for key, or nil if not started.
func (d *MotionDemo) Sample(key string) *Sample { return d.samples[key] }

func (d *MotionDemo) rebind() error {
	for key, item := range d.samples {
		if !item.Active && key != d.pending {
			continue
		}
		target, ok := findTargetByKey(d.spec.Targets, key)
		if !ok {
			continue
		}
		boxes := d.page.Boxes()
		player, err := d.spec.Bind(d.page, boxes, target, item, key == d.pending)
		if err != nil {
			return err
		}
		if player == nil {
			continue
		}
		item.Player, item.Active = player, true
	}
	return nil
}

// DescribeMotion formats JSON metadata readouts for all targets in spec.
func DescribeMotion(page *ownframe.Page, spec MotionSpec) string {
	var out strings.Builder
	boxes := page.Boxes()
	for _, target := range spec.Targets {
		box, ok := FindBox(boxes, target.ID)
		if !ok {
			fmt.Fprintf(&out, "%s: metadata missing\n", target.ID)
			continue
		}
		data, _ := json.Marshal(spec.Readout(page, target, box))
		fmt.Fprintf(&out, "%s: %s\n", target.ID, data)
	}
	return out.String()
}

// FindBox returns the box with id in boxes.
func FindBox(boxes []ownframe.Box, id string) (ownframe.Box, bool) {
	i, ok := FindBoxIndex(boxes, id)
	if !ok {
		return ownframe.Box{}, false
	}
	return boxes[i], true
}

// FindBoxIndex returns the index of id in boxes.
func FindBoxIndex(boxes []ownframe.Box, id string) (int, bool) {
	for i, box := range boxes {
		if box.ID == id {
			return i, true
		}
	}
	return -1, false
}

func findTargetByButton(targets []MotionTarget, id string) (MotionTarget, bool) {
	for _, target := range targets {
		if target.Button == id {
			return target, true
		}
	}
	return MotionTarget{}, false
}

func findTargetByKey(targets []MotionTarget, key string) (MotionTarget, bool) {
	for _, target := range targets {
		if target.Key == key {
			return target, true
		}
	}
	return MotionTarget{}, false
}
