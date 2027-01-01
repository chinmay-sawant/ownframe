//go:build windows

package window

import (
	"errors"
	"os"

	"golang.org/x/sys/windows/registry"
)

const gpuPreferenceKey = `Software\Microsoft\DirectX\UserGpuPreferences`

// requestHighPerformanceGPU stores the preference for the running executable.
// Windows reads it when the process first uses DXGI, so it must run before
// Ebiten creates its graphics device.
func requestHighPerformanceGPU() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, gpuPreferenceKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}

	return errors.Join(preferHighPerformanceGPU(registryGPUPreferences{key}, exe), key.Close())
}

type registryGPUPreferences struct{ key registry.Key }

func (r registryGPUPreferences) get(exe string) (string, error) {
	settings, _, err := r.key.GetStringValue(exe)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}

	return settings, err
}

func (r registryGPUPreferences) set(exe, settings string) error {
	return r.key.SetStringValue(exe, settings)
}
