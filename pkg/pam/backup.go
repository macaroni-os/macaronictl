/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package pam

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"gopkg.in/yaml.v3"
)

func backupsDir(rootfs string) string {
	return filepath.Join(rootfs, BackupsDir)
}

// NewBackup returns a new backup of the operation. The directory is
// created only on the first file saved.
func NewBackup(rootfs, operation string, uses []string) *Backup {
	date := time.Now().Format(BackupDateFormat)
	dir := filepath.Join(backupsDir(rootfs), date)
	// Avoid conflicts with the backups of the same second.
	for i := 1; ; i++ {
		if _, err := os.Lstat(dir); os.IsNotExist(err) {
			break
		}
		date = fmt.Sprintf("%s.%d", time.Now().Format(BackupDateFormat), i)
		dir = filepath.Join(backupsDir(rootfs), date)
	}

	return &Backup{
		Date: date,
		Dir:  dir,
		Manifest: &BackupManifest{
			Operation: operation,
			Uses:      uses,
		},
	}
}

// IsEmpty returns true if the backup doesn't contain changes.
func (b *Backup) IsEmpty() bool {
	return len(b.Manifest.Files) == 0 && len(b.Manifest.Created) == 0
}

// Add saves the file of the system (src) with the path rel (relative
// to /etc) in the backup. If the file doesn't exist the file is
// registered as created.
func (b *Backup) Add(src, rel string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		if os.IsNotExist(err) {
			b.Manifest.Created = append(b.Manifest.Created, rel)
			return b.writeManifest()
		}
		return err
	}

	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	dst := filepath.Join(b.Dir, backupFilesDir, rel)
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(dst, data, info.Mode().Perm()); err != nil {
		return err
	}

	b.Manifest.Files = append(b.Manifest.Files, rel)
	return b.writeManifest()
}

// writeManifest updates the manifest after every file to have a
// consistent backup also if the operation fails in the middle.
func (b *Backup) writeManifest() error {
	if err := os.MkdirAll(b.Dir, 0700); err != nil {
		return err
	}
	data, err := yaml.Marshal(b.Manifest)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(b.Dir, BackupManifestFile), data, 0644)
}

// FilePath returns the path of the file saved in the backup.
func (b *Backup) FilePath(rel string) string {
	return filepath.Join(b.Dir, backupFilesDir, rel)
}

// GetBackup reads the backup of the date in input.
func GetBackup(rootfs, date string) (*Backup, error) {
	if date == "" || date != filepath.Base(date) || date == "." || date == ".." {
		return nil, fmt.Errorf("Invalid backup %s", date)
	}

	dir := filepath.Join(backupsDir(rootfs), date)
	data, err := os.ReadFile(filepath.Join(dir, BackupManifestFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("Backup %s not found", date)
		}
		return nil, err
	}

	manifest := &BackupManifest{}
	if err := yaml.Unmarshal(data, manifest); err != nil {
		return nil, fmt.Errorf("Invalid manifest of backup %s: %s", date, err.Error())
	}

	return &Backup{Date: date, Dir: dir, Manifest: manifest}, nil
}

// ListBackups returns the backups of the system sorted by date.
func ListBackups(rootfs string) ([]*Backup, error) {
	entries, err := os.ReadDir(backupsDir(rootfs))
	if err != nil {
		if os.IsNotExist(err) {
			return []*Backup{}, nil
		}
		return nil, err
	}

	ans := []*Backup{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := GetBackup(rootfs, e.Name())
		if err != nil {
			// Ignore directories without a valid manifest.
			continue
		}
		ans = append(ans, b)
	}

	sort.Slice(ans, func(i, j int) bool { return ans[i].Date < ans[j].Date })
	return ans, nil
}
