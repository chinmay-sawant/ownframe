package main

// sizingTab is the "Draft layout, sizing, and values" tab: 4 properties. The
// first is laid out by the engine; the other three are only exported, so their
// pictures are host-drawn from the exported value (ex_view.go).
func sizingTab() Tab {
	return Tab{ID: "sizing", Title: "Draft sizing and values", Props: []Prop{
		{Name: "flex-line-count",
			Note:        "Caps the number of wrapped flex lines; the remaining items stay on the last allowed line.",
			Description: "flex-line-count: <integer [1,inf]>. A flex container that wraps keeps at most this many lines; the items that would start another line stay on the last allowed one. Engine layout: the boxes at the left are the real ones, and the maps at the right are redrawn from their measured positions. A value of 0 or a negative one is not valid and is dropped.",
			Validate:    "Each card has the capped container and, under it, the same items with no cap. The map colours an item by its line. flex-line-count:2 shows two lines whatever the items need, with the extra items squeezed into the second; a cap equal to or above what the items need changes nothing, and a container that does not wrap is untouched. In a column container the lines are columns. 0 is dropped, so that card reads like the control.",
			Demo:        func() string { return exRowHTML(flexCases(), flexSample, flexCard, []string{"flex-line-count"}) }},
		{Name: "frame-sizing",
			Note:        "Lets a replaced frame (an iframe) take its width or height from the size of the document inside it.",
			Description: "frame-sizing: auto | content-width | content-height | content-block-size | content-inline-size. A frame is 300x150 until a value says otherwise: the content values take that dimension from the embedded document's own size, when it has one, and the other dimension is worked out as usual. The block and inline forms follow the writing mode. Not inherited. Host-drawn: the engine exports the value; it embeds no document, so the case gives the document's size and the box at the left only carries the style.",
			Validate:    "Dashed grey is the default 300x150 frame, dashed green the document, blue the frame the value gives. auto and the control leave the frame alone; content-height makes it as tall as the document (shorter too); a document with no size of its own changes nothing. content-width changes the width and keeps 150 high. content-block-size is the height in horizontal text and the width in vertical-rl text. A width or height written on the frame still wins over the document's. content-size is not a value and is dropped.",
			Demo:        func() string { return exRowHTML(frameCases(), frameSample, frameCard, []string{"frame-sizing"}) }},
		{Name: "min-intrinsic-sizing",
			Note:        "Compresses the automatic minimum size a box contributes to its parent: a scroll container, a box with a size of its own, or both.",
			Description: "min-intrinsic-sizing: legacy | zero-if-scroll || zero-if-extrinsic. legacy leaves a box's min-content contribution alone. zero-if-scroll compresses it when the box is a scroll container (overflow auto, scroll or hidden) and zero-if-extrinsic when it has a width or max-width. Not inherited; the engine writes the two keywords in a fixed order. Host-drawn: the engine exports the value and lays the boxes out as it always did.",
			Validate:    "Each box has a grey bar for its contribution without the property and a purple bar for it with the property. The last bar is the parent's min-content width: the sum of its boxes in a row, the largest in a block. A scroll container loses its bar with zero-if-scroll, the box with a width loses it with zero-if-extrinsic, and the plain box never does. Writing the keywords in the other order gives the same result; zero-if-always is not a value and is dropped.",
			Demo:        func() string { return exRowHTML(misCases(), misSample, misCard, []string{"min-intrinsic-sizing"}) }},
		{Name: "interpolate-size",
			Note:        "Allows a transition between a length and a size keyword such as auto to animate; inherited and exported.",
			Description: "interpolate-size: numeric-only | allow-keywords. With numeric-only (the initial value) a size keyword cannot be mixed with a length, so a transition from 0 to auto does not start and the box jumps. allow-keywords lets the keyword be interpolated, and the box follows the timing function. Inherited. Host-drawn: the engine exports the value and passes it to the boxes inside, and runs no transition to a keyword, so the chart is the height the host works out against time.",
			Validate:    "The blue dots are the height of the box over the transition, from 0 to auto (120px here) or back; the grey dots are the smooth curve for reference. allow-keywords follows the curve of the timing function (linear, ease, ease-in, ease-out, ease-in-out, steps). numeric-only jumps to the end value at the first instant, opening or closing. The child that transitions inherits the value from its parent, and can say its own. A length to a length interpolates either way. interpolate-size:always is not a value and is dropped.",
			Demo:        func() string { return exRowHTML(interpCases(), interpSample, interpCard, []string{"interpolate-size"}) }},
	}, Head: func() string { return navHeadCSS + exCardCSS }}
}
