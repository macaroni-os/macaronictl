/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package boot

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	kernelspecs "github.com/macaroni-os/macaronictl/pkg/kernel/specs"
)

func (c *Config) fstab() ([]fstabEntry, error) {
	data, err := os.ReadFile(c.path("/etc/fstab"))
	if err != nil {
		return nil, err
	}
	var entries []fstabEntry
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(stripComment(line))
		if len(fields) >= 4 {
			entries = append(entries, fstabEntry{fields[0], fields[1], fields[2], fields[3]})
		}
	}
	return entries, nil
}

func (c *Config) menu(deviceShift string) ([]menuEntry, error) {
	var menu []menuEntry
	for _, section := range c.config.sections {
		if !isMenuSection(section) {
			continue
		}
		kind := strings.ToLower(c.Get(section, "type"))
		switch kind {
		case "", "linux", "xen":
			entries, err := c.linuxEntries(section, kind, deviceShift)
			if err != nil {
				return nil, err
			}
			menu = append(menu, entries...)
		case "linux16":
			image := c.path(c.Get(section, "kernel"))
			if _, err := os.Stat(image); err != nil {
				return nil, err
			}
			menu = append(menu, menuEntry{section: section, title: section, kind: kind, image: image})
		default:
			entry, err := c.chainEntry(section, kind, deviceShift)
			if err != nil {
				return nil, err
			}
			menu = append(menu, entry)
		}
	}
	if len(menu) == 0 {
		return nil, fmt.Errorf("%s: no matching boot entries", c.config.path)
	}
	return menu, nil
}

func (c *Config) linuxEntries(section, kind, deviceShift string) ([]menuEntry, error) {
	if kind == "" {
		kind = "linux"
	}
	var entries []menuEntry
	seen := make(map[string]bool)
	for _, scan := range strings.Fields(c.Get(section, "scan")) {
		dir := c.path(scan)
		patterns := strings.Fields(c.Get(section, "kernel"))
		for _, pattern := range patterns {
			if strings.HasPrefix(pattern, "-") {
				continue
			}
			base, glob := kernelPattern(pattern)
			for index, name := range []string{base, glob} {
				matches, err := filepath.Glob(filepath.Join(dir, name))
				if err != nil {
					return nil, c.settingError(section, "kernel", err.Error())
				}
				for _, path := range matches {
					file, err := os.Stat(path)
					if seen[path] || err != nil || !file.Mode().IsRegular() || strings.HasSuffix(path, ".sig") || excluded(patterns, filepath.Base(path)) {
						continue
					}
					seen[path] = true
					suffix := ""
					if bracket := strings.Index(pattern, "["); index == 1 && bracket >= 0 && bracket <= len(filepath.Base(path)) {
						suffix = filepath.Base(path)[bracket:]
					}
					params, err := c.linuxParams(section, deviceShift)
					if err != nil {
						return nil, err
					}
					entry := menuEntry{
						section: section, title: section + " - " + filepath.Base(path), kind: kind,
						image: path, params: params, mtime: file.ModTime(), gfxMode: c.Get(section, "gfxmode"),
					}
					for _, initrd := range strings.Fields(c.Get(section, "initrd")) {
						if strings.Contains(initrd, "[-v]") {
							initrd = strings.Replace(initrd, "[-v]", suffix, 1)
						}
						initrd = filepath.Join(filepath.Dir(path), initrd)
						if info, err := os.Stat(initrd); err == nil && info.Mode().IsRegular() {
							entry.initrds = append(entry.initrds, initrd)
						} else {
							entry.missing = append(entry.missing, initrd)
						}
					}
					if kind == "xen" {
						entry.xen = c.path(c.Get(section, "xenkernel"))
						entry.xenParams = c.Get(section, "xenparams")
					}
					entries = append(entries, entry)
				}
			}
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].mtime.After(entries[j].mtime)
	})
	return entries, nil
}

func kernelPattern(pattern string) (string, string) {
	start, end := strings.Index(pattern, "["), strings.LastIndex(pattern, "]")
	if start < 0 || end < start {
		return pattern, pattern
	}
	wild := pattern[start+1 : end]
	if wild == "-v" {
		wild = "-*"
	}
	return pattern[:start] + pattern[end+1:], pattern[:start] + wild + pattern[end+1:]
}

func excluded(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if !strings.HasPrefix(pattern, "-") {
			continue
		}
		base, glob := kernelPattern(pattern[1:])
		a, _ := filepath.Match(base, name)
		b, _ := filepath.Match(glob, name)
		if a || b {
			return true
		}
	}
	return false
}

func param(params, name string) string {
	for _, arg := range strings.Fields(params) {
		if value, ok := strings.CutPrefix(arg, name+"="); ok {
			return value
		}
	}
	return ""
}

func shiftDevice(device, shift string) string {
	from, to, ok := strings.Cut(shift, ",")
	if !ok {
		return device
	}
	for _, prefix := range []string{"/dev/", ""} {
		if rest, ok := strings.CutPrefix(device, prefix+from); ok && (rest == "" || rest[0] == 'p' || rest[0] >= '0' && rest[0] <= '9') {
			return prefix + to + rest
		}
	}
	return device
}

