package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
	"github.com/syndtr/goleveldb/leveldb/storage"
)

// Hydra owns its LOCK. If normal read-only access fails, copy only LevelDB's
// data files into private memory. Never copy the profile into a temp directory.
var levelName = regexp.MustCompile(`^(?:MANIFEST-([0-9]+)|([0-9]+)\.(log|ldb|sst))$`)

const maxSnapshot = 128 << 20

type levelFile struct {
	Name           string
	FD             storage.FileDesc
	Size, Modified int64
}

func inventory(dir string) ([]levelFile, error) {
	current := filepath.Join(dir, "CURRENT")
	info, err := os.Lstat(current)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 128 {
		return nil, errors.New("invalid CURRENT")
	}
	b, err := os.ReadFile(current)
	if err != nil {
		return nil, err
	}
	manifest := strings.TrimSpace(string(b))
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var result []levelFile
	remaining := int64(maxSnapshot)
	found := false
	for _, f := range files {
		m := levelName.FindStringSubmatch(f.Name())
		if m == nil {
			continue
		}
		kind := storage.TypeTable
		if m[1] != "" {
			if f.Name() != manifest {
				continue
			}
			kind = storage.TypeManifest
			found = true
		} else if m[3] == "log" {
			kind = storage.TypeJournal
		}
		n, err := strconv.ParseInt(m[1]+m[2], 10, 56)
		if err != nil {
			return nil, err
		}
		s, err := f.Info()
		if err != nil || !s.Mode().IsRegular() || s.Size() > remaining {
			return nil, errors.New("Hydra snapshot unavailable or over 128 MiB")
		}
		remaining -= s.Size()
		result = append(result, levelFile{f.Name(), storage.FileDesc{Type: kind, Num: n}, s.Size(), s.ModTime().UnixNano()})
	}
	if !found {
		return nil, errors.New("missing active manifest")
	}
	return result, nil
}

func copyLevelFile(dir string, f levelFile, mem storage.Storage) error {
	r, err := os.Open(filepath.Join(dir, f.Name))
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := mem.Create(f.FD)
	if err != nil {
		return err
	}
	_, err = io.CopyN(w, r, f.Size)
	closeErr := w.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func snapshotDB(dir string, opts *opt.Options) (*leveldb.DB, error) {
	files, err := inventory(dir)
	if err != nil {
		return nil, err
	}
	mem := storage.NewMemStorage()
	for _, f := range files {
		if err = copyLevelFile(dir, f, mem); err != nil {
			return nil, err
		}
		if f.FD.Type == storage.TypeManifest {
			if err = mem.SetMeta(f.FD); err != nil {
				return nil, err
			}
		}
	}
	after, err := inventory(dir)
	if err != nil || !reflect.DeepEqual(files, after) {
		return nil, errors.New("Hydra changed during snapshot")
	}
	return leveldb.Open(mem, opts)
}

func openLibrary(dir string) (*leveldb.DB, error) {
	opts := &opt.Options{ReadOnly: true, ErrorIfMissing: true, Strict: opt.StrictAll}
	db, err := leveldb.OpenFile(dir, opts)
	if err == nil {
		return db, nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(150 * time.Millisecond)
		}
		db, err = snapshotDB(dir, opts)
		if err == nil {
			return db, nil
		}
	}
	return nil, fmt.Errorf("Hydra busy or unreadable: %w", err)
}
