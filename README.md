<p align="center">
  <img src="https://github.com/macaroni-os/macaroni-site/blob/master/site/static/images/logo.png">
</p>

# Macaroni OS System Management Tool

[![Build on push](https://github.com/macaroni-os/macaronictl/actions/workflows/push.yml/badge.svg)](https://github.com/macaroni-os/macaronictl/actions/workflows/push.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/macaroni-os/macaronictl)](https://goreportcard.com/report/github.com/macaroni-os/macaronictl)
[![CodeQL](https://github.com/macaroni-os/macaronictl/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/macaroni-os/macaronictl/actions/workflows/codeql-analysis.yml)

The Macaroni OS knife tool to control your system.

It contains the commands to control the kernels, generate initrd
images and the GRUB boot menu, manage the PAM configuration and more.


```
$ macaronictl --help
Copyright (c) 2020-2026 Macaroni OS - Daniele Rondina

Macaroni OS System Management Tool

Usage:
   [command]

Available Commands:
  boot        Manage the GRUB 2 boot menu using /etc/boot.conf.
  browser     Manage browsers bootstrap options.
  completion  Generate the autocompletion script for the specified shell
  env-update  Updates environment settings automatically.
  etc-update  Handle configuration file updates.
  help        Help about any command
  kernel      Manage system kernels and initrd.
  pam         Manage the PAM configuration files of the system.

Flags:
  -c, --config string   Macaronictl configuration file
  -d, --debug           Enable debug output.
  -h, --help            help for this command
  -v, --version         version for this command

Use " [command] --help" for more information about a command.
```

## env-update

The `env-update` command follow the portage `env-update` command with
same simplification.

The generation of the `/etc/csh.env` instead is created only when
(t)csh support is enabled (with `--csh` option or through configuration
file option).

The generation of the `/etc/environment.d/10-macaroni.conf` is created only when
systemd support is enabled (with `--systemd` option or through configuration
file option).

```bash
$> macaronictl env-update

$> macaronictl env-update --dry-run

$> macaronictl env-update --csh
```

## etc-update

The `etc-update` command follows the Portage `etc-update` logic with
some simplification.

It read the same `/etc/etc-update.conf` configuration file and it permits to
use `vim`, `emacs`.

The updates of the files matching the `CONFIG_PROTECT_MASK` paths (files or
directories) defined in `/etc/profile.env` are merged automatically, unless a more
specific `CONFIG_PROTECT` path exists. Additional masks could be defined
with the `--mask-path|-m` option.

```bash
$> macaronictl etc-update
```

Could be used to analyze a specific path too:

```bash
$> macaronictl etc-update -p /opt/myconf
```

## Kernel subcommands

### List

Get the list of the configured and installed kernel under the `/boot` directory.

```
$> macaronictl kernel list
|  KERNEL  | KERNEL VERSION |  TYPE   | HAS INITRD | HAS KERNEL IMAGE | HAS BZIMAGE,INITRD LINKS |
|----------|----------------|---------|------------|------------------|--------------------------|
| macaroni | 5.10.162       | vanilla | true       | true             | false                    |
| macaroni | 5.15.86        | vanilla | true       | true             | false                    |
| macaroni | 5.4.228        | vanilla | true       | true             | false                    |

```

### Available (from v0.7.0)

Get the list of the available kernel in the configured and enabled repositories:

```
$> macaronictl kernel available
|  KERNEL  | KERNEL VERSION | PACKAGE VERSION |    EOL    |  LTS  |  RELEASED  |  TYPE   |
|----------|----------------|-----------------|-----------|-------|------------|---------|
| macaroni | 4.14.305       | 4.14.305        | Jan, 2024 | true  | 2017-11-12 | vanilla |
| macaroni | 5.10.168       | 5.10.168        | Dec, 2026 | true  | 2020-12-13 | vanilla |
| macaroni | 5.15.94        | 5.15.94         | Oct, 2026 | true  | 2021-10-31 | vanilla |
| macaroni | 5.4.231        | 5.4.231         | Dec, 2025 | true  | 2019-11-24 | vanilla |
| macaroni | 6.1.12         | 6.1.12          | Dec, 2026 | true  | 2022-12-11 | vanilla |
| macaroni | 6.2.1          | 6.2.1           | N/A       | false | 2023-02-19 | vanilla |

```

or only the LTS kernels:

```
$> macaronictl kernel available --lts
|  KERNEL  | KERNEL VERSION | PACKAGE VERSION |    EOL    | LTS  |  RELEASED  |  TYPE   |
|----------|----------------|-----------------|-----------|------|------------|---------|
| macaroni | 4.14.305       | 4.14.305        | Jan, 2024 | true | 2017-11-12 | vanilla |
| macaroni | 5.10.168       | 5.10.168        | Dec, 2026 | true | 2020-12-13 | vanilla |
| macaroni | 5.15.94        | 5.15.94         | Oct, 2026 | true | 2021-10-31 | vanilla |
| macaroni | 5.4.231        | 5.4.231         | Dec, 2025 | true | 2019-11-24 | vanilla |
| macaroni | 6.1.12         | 6.1.12          | Dec, 2026 | true | 2022-12-11 | vanilla |

```


### Generate Initrd

```
$> macaronictl kernel gi --help
Rebuild Dracut initrd images.

$> # Generate all initrd images of the kernels available on boot dir.
$> macaronictl kernel geninitrd --all

$> # Generate all initrd images of the kernels available on boot dir
$> # and set the bzImage, Initrd links to one of the kernel available
$> # if not present or to the next release of the same kernel after the
$> # upgrade.
$> macaronictl kernel geninitrd --all --set-links

$> # Generate all initrd images of the kernels available on boot dir
$> # and set the bzImage, Initrd links to one of the kernel available
$> # if not present or to the next release of the same kernel after the
$> # upgrade. In addition, it purges old initrd images and update grub.cfg.
$> macaronictl kernel geninitrd --all --set-links --purge --grub

$> # Generate all initrd images of the kernels available on boot dir,
$> # purge old initrd images and regenerate the GRUB menu from the
$> # /etc/boot.conf file (like macaronictl boot update).
$> macaronictl kernel geninitrd --all --purge --boot-update

$> # Just show what dracut commands will be executed for every initrd images.
$> macaronictl kernel geninitrd --all --dry-run

$> # Generate the initrd image for the kernel 5.10.42
$> macaronictl kernel geninitrd --version 5.10.42

$> # Generate the initrd image for the kernel 5.10.42 and kernel type vanilla.
$> macaronictl kernel geninitrd --version 5.10.42 --ktype vanilla

$> # Generate the initrd image for the kernel 5.10.42 and kernel type vanilla
$> # and set the links bzImage, Initrd to the selected kernel/initrd.
$> macaronictl kernel geninitrd --version 5.10.42 --ktype vanilla

Usage:
   kernel geninitrd [flags]

Aliases:
  geninitrd, gi

Flags:
      --all                          Rebuild all images with kernel.
      --boot-conf string             Path of the boot configuration file used with --boot-update. (default "/etc/boot.conf")
      --boot-conf-defaults string    Path of the file with the default boot settings used with --boot-update. (default "/etc/boot.conf.defaults")
      --boot-update                  Update grub.cfg from /etc/boot.conf (like macaronictl boot update).
      --bootdir string               Directory where analyze kernel files. (default "/boot")
      --dracut-opts string           Override the default dracut options used on the initrd image generation.
                                     Set the MACARONICTL_DRACUT_ARGS env in alternative.
      --dry-run                      Dry run commands.
      --grub                         Update grub.cfg with grub-mkconfig.
  -h, --help                         help for geninitrd
      --kernel-profiles-dir string   Specify the directory where read the kernel types profiles supported. (default "/etc/macaroni/kernels-profiles/")
      --ktype string                 Specify the kernel type of the initrd image to build.
      --purge                        Clean orphan initrd images without kernel.
      --set-links                    Set bzImage and Initrd links for the selected kernel or update links of the upgraded kernel.
      --version string               Specify the kernel version of the initrd image to build.

Global Flags:
  -c, --config string   MacaroniCtl configuration file
  -d, --debug           Enable debug output.
```

## Boot subcommands

The `boot` subcommands generate the GRUB 2 boot menu (`/boot/grub/grub.cfg`)
from the file `/etc/boot.conf`, following the setup of the ego `boot-update`
command of Funtoo/Macaroni OS. The existing `/etc/boot.conf` files of ego
are supported without changes.

The default settings are read from `/etc/boot.conf.defaults` or, if the file
is not present, from the defaults embedded in `macaronictl` (see
`macaronictl boot show --defaults`). The menu sections inherit the settings
of the `default` section and a setting with `+=` appends its value to the
inherited value:

```
boot {
	generate grub
	default "Macaroni"
	timeout 3
}

"Macaroni" {
	kernel kernel[-v]
	initrd initramfs[-v]
	params += quiet
}
```

The kernel patterns with `[-v]` match the kernel images with a version
(for example `kernel-vanilla-x86_64-6.12.8-macaroni`) and the same suffix
is used to find the initrd image of every kernel. The values `root=auto`
and `rootfstype=auto` are resolved from `/etc/fstab`. Only GRUB is supported
as bootloader (`generate grub`).

Every entry searches the filesystem of its kernel through the UUID returned by
`grub-probe`. This is wrong when the menu is generated on a system different
from the one that will be booted, for example for a live ISO, and in a chroot
`grub-probe` could fail. With `search none` (default `uuid`) `grub-probe` isn't
executed for the kernels, the font and the background, and GRUB reads the files
from the device where it has been started:

```
grub {
	search none
}
```

The chainloader entries always search their device.

Before the generation of the menu the filesystems of the boot directories
defined in `/etc/fstab` and not mounted are mounted and then unmounted at
the end. The early CPU microcode image (`early_ucode.cpio` for Intel,
`amd-uc.img` for AMD) is regenerated and added to every Linux entry.

The `attempt` and `success` subcommands supply the same workflow of ego to
try a new kernel: the attempted kernel is used only for the next boot (with
the `attemptparams` parameters, default `panic=10`) and after the boot
`macaronictl boot success` promotes it as default. The identifiers of the
kernels are saved in `/etc/boot.d/config/kernel/` with the same format of ego.

When `macaronictl` is called as `boot-update` (for example through a symlink)
the arguments are passed to the `boot` command and the ego options
`--show-defaults`, `--show`, `--set-default` and `--check` are supported.

The option `--rootfs` (default `/`, or the `ROOT` env) defines the root
filesystem of the target system, the option `--dry-run` shows the menu
entries without writing the boot files and the option `--device-shift FROM,TO`
adjusts the devices references of the menu entries (for example `sda,sdb`).

The options `--boot-conf` (default `/etc/boot.conf`) and `--boot-conf-defaults`
(default `/etc/boot.conf.defaults`) define the paths, relative to the rootfs,
of the configuration file and of the defaults file. The embedded defaults are
used only when the default `/etc/boot.conf.defaults` is not present, a
missing file defined with `--boot-conf-defaults` is an error. The same options
are available on `macaronictl kernel geninitrd` with `--boot-update`.

```bash
# Regenerate the GRUB menu.
$> macaronictl boot update
$> macaronictl boot update --dry-run

# Try a kernel only for the next boot (by name or position in the menu)
# and, after the boot, promote it as default.
$> macaronictl boot attempt kernel-vanilla-x86_64-6.12.8-macaroni
$> macaronictl boot success

# Set the default kernel of the menu.
$> macaronictl boot set-default kernel-vanilla-x86_64-6.12.8-macaroni

# Show a setting or the default settings.
$> macaronictl boot show boot/timeout
$> macaronictl boot show --defaults

# Validate /etc/boot.conf.
$> macaronictl boot check

# Regenerate the CPU microcode image.
$> macaronictl boot microcode

# Same commands with the ego syntax.
$> ln -s /usr/bin/macaronictl /usr/sbin/boot-update
$> boot-update
$> boot-update --show-defaults
$> boot-update --set-default kernel-vanilla-x86_64-6.12.8-macaroni
```

The command `macaronictl kernel geninitrd --boot-update` regenerates the
GRUB menu from `/etc/boot.conf` after the generation of the initrd images
(it's an alternative of the option `--grub` that uses `grub-mkconfig`).

```
$> macaronictl boot --help
Generate the GRUB 2 boot menu from the file /etc/boot.conf
compatible with the ego boot-update configuration.

Usage:
   boot [flags]
   boot [command]

Available Commands:
  attempt     Try a kernel for the next boot.
  check       Validate the boot configuration.
  microcode   Regenerate the CPU microcode image.
  set-default Set the default kernel of the menu.
  show        Show the boot settings.
  success     Record the boot and promote the attempted kernel.
  update      Regenerate the GRUB menu.

Flags:
      --boot-conf string            Path of the boot configuration file (relative to the rootfs). (default "/etc/boot.conf")
      --boot-conf-defaults string   Path of the file with the default boot settings (relative to the rootfs). (default "/etc/boot.conf.defaults")
      --check                       Validate the file /etc/boot.conf.
      --device-shift string         Adjust the devices references in the format FROM,TO.
      --dry-run                     Show the boot menu without write the boot files.
  -h, --help                        help for boot
      --rootfs string               Override the root filesystem of the target system. Set the ROOT env in alternative. (default "/")
      --set-default string          Set the default kernel image.
      --show string                 Show the value of a setting in the format section/key.
      --show-defaults               Show the default boot settings.

Global Flags:
  -c, --config string   Macaronictl configuration file
  -d, --debug           Enable debug output.
```

## Browser subcommands (from v0.9.0)

In order to configure default startup options of the available browsers,
`macaronictl` supplies commands to create a script wrapper with default
options to use, options that could be customized by the user with the same tool.

At the moment the supported browsers are `Brave` and `Google Chrome`.

This needs is started with the upgrade of Chromium engine 117.x where the default flags
are related to the 3d acceleration, this breaks old computers with poor cards.
We prefer to support solutions with poor hardware by default.

```bash
$> macaronictl browser --help
Manage browsers binaries and their default bootstrap options.

Usage:
   browser [command]

Aliases:
  browser, b

Available Commands:
  available   List available browsers and their customization.
  configure   Configure bootstrap options of a specific browser.

Flags:
  -h, --help   help for browser

Global Flags:
  -c, --config string   Macaronictl configuration file
  -d, --debug           Enable debug output.

Use " browser [command] --help" for more information about a command.
```

### available

The `available` command show the list of available browsers and if it's present a system configuration and/or a user customization
of the startup flags.

```bash
$  macaronictl  browser available
|              PACKAGE              | PACKAGE VERSION | SYSTEM OPTIONS | USER OPTIONS |  ENGINE  |            BINARIES             |
|-----------------------------------|-----------------|----------------|--------------|----------|---------------------------------|
| www-client/brave-bin              | v1.59.117       | true           | true         | chromium | /usr/bin/brave-bin              |
| www-client/firefox                | v118.0.2        | false          | false        | N/A      | N/A                             |
| www-client/firefox-beta-bin       | v119.0          | false          | false        | N/A      | N/A                             |
| www-client/firefox-bin            | v118.0.2        | false          | false        | N/A      | N/A                             |
| www-client/google-chrome          | v118.0.5993.70  | false          | false        | chromium | /usr/bin/google-chrome-stable   |
| www-client/google-chrome-beta     | v119.0.6045.21  | false          | false        | chromium | /usr/bin/google-chrome-beta     |
| www-client/google-chrome-unstable | v120.0.6062.2   | false          | false        | chromium | /usr/bin/google-chrome-unstable |
| www-client/opera                  | v99.0.4788.9+1  | false          | false        | N/A      | N/A                             |
| www-client/vivaldi                | v6.2.3105.58    | false          | false        | N/A      | N/A                             |
| www-client/vivaldi-snapshot       | v6.4.3152.3     | false          | false        | N/A      | N/A                             |
```

### configure

The `configure` supply a way to setup the browser wrapper script used to start the binaries and configure the startup flags at system
level or at user level.

```bash
$> macaronictl  browser conf --help
Shows browsers available in configured repositories.

# Generate the system yaml file with the default options from catalog.
$> macaronictl browser conf www-client/brave-bin --system --defaults

# Generate the user yaml file with the default options from catalog.
$> macaronictl browser conf www-client/brave-bin --user --defaults

# Generate the user yaml file without options for the selected package.
$> macaronictl browser conf www-client/brave-bin --user --without-opts

# Generate the user yaml file awithout options and the user include file
# for the selected package.
$> macaronictl browser conf www-client/brave-bin --user --without-opts --exec

# Generate the binary script of the package and the system includes scripts.
# Normally, this command is executed on package finalizer.
$> macaronictl browser conf www-client/brave-bin --exec --system  --defaults

# Generate the user include and YAML files with the default options
$> macaronictl browser conf www-client/brave-bin --exec --user  --defaults

# Remove the user include file.
$> macaronictl browser conf www-client/brave-bin --purge --user

# Remove the sytem include file and the binary of the package
$> macaronictl browser conf www-client/brave-bin --purge --system

# Update the user include file. Normally, used when the user YAML file
# is been modified manually.
$> macaronictl browser conf www-client/brave-bin --user --only-update-includes

# Update the system include file. Normally, used when the user YAML file
# is been modified manually.
$> macaronictl browser conf www-client/brave-bin --system --only-update-includes

NOTE: It works only if the repositories are synced.

Usage:
   browser configure [pkg] [flags]

Aliases:
  configure, conf, c

Flags:
      --catalog-file string    Specify the directory of the catalog file of all engines options. (default "/usr/share/macaroni/browsers/catalog")
      --defaults               Set catalog defaults options to specified package.
      --exec                   Update script of the binary. Need root permissions.
  -h, --help                   help for configure
      --home-dir string        Override the directory of the user with engines options. (default "/home/geaaru/.local/share/macaroni/browsers")
      --only-update-includes   Update script includes file.
      --purge                  Remove system option from system. Need root permissions.
      --system                 Set bootstrap option on system. Need root permissions.
      --system-dir string      Override the directory of the system configuration with engines options. (default "/etc/macaroni/browsers")
      --user                   Set bootstrap option for user.
      --without-opts           Disable all options to specified package.

Global Flags:
  -c, --config string   Macaronictl configuration file
  -d, --debug           Enable debug output.
```

## PAM subcommands

The `pam` subcommands generate the PAM configuration files under `/etc`
from Golang templates and the USE flags in input, following the setup of
the Gentoo `pambase` package (`sys-libs/pam` ebuild of Macaroni OS).

The templates are read from `/usr/share/macaroni/pam/templates/` and from the
directory of the option `--pam-templates-dir`, whose templates override the
default templates with the same path. A template `<path>.tmpl` generates the
file `/etc/<path>` (for example `pam.d/system-auth.tmpl` generates
`/etc/pam.d/system-auth`). The files with extension `.inc` contain the
definitions (`{{ define "name" }}`) shared by all templates. In the templates
the function `use "flag"` returns `true` if the USE flag is enabled. The
empty lines of the generated files are removed. The default templates are
available under `contrib/pam/templates`.

The command uses the simple Golang Template engine and not the Helm engine
like in mark-devkit to reduce the size of the vendor directory.
For pam files we think that the simple template is pretty sufficient.

The generated `system-auth` stack uses `pam_faillock` for the failed login
counting and the `pwquality`/`passwdqc` USE flags to check the strength of
the new passwords with the `pam_pwquality`/`pam_passwdqc` modules (the
deprecated `pam_cracklib` module is not available in Linux-PAM >= 1.5).

The USE flags available, their description and their default value are
defined in the file `uses.yaml` of the templates directories. A USE flag of
`--pam-templates-dir` overrides the USE flag with the same name:

```yaml
uses:
  - name: pwquality
    default: true
    description: >-
      Check the strength of the new passwords with pam_pwquality.
```

The default templates enable `pwquality elogind nullok sha512` and support also
`consolekit`, `debug`, `minimal`, `mktemp`, `pam_krb5`, `pam_radius`, `pam_ssh`, `passwdqc`,
`securetty`, `selinux`, `systemd`. A USE flag not defined in `uses.yaml`
generates a warning.

The option `--var key=value` of the `compare` and `apply` commands defines a
variable available in the templates, for example an option of a module used
by a template of `--pam-templates-dir`. The option could be repeated and the
value could contain any character (comma included). In the templates:

* `{{ var "key" }}` returns the value of the variable and fails if the
  variable is not defined, to avoid configuration files with empty values;
* `{{ hasVar "key" }}` returns `true` if the variable is defined;
* `{{ .Vars.key }}` returns the value or an empty string.

The variables could be described in the `vars` section of `uses.yaml` with an
optional default value. A variable not defined in `uses.yaml` generates a
warning. The variables are shown by `macaronictl pam show-uses`.

```yaml
vars:
  - name: motd
    default: /etc/motd
    description: The message of the day shown by pam_motd.
```

```
# Template pam.d/sshd.tmpl of --pam-templates-dir.
session		optional	pam_motd.so motd={{ var "motd" }}
```

NOTE: The values of `--var` are visible in the process list and in the shell
history. Don't use the variables for secrets.

### pam_radius

The `pam_radius` USE flag authenticates the users with the RADIUS servers
through `pam_radius_auth` (it requires `sys-auth/pam_radius`). The module is
added in the auth stack of `system-auth` before `pam_krb5` and `pam_unix`: on
success it skips the next modules of the auth stack (like `pam_krb5`), on
failure or with the servers not reachable the password is checked by the next
modules, so the local users (like `root`) could always login. The users must
exist on the system (the account stack is managed by `pam_unix`) and
`pam_faillock` doesn't count the RADIUS authentications.

The RADIUS servers, their shared secrets and the timeouts are configured in
the file `/etc/pam_radius_auth.conf` of `sys-auth/pam_radius` (`server[:port] secret
[timeout]`), that is not generated by `macaronictl pam`: `pam_radius_auth`
doesn't accept them as module options. The other options of the module are
defined with the variables below and are added only if the variable is defined:

| Variable           | Option       | Description                                                     |
|--------------------|--------------|-----------------------------------------------------------------|
| `radius_client_id` | `client_id=` | The NAS-Identifier sent to the servers (default the PAM service, empty to disable it). |
| `radius_conf`      | `conf=`      | The configuration file with the servers (default `/etc/pam_radius_auth.conf`). |
| `radius_retry`     | `retry=`     | How many times a request is re-sent to a server without response. |

The values can't contain spaces.

```bash
$> macaronictl pam apply --use pam_radius

$> macaronictl pam apply --use pam_radius --var radius_client_id=macaroni-01 --var radius_retry=2
```

The option `--rootfs` (default `/`) defines the root filesystem of the target system.

```bash
# Show the USE flags available with their description (all or only
# the USE flags of --use).
$> macaronictl pam show-uses
$> macaronictl pam show-uses --use pam_ssh,nullok

# Compare the files generated with the system.
$> macaronictl pam compare --use pam_ssh --use -nullok --diff

# Write the new or modified files. The previous files are saved
# in /etc/macaroni/pam/backups/<date>/.
$> macaronictl pam apply --use pam_ssh,-nullok

# Authenticate with the RADIUS servers of /etc/pam_radius_auth.conf.
$> macaronictl pam apply --use pam_radius

# Remove from /etc the files generated by the templates (with backup).
# Only the files with the comment "# Generated by macaronictl pam" are
# removed, use --force to remove also the other files with the path of
# a template. With --dry-run the files are only shown.
$> macaronictl pam cleanup --dry-run
$> macaronictl pam cleanup

# Show the backups and restore one of them.
$> macaronictl pam backup
$> macaronictl pam backup --restore 20261212-153000
```
