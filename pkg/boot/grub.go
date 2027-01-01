/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package boot

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func grubCommand(binary string, args ...string) (string, error) {
	output, err := exec.Command(binary, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", binary, strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return strings.TrimSpace(string(output)), nil
}

func grubQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func (c *Config) grubFile() string {
	return filepath.Join(c.BootDir(), c.Get("grub", "dir"), c.Get("grub", "file"))
}

func (c *Config) probe(device bool, path, target string) (string, error) {
	binary := c.Get("grub", "grub-probe")
	if binary == "" {
		binary = "grub-probe"
	} else if _, err := exec.LookPath(binary); err != nil {
		binary = filepath.Base(binary)
	}
	args := []string{"--target=" + target}
	if device {
		args = append(args, "--device")
	}
	return grubCommand(binary, append(args, path)...)
}

// grubRoot returns the GRUB commands to load the modules and
// to set the root of the filesystem of the path. With grub/search none
// it returns an empty string for the files, without executing grub-probe:
// GRUB reads them from the device where it has been started. The devices
// of the chainloader entries are always searched.
func (c *Config) grubRoot(device bool, path string) (string, error) {
	if !device && c.Get("grub", "search") == "none" {
		return "", nil
	}

	ans := ""

	uuid, err := c.probe(device, path, "fs_uuid")
	if err != nil {
		return "", err
	}
	if uuid == "" {
		return "", fmt.Errorf("no GRUB filesystem UUID for %s", path)
	}

	for _, target := range []string{"abstraction", "partmap", "fs"} {
		modules, err := c.probe(device, path, target)
		if err != nil {
			return "", err
		}
		for _, module := range strings.Fields(modules) {
			if target == "partmap" && !strings.HasPrefix(module, "part_") {
				module = "part_" + module
			}
			ans += fmt.Sprintf("  insmod %s\n", grubQuote(module))
		}
	}
	ans += fmt.Sprintf("  search --no-floppy --fs-uuid --set=root %s\n", grubQuote(uuid))

	return ans, nil
}

func grubPath(path string) (string, error) {
	value, err := grubCommand("grub-mkrelpath", path)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(value, "/") {
		return "", fmt.Errorf("invalid GRUB path %q for %s", value, path)
	}
	return grubQuote(value), nil
}

// grubConfig returns the content of the GRUB configuration file.
func (c *Config) grubConfig(menu []menuEntry, defaultEntry, attempted menuEntry) (string, error) {
	ans := fmt.Sprintf(`%s
set timeout=%s
set default=%s
if [ -s $prefix/grubenv ]; then
  load_env
fi
if [ -n "$next_entry" ]; then
  set default="$next_entry"
  set boot_once=true
  set next_entry=
  save_env next_entry
fi
`, GeneratedMarker, c.Get("boot", "timeout"), grubQuote(defaultEntry.id))

	for _, key := range []string{"normal", "highlight"} {
		if value := c.Get("color", key); value != "" {
			ans += fmt.Sprintf("set menu_color_%s=%s\n", key, grubQuote(value))
		}
	}

	if c.Get("boot", "terminal") == "serial" {
		ans += fmt.Sprintf("serial --unit=%s --speed=%s --word=%s --parity=%s --stop=%s\n",
			grubQuote(c.Get("serial", "unit")), grubQuote(c.Get("serial", "speed")),
			grubQuote(c.Get("serial", "word")), grubQuote(c.Get("serial", "parity")),
			grubQuote(c.Get("serial", "stop")))
		ans += "terminal_input serial\nterminal_output serial\n"

	} else if mode := c.Get("display", "gfxmode"); mode != "" {
		ans += fmt.Sprintf("set gfxmode=%s\ninsmod all_video\n", grubQuote(mode))

		font := "$prefix/fonts/unicode.pf2"
		if value := c.Get("display", "font"); value != "" {
			path := c.displayPath(value)
			root, err := c.grubRoot(false, path)
			if err != nil {
				return "", err
			}
			ans += root

			font, err = grubPath(path)
			if err != nil {
				return "", err
			}
		}

		ans += fmt.Sprintf("if loadfont %s; then\n", font)
		ans += "  insmod gfxterm\n  terminal_output gfxterm\n"

		if background := c.Get("display", "background"); background != "" {
			path := c.displayPath(background)
			module := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
			if module == "jpg" {
				module = "jpeg"
			}
			switch module {
			case "png", "jpeg", "tga":
				root, err := c.grubRoot(false, path)
				if err != nil {
					return "", err
				}
				ans += root

				image, err := grubPath(path)
				if err != nil {
					return "", err
				}
				ans += fmt.Sprintf("  insmod %s\n  background_image %s\n", module, image)
			default:
				return "", c.settingError("display", "background", "expected a PNG, JPEG or TGA image")
			}
		}
		ans += "fi\n"
	}

	for _, entry := range menu {
		body, err := c.grubEntry(entry, entry.id == attempted.id)
		if err != nil {
			return "", fmt.Errorf("%s: %w", entry.title, err)
		}
		ans += fmt.Sprintf("\nmenuentry %s --id %s {\n%s}\n",
			grubQuote(entry.title), grubQuote(entry.id), body)
	}

	return ans, nil
}

func (c *Config) displayPath(path string) string {
	if filepath.IsAbs(path) {
		return c.path(path)
	}
	return filepath.Join(c.BootDir(), path)
}

// grubEntry returns the GRUB commands of the menu entry.
func (c *Config) grubEntry(entry menuEntry, attempt bool) (string, error) {
	if entry.kind == "chainloader" {
		return c.grubChainEntry(entry)
	}

	ans, err := c.grubRoot(false, entry.image)
	if err != nil {
		return "", err
	}
	image, err := grubPath(entry.image)
	if err != nil {
		return "", err
	}

	if entry.kind == "linux16" {
		ans += fmt.Sprintf("  linux16 %s\n", image)
		return ans, nil
	}

	if entry.gfxMode != "" && !strings.Contains(entry.params, "vga=") &&
		!strings.Contains(entry.params, "video=uvesafb:") {
		ans += "  set gfxpayload=keep\n"
	}

	params := entry.params
	if attempt {
		// The attempt parameters are used only on the boot
		// selected through next_entry.
		ans += fmt.Sprintf(`  if [ "$boot_once" = true ]; then
    set macaroni_attempt=%s
  else
    set macaroni_attempt=
  fi
`, grubQuote(c.Get(entry.section, "attemptparams")))
		params += " $macaroni_attempt"
	}
	params += " rand_id=" + grubQuote(entry.kernelID)

	if entry.kind == "xen" {
		xen, err := grubPath(entry.xen)
		if err != nil {
			return "", err
		}
		ans += fmt.Sprintf("  multiboot %s %s\n  module %s %s\n", xen, entry.xenParams, image, params)
	} else {
		ans += fmt.Sprintf("  linux %s %s\n", image, params)
	}

	// The early microcode image must be the first initrd.
	initrds := entry.initrds
	for _, name := range []string{"early_ucode.cpio", "amd-uc.img"} {
		path := filepath.Join(filepath.Dir(entry.image), name)
		if _, err := os.Stat(path); err == nil {
			initrds = append([]string{path}, initrds...)
			break
		}
	}
	if len(initrds) == 0 {
		return ans, nil
	}

	paths := []string{}
	for _, path := range initrds {
		value, err := grubPath(path)
		if err != nil {
			return "", err
		}
		paths = append(paths, value)
	}

	if entry.kind == "xen" {
		for _, path := range paths {
			ans += fmt.Sprintf("  module %s\n", path)
		}
	} else {
		ans += fmt.Sprintf("  initrd %s\n", strings.Join(paths, " "))
	}

	return ans, nil
}

// grubChainEntry returns the GRUB commands of a chainloader entry.
func (c *Config) grubChainEntry(entry menuEntry) (string, error) {
	device := entry.device
	if strings.Contains(device, "=") {
		var err error
		device, err = grubCommand("findfs", device)
		if err != nil {
			return "", err
		}
	}

	ans, err := c.grubRoot(true, device)
	if err != nil {
		return "", err
	}
	ans += "  insmod chain\n"

	if entry.chainloader == "windows-platform-default" {
		ans += `  if [ "$grub_platform" = efi ]; then
    chainloader /EFI/Microsoft/Boot/bootmgfw.efi
  else
    chainloader +4
  fi
`
	} else {
		ans += fmt.Sprintf("  chainloader %s\n", grubQuote(entry.chainloader))
	}

	return ans, nil
}
