package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the actual HTTP client against a TLS fixture, without loosening the
// production transport's public address and redirect checks.
type testHost struct {
	endpoint  *url.URL
	transport http.RoundTripper
}

func (h testHost) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "downloads.example.org" {
		return nil, fmt.Errorf("unexpected host")
	}
	req := r.Clone(r.Context())
	req.URL.Host = h.endpoint.Host
	return h.transport.RoundTrip(req)
}
func TestLauncherTransfers(t *testing.T) {
	data := portable(t, "game/game.exe")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sample.zip" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Write(data)
	}))
	defer server.Close()
	endpoint, _ := url.Parse(server.URL)
	old := client
	defer func() { client = old }()
	client = &http.Client{Transport: testHost{endpoint, server.Client().Transport}}
	const link = "https://downloads.example.org/sample.zip?ticket=secret"
	for _, source := range []string{"hydra", "ascendara", "kryoto"} {
		t.Run(source, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("APPDATA", root)
			t.Setenv("LOCALAPPDATA", root)
			write := func(path string, b []byte) {
				path = filepath.Join(root, path)
				if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(path, b, 0600); e != nil {
					t.Fatal(e)
				}
			}
			id := fmt.Sprintf("hydraneo-%x", sha256.Sum256([]byte(source)))
			q := request{ID: id, Provider: source, Action: "options", Location: root, Title: "Example"}
			switch source {
			case "hydra":
				q.Root = root
				q.GameKey = "steam:42"
				q.Sources = []string{"demo"}
				rows := raw([]release{{Title: "Example", URIs: []string{link}}})
				footer := raw(map[string]any{"name": "Example", "games": map[string]any{"steam:42": []int{0, len(rows)}}})
				write("download-sources/demo.index", binary.LittleEndian.AppendUint64(append(rows, footer...), uint64(len(rows))))
			case "kryoto":
				q.GameKey = "game-1"
				write("to.kryo.desktop/library.json", []byte(`[{"id":"game-1","slug":"example"}]`))
				write("to.kryo.desktop/downloads.json", []byte(fmt.Sprintf(`[{"slug":"other","url":"https://other.invalid/a"},{"slug":"example","meta":{"title":"Example"},"url":"%s","sha256":"%x"}]`, link, sha256.Sum256(data))))
			case "ascendara":
				q.GameKey = ascendaraID("Example")
				write("ascendara/downloadCache/Example.json", raw(map[string]any{"link": link, "game": "Example", "fileList": false}))
			}
			run := func() any {
				result, e := handle(context.Background(), q, func(progress) {})
				if e != nil {
					t.Fatal(e)
				}
				return result
			}
			c := run().(catalog)
			if len(c.Options) != 1 || c.Options[0].Reason != "" || strings.Contains(string(raw(c)), "secret") {
				t.Fatal(c)
			}
			q.Action = "download"
			q.Key = c.Options[0].Key
			folder := run().(string)
			q.Program = filepath.Join(folder, "game", "game.exe")
			if !playable(q.Program) || loadJob(id).Program != "" {
				t.Fatal("invalid extraction or premature registration")
			}
			q.Action = "register"
			run()
			if j := loadJob(id); j.Program != q.Program || j.Provider != source || strings.Contains(string(raw(j)), "secret") {
				t.Fatal(j)
			}
		})
	}
}
func TestManualSource(t *testing.T) {
	for _, provider := range []string{"hydra", "kryoto", "ascendara"} {
		c, err := sourceOptions("fixture", request{Provider: provider, Direct: "https://example.org/test.zip"})
		if err != nil || len(c.Options) != 1 || c.Options[0].Host != "example.org" {
			t.Fatal(c, err)
		}
	}
}
