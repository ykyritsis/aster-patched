package main

import (
	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/util"
	"os"
	"path/filepath"
	"testing"
)

func TestHydraRunning(t *testing.T) {
	dir := t.TempDir()
	db, err := leveldb.OpenFile(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	put := func(id string, n int) {
		t.Helper()
		if err := db.Put([]byte("!games!steam:"+id), raw(map[string]any{"shop": "steam", "objectId": id, "title": "Game " + id, "achievementCount": 2, "unlockedAchievementCount": n}), nil); err != nil {
			t.Fatal(err)
		}
	}
	check := func(size int, unlocked uint32) {
		t.Helper()
		games, _, err := readGames(dir)
		if err != nil || len(games) != size || games[0].ExecutablePath != "" || *summarize(games[0]).Unlocked != unlocked {
			t.Fatal(games, err)
		}
	}
	put("1", 0)
	check(1, 0)
	if err := db.CompactRange(util.Range{}); err != nil {
		t.Fatal(err)
	}
	put("1", 1)
	put("2", 0)
	check(2, 1)
	if err := db.Delete([]byte("!games!steam:2"), nil); err != nil {
		t.Fatal(err)
	}
	check(1, 1)
	if other, err := leveldb.OpenFile(dir, nil); err == nil {
		other.Close()
		t.Fatal("lost writer lock")
	}
}
func TestInvalidSnapshot(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "CURRENT"), []byte("../MANIFEST-000001\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := inventory(dir); err == nil {
		t.Fatal("invalid manifest accepted")
	}
}
