package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"github.com/syndtr/goleveldb/leveldb"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func portable(t *testing.T, name string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, e := z.Create(name)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write([]byte("fixture only")); e != nil {
		t.Fatal(e)
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(code int, data []byte) *http.Response {
	r := &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(data)), ContentLength: int64(len(data))}
	r.Header.Set("ETag", `"file"`)
	return r
}
func TestFullHydraInstall(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HYDRA_USER_DATA", root)
	t.Setenv("LOCALAPPDATA", root)
	db, e := leveldb.OpenFile(filepath.Join(root, "hydra-db"), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	g := game{Title: "Test", Shop: "steam", ObjectID: "42"}
	if e = db.Put([]byte("!games!steam:42"), raw(g), nil); e != nil {
		t.Fatal(e)
	}
	if e = db.Put([]byte("!downloadSources!a-b"), raw(map[string]string{"id": "a-b"}), nil); e != nil {
		t.Fatal(e)
	}
	folder := filepath.Join(root, "download-sources")
	if e = os.Mkdir(folder, 0700); e != nil {
		t.Fatal(e)
	}
	rows := []byte(`[{"title":"Game 1.0","uris":["https://example.com/game.zip?signature=secret","magnet:?test"],"uriGroups":[],"fileSize":"1 GB"}]`)
	footer := raw(map[string]any{"name": "My library", "games": map[string]any{"steam:42": []int{0, len(rows)}}})
	index := binary.LittleEndian.AppendUint64(append(rows, footer...), uint64(len(rows)))
	if e = os.WriteFile(filepath.Join(folder, "a_b.index"), index, 0600); e != nil {
		t.Fatal(e)
	}
	id := identity(linkFor(g))
	c, e := sourceOptions(id)
	if e != nil || len(c.Options) != 2 || c.Options[0].Host != "example.com" || c.Options[1].Reason == "" || bytes.Contains(raw(c), []byte("secret")) {
		t.Fatal(c, e)
	}
	old := client
	defer func() { client = old }()
	client = &http.Client{Transport: fixtureTransport(func(r *http.Request) (*http.Response, error) { return reply(200, portable(t, "bin/test.exe")), nil })}
	q := request{ID: "hydra:" + id, Action: "download", Key: c.Options[0].Key, Location: root}
	run := func() (any, error) { return handle(context.Background(), q, func(progress) {}) }
	dest, e := run()
	if e != nil {
		t.Fatal(e)
	}
	if loadJob(id).Program != "" {
		t.Fatal("Never auto-select executables")
	}
	q.Action = "register"
	q.Program = filepath.Join(dest.(string), "bin", "test.exe")
	if _, e = run(); e != nil || loadJob(id).Program != q.Program {
		t.Fatal(e)
	}
	if data, e := db.Get([]byte("!games!steam:42"), nil); e != nil || !bytes.Equal(data, raw(g)) {
		t.Fatal("Hydra data changed")
	}
	q.Action = "cancel"
	if _, e = run(); e == nil || !regular(q.Program) {
		t.Fatal("Cancel touched an installation")
	}
}
func TestResumeAndCancel(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	id := identity("game")
	folder, e := os.MkdirTemp(root, "Aster-"+id[9:19]+"-")
	if e != nil {
		t.Fatal(e)
	}
	j := job{ID: id, Folder: folder, Tag: `"file"`, Total: 6}
	if e = j.save(); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(folder, "download.part")
	if e = os.WriteFile(path, []byte("abc"), 0600); e != nil {
		t.Fatal(e)
	}
	c := &http.Client{Transport: fixtureTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Range") != "bytes=3-" || r.Header.Get("If-Range") != j.Tag {
			t.Fatal(r.Header)
		}
		res := reply(206, []byte("def"))
		res.Header.Set("Content-Range", "bytes 3-5/6")
		return res, nil
	})}
	if e = transfer(context.Background(), c, &j, "https://example.com/game", func(progress) {}); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(path); string(b) != "abcdef" {
		t.Fatal(string(b))
	}
	if _, e = handle(context.Background(), request{ID: id, Action: "cancel"}, func(progress) {}); e != nil || regular(path) {
		t.Fatal("cancel", e)
	}
}
func TestUnsafeSource(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "192.168.0.1", "::1", "169.254.169.254", "::ffff:10.0.0.1"} {
		if public(netip.MustParseAddr(ip)) {
			t.Fatal(ip)
		}
	}
	for _, name := range []string{"../escape", "/etc/file", "game.exe:stream", `foo\bar`, "a/../b"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "x.zip")
		if e := os.WriteFile(path, portable(t, name), 0600); e != nil {
			t.Fatal(e)
		}
		if e := unpack(context.Background(), path, dir, func(progress) {}); e == nil {
			t.Fatal(name)
		}
	}
	if _, _, e := readIndex(filepath.Join(t.TempDir(), strings.Repeat("x", 6)), "test"); e == nil {
		t.Fatal("missing index")
	}
}

func TestSourceRoutes(t *testing.T) {
	for _, tc := range []struct{ link, want string }{
		{"https://pixeldrain.com/u/abc123", "https://pixeldrain.com/api/file/abc123?download"},
		{"https://archive.org/download/example/test.zip", "https://archive.org/download/example/test.zip"},
		{"https://gofile.io/d/example", ""},
		{"https://example.com/game.rar", ""},
	} {
		u, err := url.Parse(tc.link)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := resolveLink(u); got != tc.want {
			t.Error(got, tc.want)
		}
	}
}
