package main

// mmDepthCases are the examples of math-depth: a chain of four boxes, the style
// written at each level given outermost first.
func mmDepthCases() []exCase {
	return []exCase{
		mmc("md-0", "control: nothing written, depth 0 all the way", "", "", "", ""),
		mmc("md-1", "math-depth:1 on the outer box, inherited by the rest", "math-depth:1", "", "", ""),
		mmc("md-2", "math-depth:2 on the outer box", "math-depth:2", "", "", ""),
		mmc("md-3", "math-depth:3 on the outer box", "math-depth:3", "", "", ""),
		mmc("md-4", "math-depth:-1: the text grows", "math-depth:-1", "", "", ""),
		mmc("md-5", "math-depth:add(1) at every level below the first (nested scripts)", "", "math-depth:add(1)", "math-depth:add(1)", "math-depth:add(1)"),
		mmc("md-6", "add(2) at level 1, then add(-1) at level 2", "", "math-depth:add(2)", "math-depth:add(-1)", ""),
		mmc("md-7", "auto-add under math-style:normal adds nothing", "math-style:normal", "math-depth:auto-add", "math-depth:auto-add", "math-depth:auto-add"),
		mmc("md-8", "auto-add under math-style:compact adds one at every level", "math-style:compact", "math-depth:auto-add", "math-depth:auto-add", "math-depth:auto-add"),
		mmc("md-9", "auto-add, with level 2 turning math-style back to normal", "math-style:compact", "math-depth:auto-add", "math-style:normal;math-depth:auto-add", "math-depth:auto-add"),
		mmc("md-10", "an integer, then add(-2) and an integer again", "math-depth:4", "math-depth:add(-2)", "", "math-depth:0"),
		mmc("md-11", "math-depth:add(1.5)  (not an integer: dropped, so depth 0)", "", "math-depth:add(1.5)", "", ""),
		mmc("md-12", "compact, auto-add, an integer, auto-add again", "math-style:compact", "math-depth:auto-add", "math-depth:3", "math-depth:auto-add"),
		mmc("md-13", "four levels of add(1): the script of a script of a script", "math-depth:add(1)", "math-depth:add(1)", "math-depth:add(1)", "math-depth:add(1)"),
	}
}

// mmStyleCases are the examples of math-style: a chain of three boxes.
func mmStyleCases() []exCase {
	return []exCase{
		mmc("ms-0", "control: math-style unset (normal, like display math)", "", "", ""),
		mmc("ms-1", "math-style:normal", "math-style:normal", "", ""),
		mmc("ms-2", "math-style:compact, inherited by the boxes inside", "math-style:compact", "", ""),
		mmc("ms-3", "compact on the second level only", "", "math-style:compact", ""),
		mmc("ms-4", "compact, then back to normal, then inherited", "math-style:compact", "math-style:normal", ""),
		mmc("ms-5", "normal, compact, normal", "math-style:normal", "math-style:compact", "math-style:normal"),
		mmc("ms-6", "compact with math-depth:auto-add at every level: it shrinks", "math-style:compact", "math-depth:auto-add", "math-depth:auto-add"),
		mmc("ms-7", "normal with math-depth:auto-add at every level: it does not", "math-style:normal", "math-depth:auto-add", "math-depth:auto-add"),
		mmc("ms-8", "compact from level 1, auto-add at level 2", "", "math-style:compact", "math-depth:auto-add"),
		mmc("ms-9", "compact, normal, compact", "math-style:compact", "math-style:normal", "math-style:compact"),
		mmc("ms-10", "compact beside math-depth:2", "math-style:compact;math-depth:2", "", ""),
		mmc("ms-11", "math-style:inline  (not a value: dropped)", "math-style:inline", "", ""),
		mmc("ms-12", "math-style:display  (not a value: dropped)", "math-style:display", "", ""),
	}
}

// mmShiftCases are the examples of math-shift: a chain of three boxes.
func mmShiftCases() []exCase {
	return []exCase{
		mmc("mh-0", "control: math-shift unset (normal)", "", "", ""),
		mmc("mh-1", "math-shift:normal", "math-shift:normal", "", ""),
		mmc("mh-2", "math-shift:compact, inherited by the boxes inside", "math-shift:compact", "", ""),
		mmc("mh-3", "compact on the second level only", "", "math-shift:compact", ""),
		mmc("mh-4", "compact, then back to normal", "math-shift:compact", "math-shift:normal", ""),
		mmc("mh-5", "normal, compact, then inherited", "math-shift:normal", "math-shift:compact", ""),
		mmc("mh-6", "compact on the last level only", "", "", "math-shift:compact"),
		mmc("mh-7", "compact, normal, compact", "math-shift:compact", "math-shift:normal", "math-shift:compact"),
		mmc("mh-8", "with math-style:compact too (they are separate)", "math-style:compact;math-shift:normal", "", ""),
		mmc("mh-9", "math-shift:compact with math-style:normal", "math-style:normal;math-shift:compact", "", ""),
		mmc("mh-10", "math-shift:cramped  (not a value: dropped)", "math-shift:cramped", "", ""),
		mmc("mh-11", "math-shift:compact, then math-shift:inherit", "math-shift:compact", "math-shift:inherit", ""),
	}
}
