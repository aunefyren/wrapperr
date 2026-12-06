package files

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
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

// staleTempFileAge is how old a temporary file must be before housekeeping
// treats it as left behind by a crash or a failed write.
const staleTempFileAge = time.Hour

// isTempFileName reports whether name is a temporary file written by
// writeFileAtomic (".users.json.tmp-123"), a poster download
// ("42.jpg.tmp-123") or an older Wrapperr version ("config-123.json.tmp").
func isTempFileName(name string) bool {
	return strings.Contains(name, ".tmp-") || strings.HasSuffix(name, ".json.tmp")
}

// RemoveStaleTempFiles deletes temporary files older than staleTempFileAge
// in dir, and in its subdirectories when recursive is set. A missing dir is
// not an error.
func RemoveStaleTempFiles(dir string, recursive bool) error {
	threshold := time.Now().Add(-staleTempFileAge)
	return filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			if path == dir && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if entry.IsDir() {
			if path != dir && !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if !isTempFileName(entry.Name()) {
			return nil
		}
		info, err := entry.Info()
		if err != nil || !info.ModTime().Before(threshold) {
			return nil
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		log.Println("[Housekeeping] Removed stale temporary file " + path + ".")
		return nil
	})
}
