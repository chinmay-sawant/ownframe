package main

// The rhythm properties are two tabs, because their examples drawn together
// are taller than the largest picture the window painter makes (16,777,216
// pixels, 16,777 px at this width): a screenshot of one tab would come back
// empty.

// rhythmTab is the "Block step" tab: the 5 block-step properties.
func rhythmTab() Tab {
	bs := func(prop string, p Prop) Prop {
		p.Name = prop
		p.Demo = demoBlockStep(prop)

		return p
	}

	return Tab{ID: "rhythm", Title: "Block step", Props: []Prop{
		bs("block-step", Prop{
			Note:        "Rhythmic block-size rounding shorthand: it expands to block-step-size, block-step-insert, block-step-align and block-step-round.",
			Description: "block-step: <block-step-size> || <block-step-insert> || <block-step-align> || <block-step-round>, in any order; a value left out is its initial value. The engine only exports the four longhands, so the host draws the stepped block from them: this picture is host-drawn, not engine layout.",
			Validate:    "Each card shows the sample as the engine lays it out, then the same block after the step. The dashed frame is the outer box (border box plus margins); its height is a multiple of the step lines at the left. Orange margin bars, green border box, pale content box; a thick orange bar at the right edge is space the step added and a red one is space it took away. The readout under each card lists the four longhands the engine exported: the shorthand with two sizes or a value twice is invalid and exports nothing, so its box is unchanged.",
		}),
		bs("block-step-size", Prop{
			Note:        "The step unit a block's outer height is rounded to; none turns the step off.",
			Description: "block-step-size: none | <length [0,inf]>. The outer height of a block-level box (border box plus margins) is rounded to a multiple of the length, by block-step-round. Not inherited. A negative length is invalid. Host-drawn from the exported value and the measured height.",
			Validate:    "The dashed frame after the step ends on one of the step lines. The control has no step and is unchanged. Sizes that divide the outer height exactly (24px on 72px) add nothing; a step taller than the box (100px) rounds up to one whole step. 0px is not a step, and -8px is dropped by the engine, so both read like the control.",
		}),
		bs("block-step-insert", Prop{
			Note:        "Where the space a block-step adds goes: outside the border as margin, inside it as padding, or as extra content height.",
			Description: "block-step-insert: margin-box | padding-box | content-box. margin-box adds the space as margin, padding-box as padding inside the border, content-box by changing the height of the content area. Not inherited. Round down takes space away the same way. For content-box the demo puts the whole change at the end of the content.",
			Validate:    "With margin-box the green border box keeps its height and moves; the orange margin bars change. With padding-box the green border box grows and the pale content box moves inside it. With content-box the border box grows and so does the content box. The thick bars at the right edge show the same amount in every case.",
		}),
		bs("block-step-align", Prop{
			Note:        "Which side of the block the added space goes on: before it, after it, or half on each side.",
			Description: "block-step-align: auto | center | start | end. center splits the space in half before and after, start puts it on the end side of the box and end on the start side. auto is center here. Not inherited.",
			Validate:    "center: two equal thick bars, one at each end of the frame. start: one bar at the bottom end. end: one bar at the top. The frame is the same height in all four, because the amount does not change.",
		}),
		bs("block-step-round", Prop{
			Note:        "Whether the step adds space (up), takes it away (down) or does whichever changes the size least (nearest).",
			Description: "block-step-round: up | down | nearest. up adds space to reach the next multiple, down takes space away to reach the one below, nearest picks the smaller change and goes up on a tie. Not inherited.",
			Validate:    "Each group of three is one box with up, down and nearest. up always ends at or above the box, down at or below, and nearest at whichever multiple of 24 is closer. The exact tie (60px between 48 and 72) goes up. A box that is already a multiple of 24 is unchanged by all three. A red bar is space taken away.",
		}),
	}, Head: func() string { return navHeadCSS + exCardCSS }}
}

