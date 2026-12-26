package page

import "testing"

func TestHasDuplicateAttrID(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{`<p id="a"></p><p id="b"></p>`, false},
		{`<p id="a"></p><p id='a'></p>`, true},
		{`<p id="b"></p><p id=b></p>`, true},
		{`<p id="a"></p><p id=a/>`, true},
		{`<p id="a"></p><p data-id="a" x="id=a">id="ab"</p>`, false},
		{`<p ID="z"></p>`, true},
		{`<p id="a`, false},
		{`id=`, false},
	} {
		ids := map[string]int{"a": 0, "b": 0}
		if got := hasDuplicateAttrID(tc.src, ids); got != tc.want {
			t.Errorf("hasDuplicateAttrID(%q) = %v, want %v", tc.src, got, tc.want)
		}
	}
}
