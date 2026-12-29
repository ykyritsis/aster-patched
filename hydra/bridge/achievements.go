package main

import (
	"os"
	"path/filepath"
	"strings"
)

type definition struct {
	Name, DisplayName, Description, Icon, IconGray string
	Hidden                                         any
	Percent                                        *float64
}

func webIcon(icon string) string {
	if strings.HasPrefix(icon, "https://") {
		return icon
	}
	return ""
}

// Match API names, never titles. Prefer launcher-specific data over shared saves.
func localAchievements(id, exe string, defs []definition, hits map[string]any, hydra bool) []achievement {
	if appID(id) == 0 {
		return nil
	}
	if len(defs) == 0 && local(exe) {
		dir := filepath.Dir(exe)
		for _, base := range []string{dir, filepath.Join(dir, "steam_api64"), filepath.Join(dir, "steam_api")} {
			var meta []definition
			if readJSON(filepath.Join(base, "steam_settings", "achievements.json"), &meta) == nil && len(meta) > 0 {
				defs = meta
				break
			}
		}
	}
	if len(defs) == 0 {
		return nil
	}
	var paths []string
	if dir := os.Getenv("LOCALAPPDATA"); hydra && local(dir) {
		paths = append(paths, filepath.Join(dir, "hydra-neo", "achievement-hook", id))
	}
	if dir := os.Getenv("APPDATA"); local(dir) {
		for _, name := range []string{"GSE Saves", "Goldberg SteamEmu Saves"} {
			paths = append(paths, filepath.Join(dir, name, id))
		}
	}
	for _, dir := range paths {
		var save map[string]struct {
			Earned bool
			Time   any `json:"earned_time"`
		}
		if readJSON(filepath.Join(dir, "achievements.json"), &save) != nil || save == nil {
			continue
		}
		if hits == nil {
			hits = map[string]any{}
		}
		for name, record := range save {
			if record.Earned {
				k := strings.ToLower(name)
				if hits[k] == nil {
					hits[k] = record.Time
				}
			}
		}
		break
	}
	if hits == nil {
		return nil
	}
	var list []achievement
	seen := map[string]bool{}
	for _, d := range defs {
		k := strings.ToLower(d.Name)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		at, ok := hits[k]
		title, desc, icon := d.DisplayName, d.Description, d.Icon
		if title == "" {
			title = d.Name
		}
		secret := !ok && (d.Hidden == true || d.Hidden == float64(1) || d.Hidden == "1")
		if !ok {
			icon = d.IconGray
		}
		if secret {
			title = "Hidden achievement"
			desc = ""
			icon = ""
		}
		if d.Percent != nil && (*d.Percent < 0 || *d.Percent > 100) {
			d.Percent = nil
		}
		list = append(list, achievement{Name: title, Description: desc, Icon: webIcon(icon), Rarity: d.Percent, Secret: secret, Unlocked: ok, UnlockedAt: when(at)})
	}
	return list
}
