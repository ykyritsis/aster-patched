package main

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Match by the launcher's own key. Never search the user's other files or
// use cookies, authorization headers, or command lines from a download.
func cachedOptions(id string, q request) (catalog, error) {
	out := catalog{Options: []option{}}
	seen := map[string]bool{}
	add := func(source, title, size, link, digest string) {
		if link == "" || seen[link] || len(out.Options) >= 128 {
			return
		}
		seen[link] = true
		out.Sources++
		o := option{Title: title, Source: source, Size: size, digest: digest}
		o.Key = fmt.Sprintf("%x", sha256.Sum256(raw([]string{id, source, link, digest})))
		u, e := url.Parse(link)
		if e != nil || !allowedURL(u) {
			o.Reason = "Direct HTTPS required"
		} else {
			o.Host = u.Hostname()
			o.uri, o.Reason = resolveLink(u)
		}
		out.Options = append(out.Options, o)
	}
	if q.Direct != "" {
		add("Direct link", "Personal download", "", q.Direct, "")
		return out, nil
	}
	data := os.Getenv("APPDATA")
	if !local(data) {
		return out, nil
	}
	switch q.Provider {
	case "kryoto":
		dir := filepath.Join(data, "to.kryo.desktop")
		var library []struct {
			ID, Slug, Launcher string
			Hidden             bool
		}
		if err := readJSON(filepath.Join(dir, "library.json"), &library); err != nil && !os.IsNotExist(err) {
			return out, nil
		}
		slug := ""
		for _, g := range library {
			if g.ID == q.GameKey && !g.Hidden && g.Launcher == "" {
				slug = g.Slug
				break
			}
		}
		var downloads []struct {
			URL, GameID, Slug, FileName, Status, SHA256, Addon string
			Repair, FromFile, HashMismatch                     bool
			Meta                                               struct{ Title, Version string }
		}
		if readJSON(filepath.Join(dir, "downloads.json"), &downloads) != nil {
			return out, nil
		}
		for _, d := range downloads {
			if d.GameID != q.GameKey && !(d.GameID == "" && slug != "" && d.Slug == slug) {
				continue
			}
			if d.Addon != "" || d.Repair || d.FromFile || d.HashMismatch {
				continue
			}
			switch strings.ToLower(d.Status) {
			case "queued", "downloading", "resolving", "verifying", "extracting":
				continue
			}
			name := strings.TrimSpace(d.Meta.Title + " " + d.Meta.Version)
			if name == "" {
				name = d.FileName
			}
			add("Kryoto", name, "", d.URL, d.SHA256)
		}
	case "ascendara":
		dir := filepath.Join(data, "ascendara", "downloadCache")
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if !f.Type().IsRegular() || !strings.HasSuffix(f.Name(), ".json") {
				continue
			}
			stem := strings.TrimSuffix(f.Name(), ".json")
			if ascendaraID(stem) != q.GameKey {
				continue
			}
			var d struct {
				Game, Link    string
				Version, Size any
				FileList      bool
			}
			if readJSON(filepath.Join(dir, f.Name()), &d) != nil || d.FileList {
				continue
			}
			add("Ascendara", strings.TrimSpace(d.Game+" "+cacheLabel(d.Version)), cacheLabel(d.Size), d.Link, "")
		}
	}
	return out, nil
}

// Same FNV-1a over the lowercase game folder as Aster 1.4.
func ascendaraID(stem string) string {
	h := uint64(0xcbf29ce484222325)
	for _, b := range []byte(strings.ToLower(stem)) {
		h = (h ^ uint64(b)) * 0x100000001b3
	}
	return fmt.Sprintf("%016x", h)
}

func cacheLabel(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
