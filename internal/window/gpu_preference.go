package window

import "strings"

const (
	gpuPreferenceName = "GpuPreference"
	// gpuHighPerformance is the value Windows Settings writes for "High
	// performance".
	gpuHighPerformance = gpuPreferenceName + "=2;"
)

// gpuPreferenceStore is the per-executable graphics settings Windows keeps.
type gpuPreferenceStore interface {
	// get returns the settings stored for exe, or "" when there are none.
	get(exe string) (string, error)
	set(exe, settings string) error
}

// preferHighPerformanceGPU asks for the high performance GPU for exe unless a
// preference is already stored.
func preferHighPerformanceGPU(store gpuPreferenceStore, exe string) error {
	settings, err := store.get(exe)
	if err != nil {
		return err
	}
	settings, changed := withHighPerformanceGPU(settings)
	if !changed {
		return nil
	}

	return store.set(exe, settings)
}

// withHighPerformanceGPU adds the high performance preference to a settings
// string such as "AutoHDREnable=1;" and keeps the rest. Any stored preference
// wins, including "let Windows decide" (0), because it is the user's choice.
func withHighPerformanceGPU(settings string) (string, bool) {
	for field := range strings.SplitSeq(settings, ";") {
		name, _, _ := strings.Cut(field, "=")
		if strings.EqualFold(strings.TrimSpace(name), gpuPreferenceName) {
			return settings, false
		}
	}
	if kept := strings.TrimSpace(settings); kept != "" && !strings.HasSuffix(kept, ";") {
		settings = kept + ";"
	}

	return settings + gpuHighPerformance, true
}
