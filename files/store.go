package files

import (
	"os"
	"path/filepath"
)

// writeFileAtomic replaces path with data. It writes a temporary file in the
// same directory and renames it into place, so a concurrent reader sees either
// the old file or the new one in full, never a truncated one. The file is
// created with mode 0600: the stores hold password hashes, the MFA secret,
// API keys, e-mail addresses and IP addresses.
//
// It does not serialise writers. Each store guards its read-modify-write
// cycle with its own mutex, so two updates cannot overwrite each other.
func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	// Remove the temporary file if anything fails before the rename.
	renamed := false
	defer func() {
		if !renamed {
			os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	renamed = true
	return nil
}
