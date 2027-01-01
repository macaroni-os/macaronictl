/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package boot

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func writeFile(path, content string, mode os.FileMode) {
	Expect(os.MkdirAll(filepath.Dir(path), 0755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), mode)).To(Succeed())
}

var _ = Describe("Boot", func() {

	var root string

	BeforeEach(func() {
		root = GinkgoT().TempDir()
	})

	Context("LoadConfig", func() {

		DescribeTable("returns the line of the invalid setting",
			func(config, expected string) {
				writeFile(filepath.Join(root, ConfigFile), config, 0644)

				_, err := LoadConfig(root, "", "")
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring(ConfigFile + expected))
			},
			Entry("unsupported bootloader", "boot {\n\tgenerate other\n}\n", ":2: unsupported bootloader"),
			Entry("unsupported search", "grub {\n\tsearch label\n}\n", ":2: unsupported search"),
			Entry("unclosed section", "boot {\n\ttimeout 5\n", ":2: expected '}'"),
			Entry("invalid kernel pattern", "\"Linux\" {\n\tkernel kernel[-v\n}\n", ":2: invalid kernel pattern"),
		)

		It("Read the configuration files of the paths in input", func() {
			writeFile(filepath.Join(root, "etc/boot/custom.conf"), "boot {\n\ttimeout 3\n}\n", 0644)
			writeFile(filepath.Join(root, "etc/boot/custom.defaults"),
				"boot {\n\tpath /boot\n\ttimeout 7\n\tautopick mtime\n}\ngrub {\n\tdir grub\n\tfile grub.cfg\n}\n", 0644)

			cfg, err := LoadConfig(root, "/etc/boot/custom.conf", "/etc/boot/custom.defaults")
			Expect(err).ToNot(HaveOccurred())
			Expect(cfg.Get("boot", "timeout")).To(Equal("3"))
			Expect(cfg.Get("boot", "autopick")).To(Equal("mtime"))
			Expect(cfg.Get("boot", "terminal")).To(Equal(""))
		})

		It("Fail if the defaults file in input is not present", func() {
			writeFile(filepath.Join(root, ConfigFile), "boot {\n\ttimeout 3\n}\n", 0644)

			_, err := LoadConfig(root, "", "/etc/boot/missing.defaults")
			Expect(err).To(HaveOccurred())

			cfg, err := LoadConfig(root, "", "")
			Expect(err).ToNot(HaveOccurred())
			Expect(cfg.Get("boot", "terminal")).To(Equal("video"))
		})
	})

	Context("Macaroni menu", func() {

		It("Generate the entries of every kernel", func() {
			writeFile(filepath.Join(root, ConfigFile),
				"boot {\n default \"Macaroni\"\n}\n"+
					"default {\n params root=auto rootfstype=auto\n}\n"+
					"\"Macaroni\" {\n kernel kernel[-v]\n initrd initramfs[-v]\n params += quiet\n}\n", 0644)
			writeFile(filepath.Join(root, "etc/fstab"), "UUID=root / ext4 defaults 0 1\n", 0644)
			for _, kind := range []string{"vanilla", "zen"} {
				suffix := "-" + kind + "-x86_64-6.12.8-macaroni"
				writeFile(filepath.Join(root, "boot/kernel"+suffix), "", 0644)
				writeFile(filepath.Join(root, "boot/initramfs"+suffix), "", 0644)
			}

			cfg, err := LoadConfig(root, "", "")
			Expect(err).ToNot(HaveOccurred())

			menu, err := cfg.menu("")
			Expect(err).ToNot(HaveOccurred())
			Expect(len(menu)).To(Equal(2))

			for _, entry := range menu {
				suffix := strings.TrimPrefix(filepath.Base(entry.image), "kernel")
				Expect(len(entry.initrds)).To(Equal(1))
				Expect(filepath.Base(entry.initrds[0])).To(Equal("initramfs" + suffix))
				Expect(entry.params).To(Equal("root=UUID=root rootfstype=ext4 quiet"))
			}

			var out bytes.Buffer
			Expect(cfg.Update(&out, Options{DryRun: true})).To(Succeed())
			_, err = os.Stat(cfg.grubFile())
			Expect(os.IsNotExist(err)).To(BeTrue())
		})
	})

	Context("GRUB menu", func() {

		It("Preserve the identifier of the attempted kernel", func() {
			validator, err := exec.LookPath("grub-script-check")
			if err != nil {
				Skip("grub-script-check is not installed")
			}

			tools := GinkgoT().TempDir()
			GinkgoT().Setenv("PATH", tools+":"+os.Getenv("PATH"))
			writeFile(filepath.Join(tools, "grub-probe"),
				"#!/bin/sh\ncase \"$1\" in\n--target=fs_uuid) echo abc;;\n--target=partmap) echo gpt;;\n--target=fs) echo ext2;;\nesac\n", 0755)
			writeFile(filepath.Join(tools, "grub-mkrelpath"),
				"#!/bin/sh\nprintf '/%s\\n' \"${1##*/}\"\n", 0755)

			writeFile(filepath.Join(root, ConfigFile),
				"\"Macaroni's Linux\" {\n kernel kernel[-v]\n params root=/dev/sda1 quiet\n}\n", 0644)
			writeFile(filepath.Join(root, "boot/kernel-vanilla-x86_64-6.12.8-macaroni"), "", 0644)
			writeFile(filepath.Join(root, stateDir, "random.map"),
				"OLDID:/boot/kernel-vanilla-x86_64-6.12.8-macaroni\n", 0644)
			writeFile(filepath.Join(root, stateDir, "promote_id"), "OLDID", 0644)

			cfg, err := LoadConfig(root, "", "")
			Expect(err).ToNot(HaveOccurred())

			var out bytes.Buffer
			Expect(cfg.Update(&out, Options{})).To(Succeed())

			output, err := exec.Command(validator, cfg.grubFile()).CombinedOutput()
			Expect(err).ToNot(HaveOccurred(), string(output))

			data, err := os.ReadFile(cfg.grubFile())
			Expect(err).ToNot(HaveOccurred())
			Expect(string(data)).To(ContainSubstring(GeneratedMarker))
			Expect(string(data)).To(ContainSubstring("rand_id='OLDID'"))
			Expect(string(data)).To(ContainSubstring("panic=10"))
		})

		It("Skip grub-probe with search none", func() {
			if _, err := exec.LookPath("grub-script-check"); err != nil {
				Skip("grub-script-check is not installed")
			}

			tools := GinkgoT().TempDir()
			GinkgoT().Setenv("PATH", tools+":"+os.Getenv("PATH"))
			// As in a chroot where the device of the rootfs isn't visible:
			// only the device of the chainloader entry is available.
			writeFile(filepath.Join(tools, "grub-probe"),
				"#!/bin/sh\n[ \"$2\" = --device ] || exit 1\ncase \"$1\" in\n--target=fs_uuid) echo abc;;\nesac\n", 0755)
			writeFile(filepath.Join(tools, "grub-mkrelpath"),
				"#!/bin/sh\nprintf '/%s\\n' \"${1##*/}\"\n", 0755)

			config := "\"Live\" {\n kernel kernel[-v]\n params root=live:CDLABEL=LIVE\n}\n" +
				"\"Windows\" {\n type win10\n params root=/dev/sda2\n}\n"
			writeFile(filepath.Join(root, "boot/kernel-vanilla-x86_64-6.12.8-macaroni"), "", 0644)

			writeFile(filepath.Join(root, ConfigFile), config, 0644)
			cfg, err := LoadConfig(root, "", "")
			Expect(err).ToNot(HaveOccurred())
			Expect(cfg.Update(&bytes.Buffer{}, Options{})).ToNot(Succeed())

			writeFile(filepath.Join(root, ConfigFile), "grub {\n search none\n}\n"+config, 0644)
			cfg, err = LoadConfig(root, "", "")
			Expect(err).ToNot(HaveOccurred())
			Expect(cfg.Update(&bytes.Buffer{}, Options{})).To(Succeed())

			data, err := os.ReadFile(cfg.grubFile())
			Expect(err).ToNot(HaveOccurred())
			live, windows, found := strings.Cut(string(data), "menuentry 'Windows'")
			Expect(found).To(BeTrue())
			Expect(live).To(ContainSubstring("  linux '/kernel-vanilla-x86_64-6.12.8-macaroni' root=live:CDLABEL=LIVE"))
			Expect(live).ToNot(ContainSubstring("search --no-floppy"))
			Expect(windows).To(ContainSubstring("search --no-floppy --fs-uuid --set=root 'abc'"))
		})

		It("Generate the serial terminal and the chainloader entries", func() {
			validator, err := exec.LookPath("grub-script-check")
			if err != nil {
				Skip("grub-script-check is not installed")
			}

			tools := GinkgoT().TempDir()
			GinkgoT().Setenv("PATH", tools+":"+os.Getenv("PATH"))
			writeFile(filepath.Join(tools, "grub-probe"),
				"#!/bin/sh\ncase \"$1\" in\n--target=fs_uuid) echo abc;;\n--target=partmap) echo gpt;;\n--target=fs) echo ext2;;\nesac\n", 0755)
			writeFile(filepath.Join(tools, "grub-mkrelpath"),
				"#!/bin/sh\nprintf '/%s\\n' \"${1##*/}\"\n", 0755)

			writeFile(filepath.Join(root, ConfigFile),
				"boot {\n terminal serial\n}\n"+
					"\"Macaroni\" {\n kernel kernel[-v]\n params root=/dev/sda1\n}\n"+
					"\"Windows\" {\n type win10\n params root=/dev/sda2\n}\n", 0644)
			writeFile(filepath.Join(root, "boot/kernel-vanilla-x86_64-6.12.8-macaroni"), "", 0644)

			cfg, err := LoadConfig(root, "", "")
			Expect(err).ToNot(HaveOccurred())

			var out bytes.Buffer
			Expect(cfg.Update(&out, Options{})).To(Succeed())

			output, err := exec.Command(validator, cfg.grubFile()).CombinedOutput()
			Expect(err).ToNot(HaveOccurred(), string(output))

			data, err := os.ReadFile(cfg.grubFile())
			Expect(err).ToNot(HaveOccurred())
			Expect(string(data)).To(ContainSubstring("terminal_input serial\nterminal_output serial\n"))
			Expect(string(data)).To(ContainSubstring("console=tty0 console=ttyS0,115200n8 root=/dev/sda1"))
			Expect(string(data)).To(ContainSubstring("  insmod chain\n  if [ \"$grub_platform\" = efi ]; then\n"))
			Expect(string(data)).To(ContainSubstring("  insmod 'part_gpt'\n"))
		})
	})
})
