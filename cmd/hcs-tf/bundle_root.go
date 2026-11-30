package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func isBundleRoot(path string) bool {
	info, err := os.Stat(filepath.Join(path, "manifests"))
	return err == nil && info.IsDir()
}

func resolveBundleRoot(executable, explicit string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}
	if executable == "" {
		var err error
		executable, err = os.Executable()
		if err != nil {
			return "", fmt.Errorf("resolve executable: %w", err)
		}
	}
	executable, err := filepath.Abs(executable)
	if err != nil {
		return "", fmt.Errorf("resolve executable path: %w", err)
	}
	executableDir := filepath.Dir(executable)
	candidates := []string{executableDir}
	platformDir := runtime.GOOS + "_" + runtime.GOARCH
	if filepath.Base(executableDir) == platformDir &&
		strings.EqualFold(filepath.Base(filepath.Dir(executableDir)), "bin") {
		candidates = append(candidates, filepath.Dir(filepath.Dir(executableDir)))
	}
	for _, candidate := range candidates {
		if isBundleRoot(candidate) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf(
		"cannot locate package root from executable %q; expected manifests beside the executable or two levels above bin/%s",
		executable,
		platformDir,
	)
}
