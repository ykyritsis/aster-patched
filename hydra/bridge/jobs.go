package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type request struct {
	Action, ID, Key, Location, Program, Root, GameKey, Provider, Direct, Title string
	Sources                                                                    []string
}
type job struct {
	ID, Key, Folder, Tag, Program, Ready, Provider, GameKey, Title string
	Total                                                          int64
	Complete                                                       bool
}

var validID = regexp.MustCompile("^hydraneo-[a-f0-9]{64}$")

func jobFile(id string) string {
	base := os.Getenv("LOCALAPPDATA")
	if !local(base) || !validID.MatchString(id) {
		return ""
	}
	return filepath.Join(base, "Aster", "HydraInstalls", id+".json")
}
func loadJob(id string) job {
	if !validID.MatchString(id) {
		return job{}
	}
	var j job
	if readJSON(jobFile(id), &j) != nil || j.ID != id || !local(j.Folder) || !strings.HasPrefix(filepath.Base(j.Folder), "Aster-"+id[9:19]+"-") {
		return job{}
	}
	return j
}
func (j job) save() error {
	path := jobFile(j.ID)
	if path == "" {
		return errors.New("Local profile unavailable")
	}
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	tmp, e := staged(filepath.Dir(path), "job-*", raw(j))
	if e != nil {
		return e
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, path)
}
func (j *job) finish(ctx context.Context, report notify) error {
	part := filepath.Join(j.Folder, "download.part")
	f, e := os.Open(part)
	if e != nil {
		return e
	}
	var magic [2]byte
	_, e = io.ReadFull(f, magic[:])
	f.Close()
	if e != nil {
		return e
	}
	if string(magic[:]) == "MZ" {
		// Never run an installer. Show it in Explorer for manual review.
		if e = markDownload(part); e != nil {
			return e
		}
		j.Ready = j.Folder
		if e = os.Rename(part, filepath.Join(j.Folder, "setup.exe")); e != nil {
			return e
		}
	} else {
		dest, e := os.MkdirTemp(j.Folder, "Game-")
		if e != nil {
			return e
		}
		if e = unpack(ctx, part, dest, report); e != nil {
			os.RemoveAll(dest)
			return e
		}
		j.Ready = dest
	}
	if e = j.save(); e != nil {
		return e
	}
	if j.Ready != j.Folder {
		os.Remove(part)
	}
	return nil
}
func handle(ctx context.Context, q request, report notify) (any, error) {
	id := strings.TrimPrefix(q.ID, "hydra:")
	if !validID.MatchString(id) || jobFile(id) == "" {
		return nil, errors.New("Invalid Hydra game")
	}
	j := loadJob(id)
	switch q.Action {
	case "options":
		if j.Ready != "" && j.Program == "" {
			return map[string]string{"Ready": j.Ready}, nil
		}
		return sourceOptions(id, q)
	case "register":
		if j.Ready == "" || !playable(q.Program) || strings.EqualFold(q.Program, filepath.Join(j.Folder, "setup.exe")) {
			return nil, errors.New("Choose the installed game executable, not the installer.")
		}
		j.Program = q.Program
		return true, j.save()
	case "folder":
		if j.Ready == "" {
			return nil, errors.New("No completed download")
		}
		return j.Ready, nil
	case "cancel":
		if j.ID == "" {
			return true, nil
		}
		if j.Program != "" && playable(j.Program) {
			return nil, errors.New("Already installed")
		}
		// Only remove a partial file we own. Keep completed game files.
		if j.Ready == "" {
			if e := os.Remove(filepath.Join(j.Folder, "download.part")); e != nil && !os.IsNotExist(e) {
				return nil, e
			}
			os.Remove(j.Folder)
		}
		return true, os.Remove(jobFile(id))
	case "download":
	default:
		return nil, errors.New("Unknown action")
	}
	if j.Program != "" && !playable(j.Program) {
		j = job{}
	}
	if j.Ready != "" {
		return j.Ready, nil
	}
	if j.ID != "" && j.Key != q.Key {
		return nil, errors.New("Cancel the previous download before changing sources.")
	}
	if !j.Complete {
		choices, e := sourceOptions(id, q)
		if e != nil {
			return nil, e
		}
		link, digest := "", ""
		for _, o := range choices.Options {
			if o.Key == q.Key && o.Reason == "" {
				link, digest = o.uri, o.digest
				break
			}
		}
		if link == "" {
			return nil, errors.New("Source unavailable. Refresh the launcher or cancel and choose another source.")
		}
		if j.ID == "" {
			if !local(q.Location) {
				return nil, errors.New("Select a local destination")
			}
			folder, e := os.MkdirTemp(q.Location, "Aster-"+id[9:19]+"-")
			if e != nil {
				return nil, e
			}
			j = job{ID: id, Key: q.Key, Folder: folder, Provider: q.Provider, GameKey: q.GameKey, Title: q.Title}
			if e = j.save(); e != nil {
				os.Remove(folder)
				return nil, e
			}
		}
		if e = transfer(ctx, client, &j, link, report); e != nil {
			return nil, e
		}
		if digest != "" {
			f, err := os.Open(filepath.Join(j.Folder, "download.part"))
			if err != nil {
				return nil, err
			}
			hash := sha256.New()
			_, err = io.Copy(hash, cancelReader{ctx, f})
			f.Close()
			if err != nil {
				return nil, err
			}
			if !strings.EqualFold(fmt.Sprintf("%x", hash.Sum(nil)), digest) {
				return nil, errors.New("Kryoto checksum mismatch. Cancel and choose another source.")
			}
		}
		j.Complete = true
		if e = j.save(); e != nil {
			return nil, e
		}
	}
	if e := j.finish(ctx, report); e != nil {
		return nil, e
	}
	return j.Ready, nil
}
func installer() {
	in := bufio.NewReader(io.LimitReader(os.Stdin, 1<<20))
	msg, e := in.ReadBytes('\n')
	var q request
	if e != nil || json.Unmarshal(msg, &q) != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { in.ReadByte(); cancel() }()
	enc := json.NewEncoder(os.Stdout)
	v, e := handle(ctx, q, func(p progress) { enc.Encode(p) })
	if e != nil {
		enc.Encode(map[string]string{"Error": e.Error()})
		return
	}
	enc.Encode(map[string]any{"Result": v})
}
