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
	"sort"
	"strconv"
	"strings"
)

// Update generates the GRUB menu and executes the action of the options.
func (c *Config) Update(out io.Writer, options Options) error {
	if c.root == "/" && !options.DryRun && os.Geteuid() != 0 {
		return fmt.Errorf("updating the boot configuration requires root privileges")
	}
	if options.DeviceShift != "" {
		from, to, ok := strings.Cut(options.DeviceShift, ",")
		if !ok || from == "" || to == "" || strings.Contains(to, ",") {
			return fmt.Errorf("invalid device shift %q, expected FROM,TO", options.DeviceShift)
		}
	}
	mounted, err := c.MountBoot(options.DryRun)
	if err != nil {
		return err
	}
	defer mounted()
	menu, err := c.menu(options.DeviceShift)
	if err != nil {
		return err
	}
	state, err := c.state()
	if err != nil {
		return err
	}
	c.assignIDs(menu, state)
	var selected, attempted menuEntry
	for _, entry := range menu {
		if state.promote != "" && entry.kernelID == state.promote {
			attempted = entry
			break
		}
	}

	switch options.Action {
	case ActionAttempt, ActionSetDefault:
		if options.Identifier != "default" || options.Action == ActionSetDefault {
			selected, err = c.findKernel(menu, options.Identifier)
			if err != nil {
				return err
			}
		}
		attempted = menuEntry{}
		if options.Action == ActionAttempt {
			attempted = selected
		} else {
			state.currentDefault = selected.kernelID
		}
	case ActionSuccess:
		if c.root != "/" {
			return fmt.Errorf("boot success requires the running system")
		}
		data, err := os.ReadFile("/proc/cmdline")
		if err != nil {
			return err
		}
		id := param(string(data), "rand_id")
		if id != "" {
			state.last = id
		}
		if id != "" && state.promote == id && attempted.id != "" {
			state.currentDefault = id
		}
		attempted = menuEntry{}
	}
	defaultEntry := c.selectDefault(menu, state)
	for _, entry := range menu {
		if (options.RequireInitrds || entry.id == selected.id) && !options.DryRun && len(entry.missing) != 0 {
			return fmt.Errorf("%s: missing initramfs %s", entry.title, strings.Join(entry.missing, ", "))
		}
		fmt.Fprintf(out, "  %s", entry.title)
		if entry.id == defaultEntry.id {
			fmt.Fprint(out, " [default]")
		}
		if entry.id == attempted.id {
			fmt.Fprint(out, " [attempt]")
		}
		fmt.Fprintln(out)
	}
	if options.DryRun {
		fmt.Fprintf(out, "[dry-run mode] would generate %s\n", c.grubFile())
		return nil
	}

	if _, err := c.updateMicrocode(out, false); err != nil {
		fmt.Fprintf(out, "Warning: could not refresh CPU microcode: %v\n", err)
	}
	data, err := c.grubConfig(menu, defaultEntry, attempted)
	if err != nil {
		return err
	}
	if err := atomicWrite(c.grubFile(), []byte(data), func(path string) error {
		if _, err := grubCommand("grub-script-check", path); err != nil {
			return err
		}
		old, err := os.ReadFile(c.grubFile())
		if err == nil {
			if err := atomicWrite(c.grubFile()+".old", old, nil); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		// Record the IDs before publishing a menu that refers to them.
		return c.saveMap(state)
	}); err != nil {
		return err
	}
	switch options.Action {
	case ActionUpdate:
		if err := c.migrateNextEntry(attempted.id); err != nil {
			return err
		}
	case ActionAttempt:
		if err := c.saveID("promote_id", attempted.kernelID); err != nil {
			return err
		}
		if err := c.setNextEntry(attempted.id); err != nil {
			if attempted.id != "" {
				_ = c.saveID("promote_id", "")
			}
			return err
		}
	case ActionSetDefault, ActionSuccess:
		if state.last != "" {
			if err := c.saveID("last_id", state.last); err != nil {
				return err
			}
		}
		if err := c.saveID("default_id", state.currentDefault); err != nil {
			return err
		}
		if err := c.setNextEntry(""); err != nil {
			return err
		}
		if err := c.saveID("promote_id", ""); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "Updated %s\n", c.grubFile())
	return nil
}

// Translate positional next_entry settings left by ego to the new menu IDs.
func (c *Config) migrateNextEntry(attemptID string) error {
	env := filepath.Join(filepath.Dir(c.grubFile()), "grubenv")
	if _, err := os.Stat(env); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	values, err := grubCommand("grub-editenv", env, "list")
	if err != nil {
		return err
	}
	entry := param(values, "next_entry")
	if _, err := strconv.Atoi(entry); err != nil {
		return nil
	}
	return c.setNextEntry(attemptID)
}

func (c *Config) setNextEntry(id string) error {
	env := filepath.Join(filepath.Dir(c.grubFile()), "grubenv")
	if _, err := os.Stat(env); os.IsNotExist(err) {
		if id == "" {
			return nil
		}
		if _, err := grubCommand("grub-editenv", env, "create"); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if id == "" {
		_, err := grubCommand("grub-editenv", env, "unset", "next_entry")
		return err
	}
	_, err := grubCommand("grub-editenv", env, "set", "next_entry="+id)
	return err
}

// MountBoot mounts configured filesystems on the running system and returns
// a cleanup function for the mounts made by this call.
func (c *Config) MountBoot(dryRun bool) (func(), error) {
	var mounted []string
	cleanup := func() {
		for i := len(mounted) - 1; i >= 0; i-- {
			if _, err := grubCommand("umount", mounted[i]); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}
	if c.root != "/" {
		return cleanup, nil
	}
	entries, err := c.fstab()
	if os.IsNotExist(err) {
		return cleanup, nil
	}
	if err != nil {
		return cleanup, err
	}
	paths := map[string]bool{c.BootDir(): true}
	for _, section := range c.config.sections {
		if isMenuSection(section) {
			for _, scan := range strings.Fields(c.Get(section, "scan")) {
				paths[c.path(scan)] = true
			}
		}
	}
	mountInfo, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return cleanup, err
	}
	active := make(map[string]bool)
	for _, line := range strings.Split(string(mountInfo), "\n") {
		if fields := strings.Fields(line); len(fields) >= 5 {
			active[fields[4]] = true
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return strings.Count(entries[i].mountpoint, "/") < strings.Count(entries[j].mountpoint, "/")
	})
	for _, entry := range entries {
		if !paths[entry.mountpoint] || entry.mountpoint == "/" || active[entry.mountpoint] {
			continue
		}
		if dryRun {
			return cleanup, fmt.Errorf("mount %s before previewing its boot files", entry.mountpoint)
		}
		if _, err := grubCommand("mount", entry.mountpoint); err != nil {
			cleanup()
			return cleanup, err
		}
		mounted = append(mounted, entry.mountpoint)
	}
	return cleanup, nil
}
