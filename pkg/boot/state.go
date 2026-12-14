/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package boot

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func (c *Config) state() (kernelState, error) {
	state := kernelState{ids: make(map[string]string)}
	files := []struct {
		name  string
		value *string
	}{
		{"last_id", &state.last}, {"default_id", &state.currentDefault}, {"promote_id", &state.promote},
	}
	for _, file := range files {
		data, err := os.ReadFile(c.path(filepath.Join(stateDir, file.name)))
		if err != nil && !os.IsNotExist(err) {
			return state, err
		}
		*file.value = strings.TrimSpace(string(data))
	}
	mapping, err := os.ReadFile(c.path(filepath.Join(stateDir, "random.map")))
	if err != nil && !os.IsNotExist(err) {
		return state, err
	}
	for _, line := range strings.Split(string(mapping), "\n") {
		if id, name, ok := strings.Cut(line, ":"); ok {
			state.ids[name] = id
		}
	}
	return state, nil
}

func (c *Config) assignIDs(menu []menuEntry, state kernelState) {
	for i := range menu {
		entry := &menu[i]
		entry.id = "macaroni-" + stableID(entry.section+"\x00"+c.systemPath(entry.image))
		if entry.kind != "linux" && entry.kind != "xen" {
			continue
		}
		name := c.systemPath(entry.image)
		id := state.ids[name]
		if id == "" {
			id = stableID(name)
			state.ids[name] = id
		}
		entry.kernelID = id
	}
}

func stableID(value string) string {
	sum := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", sum[:12])
}

func (c *Config) systemPath(path string) string {
	if path == "" {
		return ""
	}
	rel, err := filepath.Rel(c.root, path)
	if err != nil {
		return path
	}
	return "/" + rel
}

func (c *Config) saveMap(state kernelState) error {
	var lines []string
	for name, id := range state.ids {
		lines = append(lines, id+":"+name)
	}
	sort.Strings(lines)
	return atomicWrite(c.path(filepath.Join(stateDir, "random.map")), []byte(strings.Join(lines, "\n")+"\n"), nil)
}

func (c *Config) saveID(file, value string) error {
	path := c.path(filepath.Join(stateDir, file))
	if value == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return atomicWrite(path, []byte(value+"\n"), nil)
}

func (c *Config) selectDefault(menu []menuEntry, state kernelState) menuEntry {
	for _, entry := range menu {
		if entry.kernelID != "" && entry.kernelID == state.currentDefault {
			return entry
		}
	}
	configured := c.Get("boot", "default")
	var best menuEntry
	for _, entry := range menu {
		if configured != "" && (entry.section == configured || filepath.Base(entry.image) == configured || c.systemPath(entry.image) == configured) {
			if best.id == "" || entry.mtime.After(best.mtime) {
				best = entry
			}
		}
	}
	if best.id != "" {
		return best
	}
	if configured == "" && c.Get("boot", "autopick") == "last-booted" {
		for _, entry := range menu {
			if state.last != "" && entry.kernelID == state.last {
				return entry
			}
		}
	}
	return menu[0]
}

func (c *Config) findKernel(menu []menuEntry, identifier string) (menuEntry, error) {
	for i, entry := range menu {
		if entry.kernelID != "" && (identifier == entry.id || identifier == c.systemPath(entry.image) || identifier == strconv.Itoa(i) || identifier == filepath.Base(entry.image)) {
			return entry, nil
		}
	}
	return menuEntry{}, fmt.Errorf("kernel %q is not in the boot menu", identifier)
}

func atomicWrite(path string, data []byte, validate func(string) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if validate != nil {
		if err := validate(file.Name()); err != nil {
			return err
		}
	}
	return os.Rename(file.Name(), path)
}
