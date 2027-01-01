/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package boot

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const defaults = `boot {
	path /boot
	generate grub
	timeout 5
	terminal video
	autopick mtime
}
color {
	normal cyan/blue
	highlight blue/cyan
}
default {
	type linux
	scan /boot
	kernel bzImage[-v] kernel[-v] vmlinuz[-v] vmlinux[-v]
	params root=auto rootfstype=auto
	xenkernel /boot/xen.gz
	gfxmode text
	attemptparams panic=10
}
grub {
	dir grub
	file grub.cfg
}
serial {
	unit 0
	speed 115200
	word 8
	parity no
	stop 1
}
`

// LoadConfig reads and validates the boot configuration of the rootfs.
// The paths of the configuration file and of the defaults file are
// relative to the rootfs. An empty path means ConfigFile or DefaultsFile.
// If the defaults file is DefaultsFile and it isn't present the defaults
// embedded in macaronictl are used.
func LoadConfig(root, configFile, defaultsFile string) (*Config, error) {
	if root == "" {
		root = "/"
	}
	if configFile == "" {
		configFile = ConfigFile
	}
	if defaultsFile == "" {
		defaultsFile = DefaultsFile
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	cfg := &Config{root: root}
	cfg.config, err = readConfig(cfg.path(configFile))
	if err != nil {
		return nil, err
	}
	cfg.defaults, err = readConfig(cfg.path(defaultsFile))
	if errors.Is(err, os.ErrNotExist) && defaultsFile == DefaultsFile {
		cfg.defaults, err = parseConfig(strings.NewReader(defaults), "boot.conf.defaults")
	}
	if err != nil {
		return nil, err
	}
	if value := cfg.Get("boot", "generate"); value != "" && value != "grub" {
		return nil, cfg.settingError("boot", "generate", fmt.Sprintf("unsupported bootloader %q (expected grub)", value))
	}
	if value, err := strconv.Atoi(cfg.Get("boot", "timeout")); err != nil || value < 0 {
		return nil, cfg.settingError("boot", "timeout", "expected a non-negative integer")
	}
	if value := cfg.Get("grub", "search"); value != "" && value != "uuid" && value != "none" {
		return nil, cfg.settingError("grub", "search", fmt.Sprintf("unsupported search %q (expected uuid or none)", value))
	}
	for _, section := range append([]string{"default"}, cfg.config.sections...) {
		if section != "default" && !isMenuSection(section) {
			continue
		}
		if err := cfg.validatePatterns(section); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

func (c *Config) validatePatterns(section string) error {
	for _, key := range []string{"kernel", "initrd"} {
		item, ok := c.config.values[section][key]
		if !ok {
			item = c.defaults.values[section][key]
		}
		for _, pattern := range strings.Fields(item.value) {
			if !strings.ContainsAny(pattern, "[]") {
				continue
			}
			start, end := strings.Index(pattern, "["), strings.LastIndex(pattern, "]")
			if start < 0 || end <= start+1 || strings.Count(pattern, "[") != 1 || strings.Count(pattern, "]") != 1 {
				return c.settingError(section, key, fmt.Sprintf("invalid %s pattern %q", key, pattern))
			}
			if key == "initrd" && pattern[start:end+1] != "[-v]" {
				return c.settingError(section, key, "expected [-v] in initrd pattern")
			}
		}
	}
	return nil
}

func readConfig(path string) (configFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return configFile{}, err
	}
	defer f.Close()
	return parseConfig(f, path)
}

func parseConfig(reader io.Reader, path string) (configFile, error) {
	cfg := configFile{path: path, values: make(map[string]map[string]setting)}
	scanner := bufio.NewScanner(reader)
	var section string
	var line int
	fail := func(message string) (configFile, error) {
		return configFile{}, fmt.Errorf("%s:%d: %s", path, line, message)
	}
	for scanner.Scan() {
		line++
		raw := stripComment(scanner.Text())
		if raw == "" {
			continue
		}
		if section == "" {
			if !strings.HasSuffix(raw, "{") {
				return fail("expected a section followed by '{'")
			}
			name := strings.TrimSpace(strings.TrimSuffix(raw, "{"))
			if strings.HasPrefix(name, "\"") {
				var err error
				name, err = strconv.Unquote(name)
				if err != nil {
					return fail("invalid quoted section name")
				}
			} else if strings.ContainsAny(name, "{}\"") {
				return fail("invalid section name")
			}
			if name == "" || cfg.values[name] != nil {
				return fail(fmt.Sprintf("empty or duplicate section %q", name))
			}
			section = name
			cfg.sections = append(cfg.sections, section)
			cfg.values[section] = make(map[string]setting)
			continue
		}
		if raw == "}" {
			section = ""
			continue
		}
		fields := strings.Fields(raw)
		key := fields[0]
		if len(fields) < 2 || strings.ContainsAny(key, "{}[]\"=") || strings.HasSuffix(raw, "{") {
			return fail("expected a setting followed by its value or '}'")
		}
		value := strings.TrimSpace(strings.TrimPrefix(raw, key))
		if !balancedQuotes(value) {
			return fail("unterminated quoted value")
		}
		appendValue := fields[1] == "+="
		if appendValue {
			value = strings.TrimSpace(strings.TrimPrefix(value, "+="))
			if value == "" {
				return fail("expected a value after '+='")
			}
		}
		if previous, ok := cfg.values[section][key]; ok {
			if !appendValue {
				return fail(fmt.Sprintf("duplicate setting %q", key))
			}
			value = previous.value + " " + value
			appendValue = previous.append
		}
		cfg.values[section][key] = setting{value: value, append: appendValue, line: line}
	}
	if err := scanner.Err(); err != nil {
		return fail(err.Error())
	}
	if section != "" {
		return fail(fmt.Sprintf("expected '}' to close section %q before end of file", section))
	}
	return cfg, nil
}

func quotedCharacter(r rune, quote *rune, escaped *bool) {
	if *escaped {
		*escaped = false
		return
	}
	if r == '\\' && *quote != '\'' {
		*escaped = true
		return
	}
	if r == *quote {
		*quote = 0
	} else if *quote == 0 && (r == '\'' || r == '"') {
		*quote = r
	}
}

func stripComment(line string) string {
	var quote rune
	var escaped bool
	for i, r := range line {
		if r == '#' && quote == 0 && !escaped {
			return strings.TrimSpace(line[:i])
		}
		quotedCharacter(r, &quote, &escaped)
	}
	return strings.TrimSpace(line)
}

func balancedQuotes(value string) bool {
	var quote rune
	var escaped bool
	for _, r := range value {
		quotedCharacter(r, &quote, &escaped)
	}
	return quote == 0 && !escaped
}

func (c *Config) path(path string) string {
	return filepath.Join(c.root, path)
}

// BootDir returns the boot directory (boot/path) under the rootfs.
func (c *Config) BootDir() string {
	return c.path(c.Get("boot", "path"))
}

// Get returns the value of the setting key of the section. The
// menu sections inherit the settings of the default section.
func (c *Config) Get(section, key string) string {
	var value string
	if section != "default" && isMenuSection(section) {
		value = c.Get("default", key)
	}
	if item, ok := c.defaults.values[section][key]; ok {
		value = item.apply(value)
	}
	if item, ok := c.config.values[section][key]; ok {
		value = item.apply(value)
	}
	if decoded, err := strconv.Unquote(value); err == nil && strings.HasPrefix(value, "\"") {
		return decoded
	}
	return value
}

func (s setting) apply(value string) string {
	if s.append && value != "" {
		return value + " " + s.value
	}
	return s.value
}

func (c *Config) settingError(section, key, message string) error {
	if item, ok := c.config.values[section][key]; ok {
		return fmt.Errorf("%s:%d: %s", c.config.path, item.line, message)
	}
	return fmt.Errorf("%s:%d: %s", c.defaults.path, c.defaults.values[section][key].line, message)
}

func isMenuSection(section string) bool {
	switch section {
	case "boot", "default", "display", "color", "grub", "serial", "altboot":
		return false
	}
	return true
}

// ShowDefaults prints the default settings of the non menu sections.
func (c *Config) ShowDefaults(out io.Writer) error {
	for _, section := range c.defaults.sections {
		if isMenuSection(section) {
			continue
		}
		fmt.Fprintf(out, "%s {\n", section)
		keys := make([]string, 0, len(c.defaults.values[section]))
		for key := range c.defaults.values[section] {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool {
			return c.defaults.values[section][keys[i]].line < c.defaults.values[section][keys[j]].line
		})
		for _, key := range keys {
			value := c.defaults.values[section][key]
			op := ""
			if value.append {
				op = "+= "
			}
			fmt.Fprintf(out, "\t%s %s%s\n", key, op, value.value)
		}
		fmt.Fprintln(out, "}")
	}
	return nil
}
