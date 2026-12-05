package main

// gb is one block of a grid example.
func gb(name string, lines int, lh float64, style string, kids ...gridBlock) gridBlock {
	return gridBlock{Name: name, Lines: lines, LH: lh, Style: style, Kids: kids}
}

// gc is one grid example: wrap is the style of the element around the blocks,
// pitch the line grid in force at its top.
func gc(id, title, wrap string, pitch float64, blocks ...gridBlock) exCase {
	return exCase{ID: id, Title: title, Style: wrap, Num: exN("pitch", pitch), Blocks: blocks}
}

const gridMake = "line-grid:create"

// gridCases are the three rows of the line grid family, by property.
//
//nolint:funlen // one table of examples
func gridCases() map[string][]exCase {
	rows := map[string][]exCase{}

	// line-snap: how line boxes are fitted to the grid of 30px that the sample makes.
	rows["line-snap"] = []exCase{
		gc("ls-0", "control: line-snap:none, 20px lines on a 30px grid", gridMake, 30, gb("a", 4, 20, "")),
		gc("ls-1", "line-snap:baseline, three 20px lines on a 30px grid", gridMake, 30, gb("a", 3, 20, "line-snap:baseline")),
		gc("ls-2", "line-snap:baseline, 30px lines: already on the grid", gridMake, 30, gb("a", 3, 30, "line-snap:baseline")),
		gc("ls-3", "line-snap:baseline, 24px lines", gridMake, 30, gb("a", 4, 24, "line-snap:baseline")),
		gc("ls-4", "line-snap:baseline, 15px lines (two per grid line)", gridMake, 30, gb("a", 5, 15, "line-snap:baseline")),
		gc("ls-5", "line-snap:baseline, 45px lines (taller than the grid)", gridMake, 30, gb("a", 3, 45, "line-snap:baseline")),
		gc("ls-6", "line-snap:baseline on a 24px grid, 20px lines", gridMake, 24, gb("a", 4, 20, "line-snap:baseline")),
		gc("ls-7", "line-snap:contain, 20px lines", gridMake, 30, gb("a", 3, 20, "line-snap:contain")),
		gc("ls-8", "line-snap:contain, 40px lines (two grid lines each)", gridMake, 30, gb("a", 3, 40, "line-snap:contain")),
		gc("ls-9", "line-snap:contain, 30px lines: already on the grid", gridMake, 30, gb("a", 3, 30, "line-snap:contain")),
		gc("ls-10", "text, heading with line-snap:none, text (the lines around it move)", gridMake, 30,
			gb("a", 2, 20, "line-snap:baseline"), gb("h", 1, 36, "line-snap:none"), gb("b", 2, 20, "line-snap:baseline")),
		gc("ls-11", "inherited: line-snap:baseline on the grid's element, blocks write nothing", gridMake+";line-snap:baseline", 30,
			gb("a", 3, 20, ""), gb("b", 2, 24, "")),
		gc("ls-12", "inherited, then overridden: the second block says none", gridMake+";line-snap:baseline", 30,
			gb("a", 2, 20, ""), gb("b", 2, 20, "line-snap:none")),
		gc("ls-13", "line-snap:center  (not a value: dropped, lines stack normally)", gridMake, 30, gb("a", 3, 20, "line-snap:center")),
	}

	// line-grid: which grid a block snaps to.
	rows["line-grid"] = []exCase{
		gc("lg-0", "the element makes the grid (create, 30px); the block matches it", gridMake, 30, gb("a", 3, 20, "line-snap:baseline")),
		gc("lg-1", "create on a 24px grid, 16px lines", gridMake, 24, gb("a", 3, 16, "line-snap:baseline")),
		gc("lg-2", "no create: the block snaps to the grid it is in (24px)", "", 24, gb("a", 3, 20, "line-snap:baseline")),
		gc("lg-3", "line-grid:match-parent written on the block: the same grid", gridMake, 30, gb("a", 3, 20, "line-grid:match-parent;line-snap:baseline")),
		gc("lg-4", "a block creates its own 20px grid; the next block still uses the 30px one", gridMake, 30,
			gb("a", 2, 20, "line-grid:create;line-snap:baseline"), gb("b", 3, 20, "line-snap:baseline")),
		gc("lg-5", "a 20px grid made by a block; its 15px child snaps to it", gridMake, 30,
			gb("a", 1, 20, "line-grid:create;line-snap:baseline", gb("k", 3, 15, "line-snap:baseline"))),
		gc("lg-6", "the same child with no create above it: the 30px grid", gridMake, 30,
			gb("a", 1, 20, "line-snap:baseline", gb("k", 3, 15, "line-snap:baseline"))),
		gc("lg-7", "a finer grid: a 12px grid made inside a 30px one", gridMake, 30,
			gb("a", 1, 12, "line-grid:create;line-snap:baseline", gb("k", 3, 10, "line-snap:baseline"))),
		gc("lg-8", "three grids in a row: 30px, 20px, then back to match", gridMake, 30,
			gb("a", 2, 20, "line-snap:baseline"), gb("b", 2, 24, "line-grid:create;line-snap:baseline"), gb("c", 2, 20, "line-snap:baseline")),
		gc("lg-9", "grid inside grid inside grid", gridMake, 36,
			gb("a", 1, 24, "line-grid:create", gb("b", 1, 16, "line-grid:create", gb("c", 3, 12, "line-snap:baseline")))),
		gc("lg-10", "line-grid:match  (not a value: dropped, so the block matches)", gridMake, 30, gb("a", 3, 20, "line-grid:match;line-snap:baseline")),
		gc("lg-11", "a block that makes a grid and snaps its own box to it", gridMake, 30,
			gb("a", 1, 20, "line-grid:create;box-snap:block-start", gb("k", 2, 20, "")), gb("b", 1, 14, "box-snap:block-start")),
	}

	// box-snap: where a block starts.
	rows["box-snap"] = []exCase{
		gc("bx-0", "control: box-snap:none", gridMake, 30, gb("a", 2, 20, ""), gb("b", 1, 20, ""), gb("c", 3, 20, "")),
		gc("bx-1", "box-snap:block-start", gridMake, 30, gb("a", 2, 20, "box-snap:block-start"), gb("b", 1, 20, "box-snap:block-start"), gb("c", 3, 20, "box-snap:block-start")),
		gc("bx-2", "box-snap:block-end", gridMake, 30, gb("a", 2, 20, "box-snap:block-end"), gb("b", 1, 20, "box-snap:block-end"), gb("c", 3, 20, "box-snap:block-end")),
		gc("bx-3", "box-snap:center", gridMake, 30, gb("a", 2, 20, "box-snap:center"), gb("b", 1, 20, "box-snap:center"), gb("c", 3, 20, "box-snap:center")),
		gc("bx-4", "box-snap:baseline  (first line's baseline)", gridMake, 30, gb("a", 2, 20, "box-snap:baseline"), gb("b", 1, 20, "box-snap:baseline"), gb("c", 3, 20, "box-snap:baseline")),
		gc("bx-5", "box-snap:last-baseline", gridMake, 30, gb("a", 2, 20, "box-snap:last-baseline"), gb("b", 1, 20, "box-snap:last-baseline"), gb("c", 3, 20, "box-snap:last-baseline")),
		gc("bx-6", "inherited: box-snap:block-start on the grid's element, blocks write nothing", gridMake+";box-snap:block-start", 30,
			gb("a", 2, 20, ""), gb("b", 1, 20, ""), gb("c", 3, 20, "")),
		gc("bx-7", "inherited, then overridden: the middle block says none", gridMake+";box-snap:block-start", 30,
			gb("a", 2, 20, ""), gb("b", 1, 20, "box-snap:none"), gb("c", 3, 20, "")),
		gc("bx-8", "box-snap:block-start on a 24px grid", gridMake, 24, gb("a", 2, 20, "box-snap:block-start"), gb("b", 1, 20, "box-snap:block-start"), gb("c", 3, 20, "box-snap:block-start")),
		gc("bx-9", "box-snap:baseline, 16px lines on a 24px grid", gridMake, 24, gb("a", 2, 16, "box-snap:baseline"), gb("b", 2, 16, "box-snap:baseline")),
		gc("bx-10", "box-snap:center on blocks as tall as whole grid lines", gridMake, 30, gb("a", 1, 30, "box-snap:center"), gb("b", 2, 30, "box-snap:center")),
		gc("bx-11", "box-snap:first-baseline  (not a value, baseline is: dropped)", gridMake, 30, gb("a", 2, 20, "box-snap:first-baseline"), gb("b", 3, 20, "box-snap:first-baseline")),
		gc("bx-12", "box-snap with line-snap on the same block", gridMake, 30, gb("a", 2, 20, "box-snap:block-start;line-snap:baseline"), gb("b", 3, 20, "box-snap:block-end;line-snap:baseline")),
	}

	return rows
}
