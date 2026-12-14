/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package pam

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var useRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9_+-]*$`)

// LoadUsesDefinitions reads the UsesFile of the templates directories.
// A USE flag of a directory overrides the USE flag with the same name
// of the previous directories. The USE flags are sorted by name.
func LoadUsesDefinitions(dirs []string) (*UsesDefinitions, error) {
	defs := make(map[string]*UseDefinition)
	vars := make(map[string]*VarDefinition)

	for _, dir := range dirs {
		file := filepath.Join(dir, UsesFile)
		data, err := os.ReadFile(file)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}

		d := &UsesDefinitions{}
		if err := yaml.Unmarshal(data, d); err != nil {
			return nil, fmt.Errorf("Error on parse %s: %s", file, err.Error())
		}

		for _, u := range d.Uses {
			if u == nil || !useRegex.MatchString(u.Name) {
				return nil, fmt.Errorf("Invalid USE flag in %s", file)
			}
			defs[u.Name] = u
		}

		for _, v := range d.Vars {
			if v == nil || !varRegex.MatchString(v.Name) {
				return nil, fmt.Errorf("Invalid variable in %s", file)
			}
			vars[v.Name] = v
		}
	}

	ans := &UsesDefinitions{Uses: []*UseDefinition{}}
	for _, u := range defs {
		ans.Uses = append(ans.Uses, u)
	}
	sort.Slice(ans.Uses, func(i, j int) bool { return ans.Uses[i].Name < ans.Uses[j].Name })

	ans.Vars = []*VarDefinition{}
	for _, v := range vars {
		ans.Vars = append(ans.Vars, v)
	}
	sort.Slice(ans.Vars, func(i, j int) bool { return ans.Vars[i].Name < ans.Vars[j].Name })

	return ans, nil
}

// Defaults returns the USE flags enabled by default.
func (d *UsesDefinitions) Defaults() []string {
	ans := []string{}
	for _, u := range d.Uses {
		if u.Default {
			ans = append(ans, u.Name)
		}
	}
	return ans
}

// DefaultVars returns the variables with a default value.
func (d *UsesDefinitions) DefaultVars() map[string]string {
	ans := make(map[string]string)
	for _, v := range d.Vars {
		if v.Default != nil {
			ans[v.Name] = *v.Default
		}
	}
	return ans
}

// UnknownVars returns the variables in input that aren't defined.
func (d *UsesDefinitions) UnknownVars(vars Vars) []string {
	known := make(map[string]bool, len(d.Vars))
	for _, v := range d.Vars {
		known[v.Name] = true
	}

	ans := []string{}
	for name := range vars {
		if !known[name] {
			ans = append(ans, name)
		}
	}
	sort.Strings(ans)
	return ans
}

// Get returns the definition of the USE flag or nil if the USE flag
// is not defined.
func (d *UsesDefinitions) Get(name string) *UseDefinition {
	for _, u := range d.Uses {
		if u.Name == name {
			return u
		}
	}
	return nil
}

// Unknown returns the USE flags in input that aren't defined.
func (d *UsesDefinitions) Unknown(uses Uses) []string {
	known := make(map[string]bool, len(d.Uses))
	for _, u := range d.Uses {
		known[u.Name] = true
	}

	ans := []string{}
	for name := range uses {
		if !known[name] {
			ans = append(ans, name)
		}
	}
	sort.Strings(ans)
	return ans
}

// NewUses returns the USE flags with the defaults in input enabled and
// the changes of flags applied. Every element of flags could contain
// one or more flags separated by comma or spaces. A flag with the "-"
// prefix disables the flag.
func NewUses(defaults, flags []string) (Uses, error) {
	ans := Uses{}
	for _, u := range defaults {
		ans[u] = true
	}

	for _, f := range flags {
		for _, u := range strings.FieldsFunc(f, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t'
		}) {
			enable := true
			if strings.HasPrefix(u, "-") {
				enable = false
				u = u[1:]
			} else if strings.HasPrefix(u, "+") {
				u = u[1:]
			}

			if !useRegex.MatchString(u) {
				return nil, fmt.Errorf("Invalid USE flag %s", f)
			}
			ans[u] = enable
		}
	}

	return ans, nil
}

// Use returns true if the USE flag is enabled.
func (u Uses) Use(flag string) bool { return u[flag] }

// Enabled returns the sorted list of the enabled USE flags.
func (u Uses) Enabled() []string {
	ans := []string{}
	for k, v := range u {
		if v {
			ans = append(ans, k)
		}
	}
	sort.Strings(ans)
	return ans
}
