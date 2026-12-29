package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/util"
	"os"
	"path/filepath"
	"testing"
)

func TestLibrary(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "My Game.exe")
	if e := os.WriteFile(exe, nil, 0600); e != nil {
		t.Fatal(e)
	}
	db, e := leveldb.OpenFile(dir, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{"42", "hidden", "deleted", "missing", "duplicate"} {
		p := exe
		if id == "missing" {
			p += ".exe"
		}
		row := map[string]any{"shop": "steam", "objectId": id, "title": "Άλφα", "executablePath": p, "isConcealed": id == "hidden", "isDeleted": id == "deleted"}
		if e = db.Put([]byte("!games!steam:"+id), raw(row), nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = db.CompactRange(util.Range{}); e != nil {
		t.Fatal(e)
	}
	if e = db.Put([]byte("!games!bad"), []byte("{"), nil); e != nil {
		t.Fatal(e)
	}
	if e = db.Close(); e != nil {
		t.Fatal(e)
	}
	games, n, e := readGames(dir)
	if e != nil || n != 3 || len(games) != 3 {
		t.Fatal(n, games, e)
	}
	if games[2].ExecutablePath != "" {
		t.Fatal("missing executable")
	}
	games = games[:2]
	original := []byte(`{"custom":[{"name":"Original","path":"untouched.exe","id":"123","extra":true}],"settings":{"large":9999999999999999999},"meta":{}}`)
	out, c, e := plan(original, games, false)
	if e != nil || len(c) != 1 || !bytes.Contains(out, []byte("9999999999999999999")) {
		t.Fatal(c, e)
	}
	var parsed struct{ Custom []object }
	if json.Unmarshal(out, &parsed) != nil || len(parsed.Custom) != 2 || field(parsed.Custom[1], "path") != "hydralauncher://run?shop=steam&objectId=42" || field(parsed.Custom[1], "name") != "Άλφα" {
		t.Fatal(string(out))
	}
	if b, c, e := plan(out, games, false); e != nil || len(c) != 0 || !bytes.Equal(out, b) {
		t.Fatal("repeat", c, e)
	}
	games[0].ExecutablePath = "moved.exe"
	moved, c, e := plan(out, games[:1], false)
	if e != nil || len(c) != 1 || !bytes.Contains(moved, []byte("moved.exe")) {
		t.Fatal(c, e)
	}
	removed, c, e := plan(moved, nil, true)
	if e != nil || len(c) != 1 || !bytes.Contains(removed, []byte("untouched.exe")) || !bytes.Contains(removed, []byte("extra")) || bytes.Contains(removed, []byte("hydraneo-")) {
		t.Fatal(c, e)
	}
}
func TestCommit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "user.json")
	a, b := []byte("original"), []byte("next")
	if e := os.WriteFile(p, a, 0600); e != nil {
		t.Fatal(e)
	}
	ok := func() error { return nil }
	if commit(p, b, b, ok) == nil {
		t.Fatal("changed file accepted")
	}
	if e := commit(p, a, b, ok); e != nil {
		t.Fatal(e)
	}
	data, _ := os.ReadFile(p)
	if !bytes.Equal(data, b) {
		t.Fatal("write")
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "*.bak"))
	for _, m := range matches {
		d, _ := os.ReadFile(m)
		if bytes.Equal(a, d) {
			return
		}
	}
	t.Fatal("backup")
}
func TestBadInput(t *testing.T) {
	for _, s := range []string{"{}", "{", `{"custom":null}`, `{"custom":[{}]}`} {
		if _, _, e := plan([]byte(s), nil, false); e == nil {
			t.Fatal(s)
		}
	}
	if linkFor(game{Shop: "custom", ObjectID: "a&b.exe"}) != "hydralauncher://run?shop=custom&objectId=a%26b%2Eexe" {
		t.Fatal("escaping")
	}
}

func TestFullImport(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "hydra-db")
	db, err := leveldb.OpenFile(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	put := func(k, v string) {
		if err := db.Put([]byte(k), []byte(v), nil); err != nil {
			t.Fatal(err)
		}
	}
	put("user", `{"id":"42"}`)
	put("!games!steam:1", `{"shop":"steam","objectId":"1","executablePath":null,"playTimeInMilliseconds":3600000,"steamPlayTimeInMilliseconds":120000,"epicPlayTimeInMilliseconds":60000,"achievementCount":2,"unlockedAchievementCount":1}`)
	put("!gameShopAssets!steam:1", `{"title":"First Game"}`)
	put("!games!steam:2", `{"shop":"steam","objectId":"2","title":"Second","achievementCount":23,"unlockedAchievementCount":0}`)
	put("!games!steam:3", `{"shop":"steam","objectId":"3","title":"Third"}`)
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	x := filepath.Join(root, "AsterAchievements")
	if err = os.Mkdir(x, 0700); err != nil {
		t.Fatal(err)
	}
	for i, user := range []string{"42", "other"} {
		file := filepath.Join(x, fmt.Sprintf("%x.json", fmt.Sprintf("steam:%d", i+1)))
		if err = os.WriteFile(file, []byte(`{"user":"`+user+`","list":[{"name":"First","unlocked":true,"unlockedAt":1700000000},{"name":"Hidden achievement","secret":true}]}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	games, n, err := readGames(dir)
	if err != nil || n != 0 || len(games) != 3 || len(games[1].List) != 0 {
		t.Fatal(games, n, err)
	}
	a, c, e := plan([]byte(`{"custom":[]}`), games, false)
	if e != nil || len(c) != 3 || !bytes.Contains(a, []byte("Not installed · 1h 03m · 1/2 achievements")) || !bytes.Contains(a, []byte("0/23 achievements")) {
		t.Fatal(string(a), c, e)
	}
	var u struct {
		Custom   []object
		Meta     map[string]object
		HydraNeo map[string]stats
	}
	if json.Unmarshal(a, &u) != nil || len(u.Custom) != 3 || field(u.Custom[0], "name") != "First Game" {
		t.Fatal(string(a))
	}
	key := "custom:" + field(u.Custom[0], "id")
	s := u.HydraNeo[key]
	if s.Installed || len(s.List) != 2 || *s.List[0].UnlockedAt != 1700000000 || s.Minutes != 63 || string(u.Meta[key]["trackedMinutes"]) != "63" {
		t.Fatal(s)
	}
	if _, c, e = plan(a, games, false); e != nil || len(c) != 0 {
		t.Fatal(c, e)
	}
	u.Meta[key]["userTag"] = raw("My note")
	u.Meta[key]["trackedMinutes"] = raw(100)
	var base object
	json.Unmarshal(a, &base)
	base["meta"] = raw(u.Meta)
	games[0].ExecutablePath = "installed.exe"
	b, c, e := plan(raw(base), games, false)
	if e != nil || len(c) != 1 || !bytes.Contains(b, []byte("My note")) || !bytes.Contains(b, []byte(`"trackedMinutes":100`)) || !bytes.Contains(b, []byte(`"installed":true`)) {
		t.Fatal(string(b), e)
	}
	games[0].ExecutablePath = ""
	d, c, e := plan(b, games, false)
	if e != nil || len(c) != 1 || bytes.Contains(d, []byte("installed.exe")) {
		t.Fatal(string(d), e)
	}
}
