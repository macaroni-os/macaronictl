/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package pam

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The name of a variable must be usable also as {{ .Vars.<name> }}.
var varRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// NewVars returns the variables with the defaults in input and the
// values of flags applied. Every element of flags is in the format
// key=value. The value could contain any character (comma included).
func NewVars(defaults map[string]string, flags []string) (Vars, error) {
	ans := Vars{}
	for k, v := range defaults {
		ans[k] = v
	}

	for _, f := range flags {
		key, value, ok := strings.Cut(f, "=")
		key = strings.TrimSpace(key)
		if !ok || !varRegex.MatchString(key) {
			return nil, fmt.Errorf("Invalid variable %s. Expected key=value.", f)
		}
		ans[key] = value
	}

	return ans, nil
}

// Var returns the value of the variable or an error if the
// variable is not defined.
func (v Vars) Var(name string) (string, error) {
	value, ok := v[name]
	if !ok {
		return "", fmt.Errorf("Variable %s not defined. Use --var %s=<value>.", name, name)
	}
	return value, nil
}

// Has returns true if the variable is defined.
func (v Vars) Has(name string) bool {
	_, ok := v[name]
	return ok
}

// List returns the sorted list of the variables in the format key=value.
func (v Vars) List() []string {
	ans := []string{}
	for k, value := range v {
		ans = append(ans, k+"="+value)
	}
	sort.Strings(ans)
	return ans
}
