/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package portage_test

import (
	"os"
	"path/filepath"

	"github.com/macaroni-os/macaronictl/pkg/portage"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("EtcUpdate CONFIG_PROTECT_MASK", func() {
	var root string

	write := func(path, content string) {
		f := filepath.Join(root, path)
		Expect(os.MkdirAll(filepath.Dir(f), 0755)).To(Succeed())
		Expect(os.WriteFile(f, []byte(content), 0644)).To(Succeed())
	}

	// Create a file with a pending update.
	pending := func(dir, name string) {
		write(filepath.Join(dir, name), "old")
		write(filepath.Join(dir, "._cfg0000_"+name), "new")
	}

	expectState := func(dir, name string, merged bool) {
		data, err := os.ReadFile(filepath.Join(root, dir, name))
		Expect(err).ToNot(HaveOccurred())
		cfg := filepath.Join(root, dir, "._cfg0000_"+name)
		if merged {
			Expect(string(data)).To(Equal("new"))
			Expect(cfg).ToNot(BeAnExistingFile())
		} else {
			Expect(string(data)).To(Equal("old"))
			Expect(cfg).To(BeAnExistingFile())
		}
	}

	// Run etc-update with the specified answers.
	runWith := func(opts *portage.EtcUpdateOpts, answers string) {
		r, w, err := os.Pipe()
		Expect(err).ToNot(HaveOccurred())
		_, err = w.WriteString(answers)
		Expect(err).ToNot(HaveOccurred())
		w.Close()
		stdin := os.Stdin
		os.Stdin = r
		defer func() {
			os.Stdin = stdin
			r.Close()
		}()
		Expect(portage.EtcUpdate(root, opts)).To(Succeed())
	}

	// Run etc-update answering -1 (exit) to the menu.
	run := func(opts *portage.EtcUpdateOpts) {
		runWith(opts, "-1\n")
	}

	BeforeEach(func() {
		root = GinkgoT().TempDir()
	})

	It("Merges masked files and directories", func() {
		write("/etc/profile.env", "export CONFIG_PROTECT_MASK='/etc/mask.conf  /etc/foo/ /etc/bar'")
		pending("/etc", "mask.conf")
		pending("/etc/foo/sub", "a.conf")
		pending("/etc/bar", "b.conf")
		pending("/etc/foobar", "c.conf")
		pending("/etc", "user.conf")

		run(portage.NewEtcUpdateOpts())

		expectState("/etc", "mask.conf", true)
		expectState("/etc/foo/sub", "a.conf", true)
		expectState("/etc/bar", "b.conf", true)
		expectState("/etc/foobar", "c.conf", false)
		expectState("/etc", "user.conf", false)
	})

	It("Keeps protected the paths more specific than the mask", func() {
		write("/etc/profile.env", "export CONFIG_PROTECT_MASK=\"/etc/foo\"\nexport CONFIG_PROTECT=\"/etc/foo/keep\"")
		pending("/etc/foo", "a.conf")
		pending("/etc/foo/keep", "b.conf")

		run(portage.NewEtcUpdateOpts())

		expectState("/etc/foo", "a.conf", true)
		expectState("/etc/foo/keep", "b.conf", false)
	})

	It("Uses the masks with custom paths too", func() {
		write("/etc/profile.env", `export CONFIG_PROTECT_MASK="/opt/conf/masked"`)
		pending("/opt/conf/masked", "a.conf")
		pending("/opt/conf", "b.conf")

		opts := portage.NewEtcUpdateOpts()
		opts.Paths = []string{"/opt/conf"}
		run(opts)

		expectState("/opt/conf/masked", "a.conf", true)
		expectState("/opt/conf", "b.conf", false)
	})

	It("Ignores the masks not yet present in profile.env", func() {
		write("/etc/profile.env", "export CONFIG_PROTECT_MASK='/etc/foo'")
		write("/etc/env.d/50a", `CONFIG_PROTECT_MASK="/etc/bar"`)
		pending("/etc/foo", "a.conf")
		pending("/etc/bar", "b.conf")

		run(portage.NewEtcUpdateOpts())

		expectState("/etc/foo", "a.conf", true)
		expectState("/etc/bar", "b.conf", false)
	})

	It("Merges multiple updates of the same file, the last wins", func() {
		write("/etc/profile.env", "export CONFIG_PROTECT_MASK='/etc/foo'")
		pending("/etc/foo", "a.conf")
		write("/etc/foo/._cfg0000_a.conf", "older")
		write("/etc/foo/._cfg0001_a.conf", "new")

		run(portage.NewEtcUpdateOpts())

		expectState("/etc/foo", "a.conf", true)
		Expect(filepath.Join(root, "/etc/foo/._cfg0001_a.conf")).ToNot(BeAnExistingFile())
	})

	It("Handles file names with regex characters", func() {
		write("/etc/profile.env", "export CONFIG_PROTECT_MASK='/etc/foo'")
		pending("/etc/foo", "c++")
		pending("/etc/foo", "a[1].conf")

		run(portage.NewEtcUpdateOpts())

		expectState("/etc/foo", "c++", true)
		expectState("/etc/foo", "a[1].conf", true)
	})

	It("Doesn't ask anything when all files are masked", func() {
		write("/etc/profile.env", `export CONFIG_PROTECT_MASK="/etc/foo"`)
		pending("/etc/foo", "a.conf")

		// Without input the menu returns an error.
		stdin := os.Stdin
		null, err := os.Open(os.DevNull)
		Expect(err).ToNot(HaveOccurred())
		os.Stdin = null
		defer func() {
			os.Stdin = stdin
			null.Close()
		}()

		Expect(portage.EtcUpdate(root, portage.NewEtcUpdateOpts())).To(Succeed())
		expectState("/etc/foo", "a.conf", true)
	})

	It("Handles file names with underscores", func() {
		write("/etc/profile.env", `export CONFIG_PROTECT_MASK="/etc/foo"`)
		pending("/etc/foo", "my_masked_file.conf")
		pending("/etc", "my_file.conf")
		pending("/etc", "_file.conf")
		write("/etc/._cfg0000_my_orphan.conf", "new")

		run(portage.NewEtcUpdateOpts())

		expectState("/etc/foo", "my_masked_file.conf", true)
		expectState("/etc", "my_file.conf", false)
		expectState("/etc", "_file.conf", false)
		Expect(filepath.Join(root, "/etc/._cfg0000_my_orphan.conf")).ToNot(BeAnExistingFile())
	})

	DescribeTable("Processes the files under the rootfs",
		func(answers, content string) {
			// Avoid the interactive sdiff.
			write("/etc/etc-update.conf", `merge_command="cp %new %merged"`)
			pending("/etc", "macaronictl-test.conf")
			f := filepath.Join(root, "/etc/macaronictl-test.conf")
			Expect(os.Chmod(f, 0600)).To(Succeed())

			runWith(portage.NewEtcUpdateOpts(), answers)

			data, err := os.ReadFile(f)
			Expect(err).ToNot(HaveOccurred())
			Expect(string(data)).To(Equal(content))
			Expect(filepath.Join(root,
				"/etc/._cfg0000_macaronictl-test.conf")).ToNot(BeAnExistingFile())

			// The mode of the original file is maintained.
			info, err := os.Stat(f)
			Expect(err).ToNot(HaveOccurred())
			Expect(info.Mode().Perm()).To(Equal(os.FileMode(0600)))
		},
		Entry("replace", "1\n1\n1\n", "new"),
		Entry("delete the update", "1\n1\n2\n", "old"),
		Entry("merge", "1\n1\n3\nyes\n", "new"),
		Entry("auto merge all", "-3\n", "new"),
		Entry("discard all", "-7\n", "old"),
	)
})
