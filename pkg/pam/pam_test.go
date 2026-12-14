/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package pam_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/macaroni-os/macaronictl/pkg/pam"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func writeFile(path, content string) {
	Expect(os.MkdirAll(filepath.Dir(path), 0755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), 0644)).To(Succeed())
}

func readFile(path string) string {
	data, err := os.ReadFile(path)
	Expect(err).ToNot(HaveOccurred())
	return string(data)
}

var _ = Describe("PAM", func() {

	Context("Uses", func() {
		It("Apply the flags to the defaults", func() {
			uses, err := pam.NewUses([]string{"pwquality", "elogind", "nullok", "sha512"},
				[]string{"pam_ssh,-nullok", "+debug -elogind"})
			Expect(err).ToNot(HaveOccurred())
			Expect(uses.Enabled()).To(Equal([]string{"debug", "pam_ssh", "pwquality", "sha512"}))
		})

		It("Reject an invalid flag", func() {
			_, err := pam.NewUses(nil, []string{"../foo"})
			Expect(err).To(HaveOccurred())
		})
	})

	Context("Vars", func() {
		It("Apply the flags to the defaults", func() {
			vars, err := pam.NewVars(map[string]string{"radius_server": "127.0.0.1", "timeout": "3"},
				[]string{"radius_server=10.0.0.1,10.0.0.2", "secret=a=b", "empty="})
			Expect(err).ToNot(HaveOccurred())
			Expect(vars.List()).To(Equal([]string{
				"empty=", "radius_server=10.0.0.1,10.0.0.2", "secret=a=b", "timeout=3"}))
			Expect(vars.Has("empty")).To(BeTrue())
			Expect(vars.Has("foo")).To(BeFalse())
		})

		It("Reject an invalid variable", func() {
			for _, f := range []string{"radius_server", "=value", "radius-server=1", "1var=1"} {
				_, err := pam.NewVars(nil, []string{f})
				Expect(err).To(HaveOccurred(), f)
			}
		})
	})

	Context("Uses definitions", func() {
		It("Merge the definitions of the templates directories", func() {
			tmp := GinkgoT().TempDir()
			sysDir := filepath.Join(tmp, "system")
			userDir := filepath.Join(tmp, "user")
			writeFile(filepath.Join(sysDir, pam.UsesFile), `
uses:
  - name: nullok
    default: true
    description: system nullok
  - name: debug
    description: debug
`)
			writeFile(filepath.Join(userDir, pam.UsesFile), `
uses:
  - name: nullok
    description: user nullok
  - name: custom
    default: true
    description: custom
`)
			defs, err := pam.LoadUsesDefinitions([]string{sysDir, filepath.Join(tmp, "nope"), userDir})
			Expect(err).ToNot(HaveOccurred())
			Expect(defs.Uses).To(HaveLen(3))
			Expect(defs.Uses[2].Name).To(Equal("nullok"))
			Expect(defs.Uses[2].Description).To(Equal("user nullok"))
			Expect(defs.Defaults()).To(Equal([]string{"custom"}))
			Expect(defs.Get("debug").Description).To(Equal("debug"))
			Expect(defs.Get("foo")).To(BeNil())

			uses, err := pam.NewUses(defs.Defaults(), []string{"foo,-bar"})
			Expect(err).ToNot(HaveOccurred())
			Expect(defs.Unknown(uses)).To(Equal([]string{"bar", "foo"}))
		})

		It("Merge the variables of the templates directories", func() {
			tmp := GinkgoT().TempDir()
			sysDir := filepath.Join(tmp, "system")
			userDir := filepath.Join(tmp, "user")
			writeFile(filepath.Join(sysDir, pam.UsesFile), `
vars:
  - name: radius_server
    default: 127.0.0.1
    description: system radius
  - name: radius_secret
    description: secret
`)
			writeFile(filepath.Join(userDir, pam.UsesFile), `
vars:
  - name: radius_server
    default: 10.0.0.1
    description: user radius
  - name: radius_timeout
    default: ""
    description: timeout
`)
			defs, err := pam.LoadUsesDefinitions([]string{sysDir, userDir})
			Expect(err).ToNot(HaveOccurred())
			Expect(defs.Vars).To(HaveLen(3))
			Expect(defs.Vars[1].Name).To(Equal("radius_server"))
			Expect(defs.Vars[1].Description).To(Equal("user radius"))
			Expect(defs.DefaultVars()).To(Equal(map[string]string{
				"radius_server": "10.0.0.1", "radius_timeout": ""}))

			vars, err := pam.NewVars(defs.DefaultVars(), []string{"foo=1", "radius_secret=s"})
			Expect(err).ToNot(HaveOccurred())
			Expect(defs.UnknownVars(vars)).To(Equal([]string{"foo"}))
		})

		It("Reject an invalid variable definition", func() {
			dir := GinkgoT().TempDir()
			writeFile(filepath.Join(dir, pam.UsesFile), "vars:\n  - name: radius-server\n")
			_, err := pam.LoadUsesDefinitions([]string{dir})
			Expect(err).To(HaveOccurred())
		})
	})

	Context("Diff", func() {
		It("Return the changed lines", func() {
			lines := pam.Diff([]byte("a\nb\nc\n"), []byte("a\nc\nd\n"))
			Expect(lines).To(Equal([]pam.DiffLine{
				{Op: ' ', Text: "a"},
				{Op: '-', Text: "b"},
				{Op: ' ', Text: "c"},
				{Op: '+', Text: "d"},
			}))
		})
	})

	Context("Engine", func() {
		var rootfs, sysDir, userDir string

		BeforeEach(func() {
			tmp := GinkgoT().TempDir()
			rootfs = filepath.Join(tmp, "rootfs")
			sysDir = filepath.Join(tmp, "system")
			userDir = filepath.Join(tmp, "user")

			writeFile(filepath.Join(sysDir, "defs.inc"),
				`{{ define "debug" }}{{ if use "debug" }} debug{{ end }}{{ end }}`)
			writeFile(filepath.Join(sysDir, "pam.d", "system-auth.tmpl"), `
auth		required	pam_env.so{{ template "debug" . }}
{{ if use "pam_ssh" }}
auth		sufficient	pam_ssh.so
{{ end }}
`)
			writeFile(filepath.Join(sysDir, "pam.d", "other.tmpl"), "system other\n")
			writeFile(filepath.Join(userDir, "pam.d", "other.tmpl"), "user other {{ .File }}\n")
		})

		newEngine := func(flags ...string) *pam.Engine {
			uses, err := pam.NewUses(nil, flags)
			Expect(err).ToNot(HaveOccurred())
			return pam.NewEngine(rootfs, []string{sysDir, userDir}, uses)
		}

		It("Render the templates", func() {
			files, err := newEngine("debug", "pam_ssh").Render()
			Expect(err).ToNot(HaveOccurred())
			Expect(files).To(HaveLen(2))

			Expect(files[0].Path).To(Equal("pam.d/other"))
			Expect(string(files[0].Content)).To(Equal("user other pam.d/other\n"))

			Expect(files[1].Path).To(Equal("pam.d/system-auth"))
			Expect(string(files[1].Content)).To(Equal(
				"auth\t\trequired\tpam_env.so debug\nauth\t\tsufficient\tpam_ssh.so\n"))
		})

		It("Render the variables", func() {
			writeFile(filepath.Join(userDir, "pam.d", "sshd.tmpl"),
				"session optional pam_motd.so motd={{ var \"motd\" }}{{ .Vars.motd_opts }}{{ if hasVar \"motd_dir\" }} motd_dir={{ var \"motd_dir\" }}{{ end }}\n")

			e := newEngine()
			e.Vars, _ = pam.NewVars(nil, []string{"motd=/etc/motd.local", "motd_opts= noupdate"})
			files, err := e.Render()
			Expect(err).ToNot(HaveOccurred())
			Expect(files[1].Path).To(Equal("pam.d/sshd"))
			Expect(string(files[1].Content)).To(Equal("session optional pam_motd.so motd=/etc/motd.local noupdate\n"))

			e.Vars["motd_dir"] = "/etc/motd.d"
			files, err = e.Render()
			Expect(err).ToNot(HaveOccurred())
			Expect(string(files[1].Content)).To(Equal("session optional pam_motd.so motd=/etc/motd.local noupdate motd_dir=/etc/motd.d\n"))

			// A variable used with var and not defined is an error.
			e.Vars = pam.Vars{}
			_, err = e.Render()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("Variable motd not defined"))
		})

		It("Fail without templates directories", func() {
			e := pam.NewEngine(rootfs, []string{filepath.Join(rootfs, "nope")}, pam.Uses{})
			_, err := e.Render()
			Expect(err).To(HaveOccurred())
		})

		It("Apply only the changed files with backup and restore them", func() {
			etcOther := filepath.Join(rootfs, "etc", "pam.d", "other")
			etcAuth := filepath.Join(rootfs, "etc", "pam.d", "system-auth")
			writeFile(etcOther, "old other\n")

			files, err := newEngine().Compare()
			Expect(err).ToNot(HaveOccurred())
			Expect(files[0].Status).To(Equal(pam.FileModified))
			Expect(files[1].Status).To(Equal(pam.FileNew))

			backup, _, err := newEngine().Apply()
			Expect(err).ToNot(HaveOccurred())
			Expect(backup).ToNot(BeNil())
			Expect(backup.Manifest.Operation).To(Equal("apply"))
			Expect(backup.Manifest.Files).To(Equal([]string{"pam.d/other"}))
			Expect(backup.Manifest.Created).To(Equal([]string{"pam.d/system-auth"}))
			Expect(readFile(backup.FilePath("pam.d/other"))).To(Equal("old other\n"))
			Expect(readFile(etcOther)).To(Equal("user other pam.d/other\n"))
			Expect(readFile(etcAuth)).To(Equal("auth\t\trequired\tpam_env.so\n"))

			// Without changes the files are not written and the backup
			// is not created.
			backup2, files, err := newEngine().Apply()
			Expect(err).ToNot(HaveOccurred())
			Expect(backup2).To(BeNil())
			Expect(pam.HasChanges(files)).To(BeFalse())

			// Only the modified file is written.
			backup3, _, err := newEngine("pam_ssh").Apply()
			Expect(err).ToNot(HaveOccurred())
			Expect(backup3.Manifest.Files).To(Equal([]string{"pam.d/system-auth"}))
			Expect(backup3.Manifest.Created).To(BeEmpty())

			backups, err := pam.ListBackups(rootfs)
			Expect(err).ToNot(HaveOccurred())
			Expect(backups).To(HaveLen(2))
			Expect(backups[0].Date).To(Equal(backup.Date))

			restored, current, err := pam.RestoreBackup(rootfs, backup.Date)
			Expect(err).ToNot(HaveOccurred())
			Expect(restored.Date).To(Equal(backup.Date))
			Expect(current).ToNot(BeNil())
			Expect(current.Manifest.Operation).To(Equal("restore"))
			Expect(readFile(etcOther)).To(Equal("old other\n"))
			_, err = os.Stat(etcAuth)
			Expect(os.IsNotExist(err)).To(BeTrue())

			_, _, err = pam.RestoreBackup(rootfs, "../../x")
			Expect(err).To(HaveOccurred())
		})

		It("Cleanup only the generated files", func() {
			etcOther := filepath.Join(rootfs, "etc", "pam.d", "other")
			etcAuth := filepath.Join(rootfs, "etc", "pam.d", "system-auth")
			etcCustom := filepath.Join(rootfs, "etc", "pam.d", "custom")
			generated := pam.GeneratedMarker + " from template pam.d/other.tmpl.\nother\n"
			writeFile(etcOther, generated)
			writeFile(etcAuth, "installed by pambase\n")
			writeFile(etcCustom, pam.GeneratedMarker+"\n")

			// Dry run doesn't touch the files.
			res, err := newEngine().Cleanup(false, true)
			Expect(err).ToNot(HaveOccurred())
			Expect(res.Removed).To(Equal([]string{"pam.d/other"}))
			Expect(res.Skipped).To(Equal([]string{"pam.d/system-auth"}))
			Expect(res.Backup).To(BeNil())
			Expect(readFile(etcOther)).To(Equal(generated))

			res, err = newEngine().Cleanup(false, false)
			Expect(err).ToNot(HaveOccurred())
			Expect(res.Removed).To(Equal([]string{"pam.d/other"}))
			Expect(res.Skipped).To(Equal([]string{"pam.d/system-auth"}))
			Expect(res.Backup.Manifest.Operation).To(Equal("cleanup"))
			Expect(readFile(res.Backup.FilePath("pam.d/other"))).To(Equal(generated))
			_, err = os.Stat(etcOther)
			Expect(os.IsNotExist(err)).To(BeTrue())
			Expect(readFile(etcAuth)).To(Equal("installed by pambase\n"))
			// Files without template are never removed.
			Expect(readFile(etcCustom)).To(Equal(pam.GeneratedMarker + "\n"))

			res, err = newEngine().Cleanup(true, false)
			Expect(err).ToNot(HaveOccurred())
			Expect(res.Removed).To(Equal([]string{"pam.d/system-auth"}))
			Expect(res.Skipped).To(BeEmpty())
			_, err = os.Stat(etcAuth)
			Expect(os.IsNotExist(err)).To(BeTrue())

			res, err = newEngine().Cleanup(true, false)
			Expect(err).ToNot(HaveOccurred())
			Expect(res.Backup).To(BeNil())
			Expect(res.Removed).To(BeEmpty())
		})

		It("Render the templates of contrib", func() {
			dirs := []string{"../../contrib/pam/templates"}
			defs, err := pam.LoadUsesDefinitions(dirs)
			Expect(err).ToNot(HaveOccurred())
			Expect(defs.Defaults()).To(Equal([]string{"elogind", "nullok", "pwquality", "sha512"}))
			for _, u := range defs.Uses {
				Expect(u.Description).ToNot(BeEmpty(), u.Name)
			}
			uses, _ := pam.NewUses(defs.Defaults(), nil)
			e := pam.NewEngine(rootfs, dirs, uses)
			files, err := e.Render()
			Expect(err).ToNot(HaveOccurred())
			Expect(files).To(HaveLen(9))
			for _, f := range files {
				content := string(f.Content)
				switch f.Path {
				case "pam.d/system-auth":
					Expect(content).To(ContainSubstring("pam_faillock.so preauth"))
					Expect(content).To(ContainSubstring("[default=die]\tpam_faillock.so authfail"))
					Expect(content).To(ContainSubstring("account\t\trequired\tpam_faillock.so"))
					Expect(content).To(ContainSubstring("password\trequired\tpam_pwquality.so difok=2"))
					Expect(content).To(ContainSubstring(
						"password\trequired\tpam_unix.so try_first_pass use_authtok nullok sha512 shadow\n"))
					Expect(content).ToNot(ContainSubstring("pam_cracklib"))
					Expect(strings.Contains(content, "\n\n")).To(BeFalse())
				case "pam.d/system-login":
					Expect(content).ToNot(ContainSubstring("pam_tally2"))
				}
				// The cleanup removes only the files with the marker.
				Expect(pam.IsGenerated(f.Content)).To(BeTrue(), f.Path)
			}

			// Without pwquality the password check and use_authtok are disabled.
			uses, _ = pam.NewUses(defs.Defaults(), []string{"-pwquality"})
			files, err = pam.NewEngine(rootfs, dirs, uses).Render()
			Expect(err).ToNot(HaveOccurred())
			for _, f := range files {
				if f.Path == "pam.d/system-auth" {
					Expect(string(f.Content)).ToNot(ContainSubstring("pam_pwquality"))
					Expect(string(f.Content)).ToNot(ContainSubstring("use_authtok"))
				}
			}

			// The optional stacks must render with the matching Kerberos
			// jumps and the passwdqc module.
			uses, _ = pam.NewUses(defs.Defaults(), []string{"pam_krb5", "pam_ssh", "passwdqc"})
			files, err = pam.NewEngine(rootfs, dirs, uses).Render()
			Expect(err).ToNot(HaveOccurred())
			for _, f := range files {
				if f.Path == "pam.d/system-auth" {
					content := string(f.Content)
					Expect(content).To(ContainSubstring("auth\t\t[success=4 default=ignore]\tpam_krb5.so"))
					Expect(content).To(ContainSubstring("account\t\t[success=2 default=ignore]\tpam_krb5.so"))
					Expect(content).To(ContainSubstring("password\t[success=1 default=ignore]\tpam_krb5.so"))
					Expect(content).To(ContainSubstring("password\trequired\tpam_passwdqc.so"))
				}
			}
		})

		It("Render pam_radius of contrib", func() {
			dirs := []string{"../../contrib/pam/templates"}
			defs, err := pam.LoadUsesDefinitions(dirs)
			Expect(err).ToNot(HaveOccurred())

			for _, v := range defs.Vars {
				Expect(v.Description).ToNot(BeEmpty(), v.Name)
			}

			var vars []string
			render := func(flags ...string) string {
				uses, err := pam.NewUses(defs.Defaults(), flags)
				Expect(err).ToNot(HaveOccurred())
				e := pam.NewEngine(rootfs, dirs, uses)
				e.Vars, err = pam.NewVars(defs.DefaultVars(), vars)
				Expect(err).ToNot(HaveOccurred())
				Expect(defs.UnknownVars(e.Vars)).To(BeEmpty())
				files, err := e.Render()
				Expect(err).ToNot(HaveOccurred())
				// The RADIUS configuration is not generated.
				Expect(files).To(HaveLen(9))
				for _, f := range files {
					if f.Path == "pam.d/system-auth" {
						return string(f.Content)
					}
				}
				Fail("pam.d/system-auth not generated")
				return ""
			}

			// Check that the success jump of the module lands at the end
			// of the auth stack.
			checkJump := func(content, module string, expected int) {
				auth := []string{}
				for _, line := range strings.Split(content, "\n") {
					if strings.HasPrefix(line, "auth\t") {
						auth = append(auth, line)
					}
				}
				for i, line := range auth {
					if strings.Contains(line, module) {
						Expect(line).To(ContainSubstring(fmt.Sprintf("[success=%d default=ignore]", expected)))
						Expect(i+expected+1).To(Equal(len(auth)), module)
						return
					}
				}
				Fail(module + " not found")
			}

			Expect(render()).ToNot(ContainSubstring("pam_radius"))

			content := render("pam_radius")
			Expect(content).To(ContainSubstring("\tpam_radius_auth.so try_first_pass\n"))
			checkJump(content, "pam_radius_auth.so", 4)

			content = render("pam_radius", "pam_krb5", "pam_ssh", "debug")
			Expect(content).To(ContainSubstring("\tpam_radius_auth.so try_first_pass debug\n"))
			checkJump(content, "pam_radius_auth.so", 5)
			checkJump(content, "pam_krb5.so", 4)

			// The options are added only with the variables.
			vars = []string{"radius_client_id=macaroni-01", "radius_retry=2", "radius_conf=/etc/pam_radius_custom.conf"}
			content = render("pam_radius")
			Expect(content).To(ContainSubstring(
				"\tpam_radius_auth.so conf=/etc/pam_radius_custom.conf client_id=macaroni-01 retry=2 try_first_pass\n"))
			checkJump(content, "pam_radius_auth.so", 4)

			// An empty client_id disables the NAS-Identifier.
			vars = []string{"radius_client_id="}
			Expect(render("pam_radius")).To(ContainSubstring("\tpam_radius_auth.so client_id= try_first_pass\n"))

			// Without pam_radius the variables are ignored.
			Expect(render()).ToNot(ContainSubstring("pam_radius"))
		})
	})
})