func (c *Config) linuxParams(section, deviceShift string) (string, error) {
	params := strings.Fields(c.Get(section, "params"))
	// The genkernel real_root=auto setting takes precedence over the
	// inherited root=auto setting.
	if param(strings.Join(params, " "), "real_root") == "auto" {
		filtered := params[:0]
		for _, arg := range params {
			if arg != "root=auto" {
				filtered = append(filtered, arg)
			}
		}
		params = filtered
	}
	var fstab []fstabEntry
	line := strings.Join(params, " ")
	if param(line, "root") == "auto" || param(line, "real_root") == "auto" || param(line, "rootfstype") == "auto" {
		var err error
		fstab, err = c.fstab()
		if err != nil {
			return "", err
		}
	}
	var resolvedRoot fstabEntry
	var rootDevice string
	for i, arg := range params {
		key, value, _ := strings.Cut(arg, "=")
		if key != "root" && key != "real_root" {
			continue
		}
		if value == "auto" {
			for _, entry := range fstab {
				if entry.mountpoint == "/" {
					resolvedRoot = entry
					break
				}
			}
			if resolvedRoot.device == "" {
				return "", fmt.Errorf("%s: could not resolve %s=auto from %s", section, key, c.path("/etc/fstab"))
			}
			value = resolvedRoot.device
			if flags := rootFlags(resolvedRoot.options); flags != "" {
				params = append(params, key+"flags="+flags)
			}
		}
		rootDevice = value
		params[i] = key + "=" + shiftDevice(value, deviceShift)
	}
	for i, arg := range params {
		if arg == "rootfstype=auto" {
			for _, entry := range fstab {
				if entry.device == rootDevice {
					params[i] = "rootfstype=" + entry.filesystem
					break
				}
			}
			if params[i] == arg {
				return "", fmt.Errorf("%s: could not resolve rootfstype=auto for %q", section, rootDevice)
			}
		}
	}
	if c.Get("boot", "terminal") == "serial" {
		console := fmt.Sprintf("console=ttyS%s,%s%s%s", c.Get("serial", "unit"), c.Get("serial", "speed"), string([]rune(c.Get("serial", "parity") + "n")[0]), c.Get("serial", "word"))
		params = append([]string{"console=tty0", console}, params...)
	}
	return strings.Join(params, " "), nil
}

func rootFlags(options string) string {
	var flags []string
	for _, option := range strings.Split(options, ",") {
		key, _, _ := strings.Cut(option, "=")
		switch key {
		case "", "async", "atime", "noatime", "auto", "noauto", "defaults",
			"rw", "ro", "suid", "nosuid", "dev", "nodev", "exec", "noexec",
			"nouser", "diratime", "nodiratime", "dirsync", "group", "iversion",
			"noiversion", "mand", "nomand", "_netdev", "relatime", "norelatime",
			"strictatime", "nostrictatime", "lazytime", "silent", "loud", "owner",
			"remount", "sync", "user", "users", "user_xattr", "nouser_xattr",
			"context", "fscontext", "defcontext", "rootcontext":
			continue
		}
		if !strings.HasPrefix(key, "x-") && !strings.HasPrefix(key, "x-systemd.") {
			flags = append(flags, option)
		}
	}
	return strings.Join(flags, ",")
}

func (c *Config) chainEntry(section, kind, deviceShift string) (menuEntry, error) {
	params := c.Get(section, "params")
	chainloader := param(params, "chainloader")
	switch kind {
	case "windows 7", "win7", "windows 8", "win8":
		if chainloader == "" {
			chainloader = "+4"
		}
	case "windows 10", "win10":
		if chainloader == "" {
			chainloader = "windows-platform-default"
		}
	case "dos", "msdos", "windows", "windows 2000", "win2000", "windows xp", "winxp", "windows vista", "vista", "haiku", "haiku os":
		if chainloader == "" {
			chainloader = "+1"
		}
	default:
		return menuEntry{}, c.settingError(section, "type", fmt.Sprintf("unsupported menu entry type %q", kind))
	}
	device := shiftDevice(param(params, "root"), deviceShift)
	if device == "" {
		return menuEntry{}, fmt.Errorf("%s: chainloader entry requires root=", section)
	}
	return menuEntry{section: section, title: section, kind: "chainloader", chainloader: chainloader, device: device}, nil
}

// ExcludeReferencedInitrds removes from the boot files the initrd images
// without kernel that are used by the menu entries. In this way the
// purge of the orphan initrd images doesn't remove the initrd used
// by the entries of /etc/boot.conf.
func (c *Config) ExcludeReferencedInitrds(bootFiles *kernelspecs.BootFiles) error {
	menu, err := c.menu("")
	if err != nil {
		return err
	}

	referenced := make(map[string]bool)
	for _, entry := range menu {
		for _, path := range entry.initrds {
			referenced[path] = true
		}
	}

	files := []*kernelspecs.KernelFiles{}
	for _, f := range bootFiles.Files {
		if f.Kernel == nil && f.Initrd != nil &&
			referenced[filepath.Join(bootFiles.Dir, f.Initrd.GetFilename())] {
			continue
		}
		files = append(files, f)
	}
	bootFiles.Files = files

	return nil
}
