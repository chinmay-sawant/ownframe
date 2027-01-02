package window

import (
	"errors"
	"testing"
)

func TestWithHighPerformanceGPU(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		changed  bool
	}{
		{"", "GpuPreference=2;", true},
		{"AutoHDREnable=1;", "AutoHDREnable=1;GpuPreference=2;", true},
		{"AutoHDREnable=1;SwapEffectUpgradeEnable=0", "AutoHDREnable=1;SwapEffectUpgradeEnable=0;GpuPreference=2;", true},
		{"OtherGpuPreference=1;", "OtherGpuPreference=1;GpuPreference=2;", true},
		// Every stored choice stays, including "let Windows decide".
		{"GpuPreference=0;", "GpuPreference=0;", false},
		{"GpuPreference=1;", "GpuPreference=1;", false},
		{"AutoHDREnable=1; gpupreference = 1;", "AutoHDREnable=1; gpupreference = 1;", false},
		{"SpecificAdapter=4098&1;GpuPreference=1073741824;", "SpecificAdapter=4098&1;GpuPreference=1073741824;", false},
	} {
		got, changed := withHighPerformanceGPU(tc.in)
		if got != tc.want || changed != tc.changed {
			t.Errorf("withHighPerformanceGPU(%q) = %q, %v, want %q, %v", tc.in, got, changed, tc.want, tc.changed)
		}
	}
}

// fakeGPUPreferences stands in for the registry, which tests must not touch.
type fakeGPUPreferences struct {
	settings map[string]string
	getErr   error
	sets     int
}

func (f *fakeGPUPreferences) get(exe string) (string, error) { return f.settings[exe], f.getErr }

func (f *fakeGPUPreferences) set(exe, settings string) error {
	f.sets++
	f.settings[exe] = settings

	return nil
}

func TestPreferHighPerformanceGPU(t *testing.T) {
	const exe, other = `C:\app\app.exe`, `C:\other.exe`
	f := &fakeGPUPreferences{settings: map[string]string{other: "GpuPreference=1;"}}
	for range 2 {
		if err := preferHighPerformanceGPU(f, exe); err != nil {
			t.Fatal(err)
		}
	}
	if f.sets != 1 || f.settings[exe] != gpuHighPerformance || f.settings[other] != "GpuPreference=1;" {
		t.Fatalf("after two launches: %d writes, settings %q", f.sets, f.settings)
	}

	// An unreadable value may hold a choice, so it must not be replaced.
	broken := &fakeGPUPreferences{settings: map[string]string{}, getErr: errors.New("unexpected type")}
	if err := preferHighPerformanceGPU(broken, exe); err == nil || broken.sets != 0 {
		t.Fatalf("unreadable settings: err = %v, %d writes", err, broken.sets)
	}
}
