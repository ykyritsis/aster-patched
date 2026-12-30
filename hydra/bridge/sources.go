package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/syndtr/goleveldb/leveldb/util"
)

// Read the per-game slices of Hydra's local .index files. Do not download
// feeds, inspect account credentials, or send signed URLs to the webview.
type release struct {
	Title, FileSize, UploadDate, FilePassword string
	URIs                                      []string
	URIGroups                                 [][]string
}
type option struct {
	Key, Title, Source, Size, Date, Host, Reason string
	uri                                          string
}
type catalog struct {
	Options         []option
	Sources, Failed int
}

func profileRoot() string {
	if p := os.Getenv("HYDRA_USER_DATA"); p != "" {
		return p
	}
	return filepath.Join(os.Getenv("APPDATA"), "hydralauncher-native")
}

var pixelFile = regexp.MustCompile("^/u/([a-zA-Z0-9_-]+)$")

// Public, single-file API only. Never attempt interactive sign-ins or
// alternate routes when a provider refuses a download.
func resolveLink(u *url.URL) (string, string) {
	host := strings.ToLower(u.Hostname())
	if host == "pixeldrain.com" {
		if m := pixelFile.FindStringSubmatch(u.Path); m != nil {
			return "https://pixeldrain.com/api/file/" + m[1] + "?download", ""
		}
		if !strings.HasPrefix(u.Path, "/api/file/") {
			return "", "Requires Hydra"
		}
	}
	switch strings.ToLower(strings.TrimPrefix(host, "www.")) {
	case "gofile.io", "datanodes.to", "mediafire.com", "fuckingfast.co", "fuckingfast.net", "vikingfile.com", "vik1ngfile.site", "rootz.so", "filekeeper.net", "1fichier.com":
		return "", "Host requires Hydra"
	}
	switch strings.ToLower(filepath.Ext(u.Path)) {
	case ".rar", ".7z", ".torrent", ".iso", ".001", ".tar", ".gz":
		return "", "Unsupported file type"
	}
	return u.String(), ""
}

var indexName = regexp.MustCompile("[^A-Za-z0-9]")

func sourceOptions(id string) (catalog, error) {
	result := catalog{Options: []option{}}
	root := profileRoot()
	if !local(root) {
		return result, errors.New("Hydra profile unavailable")
	}
	db, e := openLibrary(filepath.Join(root, "hydra-db"))
	if e != nil {
		return result, errors.New("Cannot read Hydra. Close it and retry.")
	}
	defer db.Close()
	games := db.NewIterator(util.BytesPrefix([]byte("!games!")), nil)
	key := ""
	for games.Next() {
		var g game
		if json.Unmarshal(games.Value(), &g) == nil && !g.IsDeleted && !g.IsConcealed && identity(linkFor(g)) == id && string(games.Key()) == "!games!"+g.Shop+":"+g.ObjectID {
			key = g.Shop + ":" + g.ObjectID
			break
		}
	}
	games.Release()
	if key == "" {
		return result, errors.New("Game is no longer in the Hydra library")
	}
	it := db.NewIterator(util.BytesPrefix([]byte("!downloadSources!")), nil)
	defer it.Release()
	for it.Next() {
		sid := strings.TrimPrefix(string(it.Key()), "!downloadSources!")
		if sid == "" || len(sid) > 240 {
			continue
		}
		result.Sources++
		name, rows, e := readIndex(filepath.Join(root, "download-sources", indexName.ReplaceAllString(sid, "_")+".index"), key)
		if e != nil {
			result.Failed++
			continue
		}
		for _, r := range rows {
			links := r.URIs
			if len(links) == 0 {
				links = []string{""}
			}
			for _, link := range links {
				o := option{Key: fmt.Sprintf("%x", sha256.Sum256(raw([]string{id, sid, r.Title, link}))), Title: r.Title, Source: name, Size: r.FileSize, Date: r.UploadDate, uri: link}
				u, err := url.Parse(link)
				switch {
				case r.FilePassword != "":
					o.Reason = "Password required"
				case strings.HasPrefix(link, "magnet:"):
					o.Reason = "Torrent · use Hydra"
				case err != nil || !allowedURL(u):
					o.Reason = "Requires Hydra"
				case len(r.URIGroups) > 0:
					o.Reason = "Grouped download · use Hydra"
				default:
					o.Host = u.Hostname()
					o.uri, o.Reason = resolveLink(u)
				}
				result.Options = append(result.Options, o)
				if len(result.Options) >= 1000 {
					break
				}
			}
			if len(result.Options) >= 1000 {
				break
			}
		}
		if len(result.Options) >= 1000 {
			break
		}
	}
	sort.SliceStable(result.Options, func(i, j int) bool {
		a, b := result.Options[i], result.Options[j]
		if (a.Reason == "") != (b.Reason == "") {
			return a.Reason == ""
		}
		return a.Date > b.Date
	})
	return result, it.Error()
}
func readIndex(path, key string) (string, []release, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", nil, e
	}
	defer f.Close()
	bad := errors.New("Invalid Hydra source index")
	end, e := f.Seek(-8, io.SeekEnd)
	if e != nil {
		return "", nil, bad
	}
	var off int64
	if binary.Read(f, binary.LittleEndian, &off) != nil || off < 0 || off > end || end-off > 32<<20 {
		return "", nil, bad
	}
	var footer struct {
		Name  string
		Games map[string][2]int64
	}
	if json.NewDecoder(io.NewSectionReader(f, off, end-off)).Decode(&footer) != nil {
		return "", nil, bad
	}
	pos, ok := footer.Games[key]
	if !ok {
		return footer.Name, nil, nil
	}
	if pos[0] < 0 || pos[1] <= 0 || pos[1] > 8<<20 || pos[0] > off-pos[1] {
		return "", nil, bad
	}
	var rows []release
	e = json.NewDecoder(io.NewSectionReader(f, pos[0], pos[1])).Decode(&rows)
	return footer.Name, rows, e
}
