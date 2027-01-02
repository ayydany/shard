package terminal

import (
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ayydany/shard/core"
)

// Install runs the install.sh of an unpacked release.
func Install(folder string) error {
	out, err := exec.Command("/bin/bash", filepath.Join(folder, "shard", "install.sh")).CombinedOutput()
	if err != nil {
		return core.Problemf("The update did not install: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