// rhythmGridTab is the "Line grid and line step" tab: line-height-step and
// the 3 line-grid properties.
func rhythmGridTab() Tab {
	return Tab{ID: "rhythm-grid", Title: "Line grid and line step", Props: []Prop{
		{Name: "line-height-step",
			Note:        "The step unit line boxes are rounded up to, so lines of different heights keep the rhythm of a baseline grid.",
			Description: "line-height-step: <length [0,inf]>. When it is positive each line box is rounded up to a multiple of it, and the extra space goes half over and half under the line, so the original line box sits in the middle of the steps. Inherited. A negative length is invalid. 0 is off. Host-drawn: the engine exports the value to the blocks inside and leaves every line as tall as its line-height.",
			Validate:    "Left: the line boxes as laid out. Right: the same lines after the step, in orange with the original line box (blue) in the middle; the grey step lines at the left show every orange box ends on one. A line that is already a multiple (20px on a 20px step) gets nothing, 21px takes two steps, and a heading of two or three steps' height stays centred in them. The 1.5em and 15pt steps are read as 18px and 20px. A line that writes its own step uses it; the one that writes 0 keeps its own height. -4px is dropped by the engine, so that card reads like the control.",
			Demo:        func() string { return exRowHTML(lhCases(), lhSample, lhCard, []string{"line-height-step"}) }},
		gridProp("line-grid", Prop{
			Note:        "Whether an element makes a line grid for its descendants or uses the one of its parent.",
			Description: "line-grid: match-parent | create. create makes a grid from the element's own font and line height; match-parent (the initial value) uses the grid of the parent. Not inherited by the spec. The grid is the horizontal lines of every baseline and every text-over and text-under edge. Host-drawn: the engine exports the value and moves nothing. The engine also exports line-grid on a child of a grid that makes one; the spec says it is not inherited, so the picture treats the child as matching.",
			Validate:    "Solid coloured lines are the text-over edges of a grid and dashed lines its baselines; each grid has its own colour and pitch. Left: the blocks as laid out. Right: the lines after they snap to the grid they match. An orange bar is how far a line moved down. A block that makes its own grid is drawn on its own lines inside the grid above it. line-grid:match is not a value, so the engine drops it and the block matches like any other.",
		}),
		gridProp("line-snap", Prop{
			Note:        "How the lines of a block are fitted to the line grid: not at all, by baseline, or contained in whole grid lines.",
			Description: "line-snap: none | baseline | contain. baseline moves each line box down until its baseline is on a grid baseline; contain moves it until its centre is centred over a whole number of grid lines. Later lines stack from the moved one. Inherited. Host-drawn on the demo's small model of the grid (the baseline is 70% of the way down a grid line).",
			Validate:    "A line already on the grid does not move (30px lines on a 30px grid). 20px lines on a 30px grid move down by about 7, 10 and 10px in turn (27px in all), so every baseline lands on a dashed line. A 36px heading with line-snap:none does not move itself, but the lines after it do. The inherited examples show the engine's export under the card: blocks inside get line-snap from their parent. line-snap:center is not a value and is dropped.",
		}),
		gridProp("box-snap", Prop{
			Note:        "Where a block starts: its top or bottom edge, its centre or a baseline of its text on a grid line.",
			Description: "box-snap: none | block-start | block-end | center | baseline | last-baseline. The block is moved down until its start edge, end edge, centre or first or last baseline fits the grid of its parent. Inherited by the spec; the engine exports it on the element that sets it and not on its children, and the picture follows the spec. Host-drawn.",
			Validate:    "block-start puts the top edge of every block on a solid line; block-end the bottom edge. center centres a block over whole grid lines, baseline puts the first line's baseline and last-baseline the last line's on a dashed line. The control stacks the blocks end to end. first-baseline is not a value (baseline is) and is dropped.",
		}),
	}, Head: func() string { return navHeadCSS + exCardCSS }}
}

func gridProp(prop string, p Prop) Prop {
	p.Name = prop
	p.Demo = func() string {
		return exRowHTML(gridCases()[prop], gridSample, gridCard, []string{"line-grid", "line-snap", "box-snap"})
	}

	return p
}

func demoBlockStep(prop string) func() string {
	return func() string {
		return exRowHTML(bsCases()[prop], bsSample, bsCard,
			[]string{"block-step", "block-step-size", "block-step-insert", "block-step-align", "block-step-round"})
	}
}
