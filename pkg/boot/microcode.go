/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package boot

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Microcode regenerates the early CPU microcode image in the boot
// directories of the menu sections.
func (c *Config) Microcode(out io.Writer, dryRun bool) error {
	cleanup, err := c.MountBoot(dryRun)
	if err != nil {
		return err
	}
	defer cleanup()
	ok, err := c.updateMicrocode(out, dryRun)
	if err == nil && !ok {
		return fmt.Errorf("no installed microcode found for the running CPU")
	}
	return err
}

func (c *Config) updateMicrocode(out io.Writer, dryRun bool) (bool, error) {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false, err
	}
	var name string
	var firmware []string
	switch {
	case strings.Contains(string(data), "GenuineIntel"):
		name = "early_ucode.cpio"
		firmware, err = filepath.Glob(c.path("/lib/firmware/intel-ucode/*"))
	case strings.Contains(string(data), "AuthenticAMD"):
		name = "amd-uc.img"
		src := c.path("/lib/firmware/amd-ucode/" + name)
		if _, err := os.Stat(src); err == nil {
			firmware = []string{src}
		}
	}
	if err != nil || len(firmware) == 0 {
		return false, err
	}

	dirs := make(map[string]bool)
	for _, section := range c.config.sections {
		if !isMenuSection(section) {
			continue
		}
		for _, path := range strings.Fields(c.Get(section, "scan")) {
			dirs[c.path(path)] = true
		}
	}
	for dir := range dirs {
		path := filepath.Join(dir, name)
		if dryRun {
			fmt.Fprintf(out, "[dry-run mode] would generate %s\n", path)
			continue
		}
		if name == "early_ucode.cpio" {
			tmp, err := os.MkdirTemp(dir, ".microcode-")
			if err != nil {
				return false, err
			}
			defer os.RemoveAll(tmp)
			image := filepath.Join(tmp, name)
			if _, err := grubCommand("iucode_tool", append([]string{"--write-earlyfw=" + image}, firmware...)...); err != nil {
				return false, err
			}
			if err := os.Rename(image, path); err != nil {
				return false, err
			}
		} else {
			data, err := os.ReadFile(firmware[0])
			if err != nil {
				return false, err
			}
			if err := atomicWrite(path, data, nil); err != nil {
				return false, err
			}
		}
	}
	return len(dirs) != 0, nil
}
