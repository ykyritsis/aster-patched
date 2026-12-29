package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, path string, v any) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, raw(v), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestKryoto(t *testing.T) {
	if kryotoApp("620x") != 620 || kryotoApp("", "https://example.org/apps/42/pic.jpg") != 42 || kryotoApp("480") != 0 {
		t.Fatal("Steam IDs")
	}
	root := t.TempDir()
	fixture(t, filepath.Join(root, "Game.exe"), nil)
	fixture(t, filepath.Join(root, "library.json"), []any{
		map[string]any{"id": "game-1", "title": "Game", "installDir": root, "executable": "Game.exe", "steamAppid": "620", "playtimeSeconds": 7201, "lastPlayed": 1700000000},
		map[string]any{"id": "gone", "title": "Missing", "installDir": root, "executable": "no.exe"},
		map[string]any{"id": "private", "title": "Hidden", "hidden": true},
		map[string]any{"id": "bad?arg", "title": "Invalid"},
	})
	fixture(t, filepath.Join(root, "settings.json"), map[string]string{"achievementsMode": "local", "savesLocalDir": root})
	fixture(t, filepath.Join(root, "achievements", "620.json"), []any{map[string]any{"name": "A", "displayName": "First"}, map[string]any{"name": "B", "displayName": "Secret", "hidden": true}})
	fixture(t, filepath.Join(root, "achievements.json"), map[string]any{"620": map[string]any{"unlocks": []any{map[string]any{"name": "A", "unlockedAt": 1700000000}}}})
	got, e := kryoto(root)
	if e != nil || len(got) != 2 || got[0].Minutes != 120 || got[0].URL != "kryoto://library/game-1" || !got[0].Installed || got[1].Installed || len(got[0].List) != 2 || !got[0].List[0].Unlocked || got[0].List[0].UnlockedAt == nil || *got[0].List[0].UnlockedAt != 1700000000 || got[0].List[1].Name == "Secret" {
		t.Fatal(got, e)
	}
	var fields object
	if json.Unmarshal(raw(got[0]), &fields) != nil {
		t.Fatal("snapshot JSON")
	}
	for _, key := range []string{"ID", "Name", "URL", "Exe", "App", "Last", "Custom", "Cover", "Icon", "Hero", "Logo", "installed", "minutes", "total", "unlocked", "list"} {
		if fields[key] == nil {
			t.Fatal("missing", key)
		}
	}
}
func TestAscendara(t *testing.T) {
	root := t.TempDir()
	main := filepath.Join(root, "one")
	extra := filepath.Join(root, "two")
	fixture(t, filepath.Join(root, "ascendarasettings.json"), map[string]any{"downloadDirectory": main, "additionalDirectories": []string{extra, extra}})
	game := filepath.Join(extra, "Title")
	fixture(t, filepath.Join(game, "Title.ascendara.json"), map[string]any{"executable": "start.exe", "playTime": 7200, "playTimeAdjustment": -60, "lastPlayed": "2024-01-01T00:00:00Z"})
	fixture(t, filepath.Join(game, "start.exe"), nil)
	fixture(t, filepath.Join(game, "grid.ascendara.jpg"), nil)
	fixture(t, filepath.Join(game, "achievements.ascendara.json"), map[string]any{"appid": "620", "achievements": []any{map[string]any{"message": "First", "achieved": true, "unlockTime": "1700000000"}}})
	fixture(t, filepath.Join(main, "games.json"), map[string]any{"games": []any{map[string]any{"game": "Custom", "executable": filepath.Join(main, "custom.exe")}, map[string]any{"game": "Deleted", "_isDeleted": true, "executable": filepath.Join(main, "old.exe")}}})
	rows, e := ascendara(root)
	if e != nil || len(rows) != 2 || !rows[0].Installed || rows[0].Minutes != 119 || rows[0].App != 620 || rows[0].Cover == "" || rows[0].Last != 1704067200 || len(rows[0].List) != 1 || !rows[0].List[0].Unlocked || *rows[0].List[0].UnlockedAt != 1700000000 || !rows[1].Custom || rows[1].Installed {
		t.Fatal(rows, e)
	}
}

func TestAchievementSources(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	t.Setenv("APPDATA", root)
	fixture(t, filepath.Join(root, "steam_settings", "achievements.json"), []any{
		map[string]any{"name": "WIN", "displayName": "Won"},
		map[string]any{"name": "SECRET", "displayName": "Spoiler", "hidden": 1}})
	fixture(t, filepath.Join(root, "hydra-neo", "achievement-hook", "620", "achievements.json"), map[string]any{"win": map[string]any{"earned": true, "earned_time": 1700000000}})
	exe := filepath.Join(root, "Game.exe")
	list := localAchievements("620", exe, nil, nil, true)
	if len(list) != 2 || !list[0].Unlocked || *list[0].UnlockedAt != 1700000000 || !list[1].Secret || list[1].Name == "Spoiler" {
		t.Fatal(list)
	}
	if localAchievements("620", exe, nil, nil, false) != nil {
		t.Fatal("Hydra data leaked into Kryoto")
	}
	fixture(t, filepath.Join(root, "GSE Saves", "620", "achievements.json"), map[string]any{"Win": map[string]any{"earned": true}})
	list = localAchievements("620", exe, nil, nil, false)
	if len(list) != 2 || !list[0].Unlocked {
		t.Fatal(list)
	}
	var g ascGame
	if json.Unmarshal([]byte(`{"game":"Title","achievementWatcher":{"appid":620,"achievements":[{"message":"A","achID":"id","achieved":false,"hidden":1,"unlockTime":"100"},{"achID":"id"}]}}`), &g) != nil {
		t.Fatal("fixture")
	}
	row := ascRow(g, root, true)
	if row.App != 620 || len(row.List) != 1 || !row.List[0].Secret || row.List[0].UnlockedAt != nil {
		t.Fatal(row)
	}
}

func TestUnfinishedLibraryWrites(t *testing.T) {
	root := t.TempDir()
	fixture(t, filepath.Join(root, "library.json"), nil)
	if _, err := kryoto(root); err == nil {
		t.Fatal("null library must not clear the cache")
	}
	fixture(t, filepath.Join(root, "ascendarasettings.json"), map[string]string{"downloadDirectory": root})
	if err := os.WriteFile(filepath.Join(root, "games.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ascendara(root); err == nil {
		t.Fatal("truncated library must not clear the cache")
	}
}
