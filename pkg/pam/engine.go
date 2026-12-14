/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package pam

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

func NewEngine(rootfs string, templatesDirs []string, uses Uses) *Engine {
	if rootfs == "" {
		rootfs = "/"
	}
	return &Engine{
		Rootfs:        rootfs,
		TemplatesDirs: templatesDirs,
		Uses:          uses,
		Vars:          Vars{},
	}
}

// EtcPath returns the path of the file under the /etc of the rootfs.
func (e *Engine) EtcPath(rel string) string {
	return filepath.Join(e.Rootfs, "etc", rel)
}

// scanTemplates returns the templates and the include files
// available in the templates directories indexed by the path
// relative to the templates dir.
func (e *Engine) scanTemplates() (map[string]string, map[string]string, error) {
	tmpls := make(map[string]string)
	incs := make(map[string]string)

	found := false
	for _, dir := range e.TemplatesDirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		found = true

		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			switch filepath.Ext(p) {
			case TemplateExt:
				tmpls[rel] = p
			case IncludeExt:
				incs[rel] = p
			}
			return nil
		})
		if err != nil {
			return nil, nil, fmt.Errorf("Error on read templates dir %s: %s",
				dir, err.Error())
		}
	}

	if !found {
		return nil, nil, fmt.Errorf("No templates directories found in %s",
			strings.Join(e.TemplatesDirs, ", "))
	}

	return tmpls, incs, nil
}

func sortedKeys(m map[string]string) []string {
	ans := make([]string, 0, len(m))
	for k := range m {
		ans = append(ans, k)
	}
	sort.Strings(ans)
	return ans
}

// Files returns the paths relative to /etc of the files managed by
// the templates.
func (e *Engine) Files() ([]string, error) {
	tmpls, _, err := e.scanTemplates()
	if err != nil {
		return nil, err
	}

	ans := []string{}
	for _, rel := range sortedKeys(tmpls) {
		ans = append(ans, strings.TrimSuffix(rel, TemplateExt))
	}
	return ans, nil
}

// Render generates the configuration files of all templates.
func (e *Engine) Render() ([]*ConfigFile, error) {
	tmpls, incs, err := e.scanTemplates()
	if err != nil {
		return nil, err
	}

	base := template.New("").Funcs(template.FuncMap{
		"use":    e.Uses.Use,
		"var":    e.Vars.Var,
		"hasVar": e.Vars.Has,
		"join":   strings.Join,
	})
	for _, rel := range sortedKeys(incs) {
		data, err := os.ReadFile(incs[rel])
		if err != nil {
			return nil, err
		}
		if _, err := base.New(rel).Parse(string(data)); err != nil {
			return nil, fmt.Errorf("Error on parse %s: %s", incs[rel], err.Error())
		}
	}

	ans := []*ConfigFile{}
	for _, rel := range sortedKeys(tmpls) {
		data, err := os.ReadFile(tmpls[rel])
		if err != nil {
			return nil, err
		}

		t, err := base.Clone()
		if err != nil {
			return nil, err
		}
		t, err = t.New(rel).Parse(string(data))
		if err != nil {
			return nil, fmt.Errorf("Error on parse %s: %s", tmpls[rel], err.Error())
		}

		file := strings.TrimSuffix(rel, TemplateExt)
		var buf bytes.Buffer
		err = t.Execute(&buf, &TemplateData{
			File:     file,
			Template: rel,
			Uses:     e.Uses.Enabled(),
			Vars:     e.Vars,
		})
		if err != nil {
			return nil, fmt.Errorf("Error on render %s: %s", tmpls[rel], err.Error())
		}

		ans = append(ans, &ConfigFile{
			Path:     file,
			Template: tmpls[rel],
			Content:  cleanContent(buf.Bytes()),
		})
	}

	return ans, nil
}

// cleanContent removes the empty lines and the trailing spaces of
// the rendered template. In this way the templates could be written
// with an action for line (like the cpp directives used by pambase).
func cleanContent(data []byte) []byte {
	var buf bytes.Buffer
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			continue
		}
		buf.WriteString(line + "\n")
	}
	return buf.Bytes()
}
