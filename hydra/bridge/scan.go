package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type entry struct {
	ID, Name, URL, Exe, Cover, Hero, Logo, Icon string
	App                                         uint32
	Last                                        int64
	Custom                                      bool
	stats
}

func scan(provider string) error {
	base := os.Getenv("APPDATA")
	if !filepath.IsAbs(base) {
		return fmt.Errorf("APPDATA missing")
	}
	rows := []entry{}
	var e error
	switch provider {
	case "hydra":
		root := os.Getenv("HYDRA_USER_DATA")
		if root == "" {
			root = filepath.Join(base, "hydralauncher-native")
		}
		if !filepath.IsAbs(root) {
			return fmt.Errorf("invalid profile")
		}
		gs, _, err := readGames(filepath.Join(root, "hydra-db"))
		if err != nil {
			return err
		}
		for _, g := range gs {
			localGame := false
			if g.ExecutablePath == "" {
				if j := loadJob(identity(linkFor(g))); playable(j.Program) {
					g.ExecutablePath = j.Program
					localGame = true
				}
			}
			if g.Shop == "steam" && len(summarize(g).List) == 0 {
				g.List = localAchievements(g.ObjectID, g.ExecutablePath, nil, nil, true)
			}
			link := linkFor(g)
			row := entry{ID: identity(link), Name: g.Title, URL: link, Exe: g.ExecutablePath, Cover: g.Cover, Hero: g.Hero, Logo: g.Logo, Icon: g.Icon, Last: timestamp(g.LastPlayed), stats: summarize(g)}
			if localGame {
				row.URL = ""
			}
			if g.Shop == "steam" {
				row.App = appID(g.ObjectID)
			}
			rows = append(rows, row)
		}
	case "kryoto":
		rows, e = kryoto(filepath.Join(base, "to.kryo.desktop"))
	case "ascendara":
		rows, e = ascendara(filepath.Join(base, "ascendara"))
	default:
		return fmt.Errorf("unknown source")
	}
	if e != nil {
		return e
	}
	return json.NewEncoder(os.Stdout).Encode(rows)
}
func readJSON(path string, dst any) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 64<<20))
	if e = d.Decode(dst); e != nil {
		return e
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing JSON")
	}
	return nil
}
func local(p string) bool {
	return filepath.IsAbs(p) && !strings.HasPrefix(p, `\\`) && !strings.HasPrefix(p, "//")
}
func playable(p string) bool {
	return local(p) && strings.EqualFold(filepath.Ext(p), ".exe") && regular(p)
}
func appID(id string) uint32 {
	n, e := strconv.ParseUint(id, 10, 32)
	if e != nil || n == 480 {
		return 0
	}
	return uint32(n)
}
func timestamp(v any) int64 {
	s := fmt.Sprint(v)
	if t, e := time.Parse(time.RFC3339, s); e == nil {
		return max(0, t.Unix())
	}
	n, _ := strconv.ParseFloat(s, 64)
	if n > 1e11 {
		n /= 1000
	}
	if n > 0 && n < 1e10 {
		return int64(n)
	}
	return 0
}
func when(v any) *int64 {
	n := timestamp(v)
	if n > 0 {
		return &n
	}
	return nil
}
func (r *entry) setList(a []achievement) {
	if len(a) == 0 {
		return
	}
	r.List = a
	total, got := uint32(len(a)), uint32(0)
	for _, x := range a {
		if x.Unlocked {
			got++
		}
	}
	r.Total = &total
	r.Unlocked = &got
}

type unlock struct {
	Name string
	Time any `json:"unlockedAt"`
}
type savedGame struct{ Unlocks []unlock }

var validKey = regexp.MustCompile("^[a-z0-9-]{1,160}$")

var keptID = regexp.MustCompile("^[0-9]+")
var pictureID = regexp.MustCompile(`/apps/([0-9]+)(/|$)`)

func kryotoApp(id string, pictures ...string) uint32 {
	if n := keptID.FindString(id); n != "" {
		return appID(n)
	}
	for _, p := range pictures {
		if m := pictureID.FindStringSubmatch(p); m != nil {
			return appID(m[1])
		}
	}
	return 0
}
func kryoto(dir string) ([]entry, error) {
	var games []struct {
		ID, Title, InstallDir, Executable, Cover, Hero, Logo, Icon, Header, SteamAppid, LaunchUrl string
		PlaytimeSeconds                                                                           uint64
		LastPlayed                                                                                any
		Hidden                                                                                    bool
	}
	if err := readJSON(filepath.Join(dir, "library.json"), &games); err != nil {
		return nil, err
	}
	if games == nil {
		return nil, fmt.Errorf("Kryoto library is incomplete")
	}
	var cfg struct{ AchievementsMode, SavesLocalDir string }
	_ = readJSON(filepath.Join(dir, "settings.json"), &cfg)
	var saved map[string]savedGame
	if cfg.AchievementsMode == "local" && local(cfg.SavesLocalDir) {
		_ = readJSON(filepath.Join(cfg.SavesLocalDir, "achievements.json"), &saved)
	}
	var ledger struct{ Saved map[string][]string }
	if cfg.AchievementsMode == "account" || cfg.AchievementsMode == "" {
		_ = readJSON(filepath.Join(dir, "achievements-cloud.json"), &ledger)
	}
	out := []entry{}
	for _, g := range games {
		if g.Hidden || !validKey.MatchString(g.ID) || g.Title == "" {
			continue
		}
		exe := g.Executable
		if !filepath.IsAbs(exe) {
			exe = filepath.Join(g.InstallDir, exe)
		}
		r := entry{ID: g.ID, Name: g.Title, Exe: exe, URL: "kryoto://library/" + g.ID, App: kryotoApp(g.SteamAppid, g.Cover, g.Hero, g.Header, g.Logo), Last: timestamp(g.LastPlayed), Cover: g.Cover, Hero: g.Hero, Logo: g.Logo, Icon: g.Icon}
		r.Installed = playable(exe) || g.LaunchUrl != "" || (local(g.InstallDir) && isDir(g.InstallDir) && g.Executable == "")
		r.Minutes = g.PlaytimeSeconds / 60
		if r.App != 0 {
			var defs []definition
			id := strconv.FormatUint(uint64(r.App), 10)
			if readJSON(filepath.Join(dir, "achievements", id+".json"), &defs) != nil {
				defs = nil
			}
			var hits map[string]any
			_, hasLocal := saved[id]
			_, hasCloud := ledger.Saved[id]
			if hasLocal || hasCloud {
				hits = map[string]any{}
			}
			for _, u := range saved[id].Unlocks {
				hits[strings.ToLower(u.Name)] = u.Time
			}
			for _, name := range ledger.Saved[id] {
				hits[strings.ToLower(name)] = nil
			}
			r.setList(localAchievements(id, exe, defs, hits, false))
			if len(r.List) == 0 && len(hits) > 0 {
				n := uint32(len(hits))
				r.Unlocked = &n
			}
		}
		out = append(out, r)
	}
	return out, nil
}
func isDir(p string) bool { f, e := os.Stat(p); return e == nil && f.IsDir() }

type watcher struct {
	Appid        any
	Achievements []struct {
		Message, Description, AchID, Icon string
		Hidden                            any
		Achieved                          bool
		UnlockTime                        any
	}
}
type ascGame struct {
	Game, Name, Executable       string
	Deleted                      bool `json:"_isDeleted"`
	PlayTime, PlayTimeAdjustment float64
	LastPlayed                   any
	AchievementWatcher           watcher
}

func ascRow(g ascGame, folder string, custom bool) entry {
	exe := g.Executable
	if exe != "" && !filepath.IsAbs(exe) {
		exe = filepath.Join(folder, exe)
	}
	if g.Game == "" {
		g.Game = g.Name
	}
	if g.Game == "" {
		g.Game = filepath.Base(folder)
	}
	key := folder
	if custom {
		key = exe
	}
	r := entry{ID: fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ToLower(filepath.Clean(key))))), Name: g.Game, Exe: exe, Custom: custom, Last: timestamp(g.LastPlayed)}
	r.Installed = playable(exe)
	r.Minutes = uint64(min(52596000, max(0, g.PlayTime+math.Round(g.PlayTimeAdjustment))/60))
	w := g.AchievementWatcher
	if !custom {
		_ = readJSON(filepath.Join(folder, "achievements.ascendara.json"), &w)
	}
	r.App = appID(fmt.Sprint(w.Appid))
	var list []achievement
	seen := map[string]bool{}
	for _, a := range w.Achievements {
		name := a.Message
		if name == "" {
			name = a.AchID
		}
		if name == "" {
			continue
		}
		if a.AchID != "" && seen[a.AchID] {
			continue
		}
		seen[a.AchID] = true
		secret := !a.Achieved && (a.Hidden == true || a.Hidden == float64(1) || a.Hidden == "1")
		if secret {
			name = "Hidden achievement"
			a.Description = ""
			a.Icon = ""
		}
		if !a.Achieved {
			a.UnlockTime = nil
		}
		list = append(list, achievement{Name: name, Description: a.Description, Icon: webIcon(a.Icon), Secret: secret, Unlocked: a.Achieved, UnlockedAt: when(a.UnlockTime)})
	}
	r.setList(list)
	art := func(names ...string) string {
		for _, name := range names {
			p := filepath.Join(folder, name)
			if regular(p) {
				return p
			}
		}
		return ""
	}
	r.Cover = art("grid.ascendara.jpg", "grid.ascendara.png", "header.ascendara.jpg", "header.ascendara.png")
	r.Hero = art("hero.ascendara.jpg", "hero.ascendara.png")
	r.Logo = art("logo.ascendara.png", "logo.ascendara.jpg")
	return r
}
func ascendara(dir string) ([]entry, error) {
	var cfg struct {
		DownloadDirectory     string
		AdditionalDirectories []string
	}
	if e := readJSON(filepath.Join(dir, "ascendarasettings.json"), &cfg); e != nil {
		return nil, e
	}
	out := []entry{}
	seen := map[string]bool{}
	for _, root := range append([]string{cfg.DownloadDirectory}, cfg.AdditionalDirectories...) {
		if !local(root) {
			continue
		}
		items, e := os.ReadDir(root)
		if e != nil {
			continue
		}
		for _, f := range items {
			if !f.IsDir() {
				continue
			}
			folder := filepath.Join(root, f.Name())
			var g ascGame
			if err := readJSON(filepath.Join(folder, f.Name()+".ascendara.json"), &g); err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return nil, err
			}
			if g.Deleted {
				continue
			}
			r := ascRow(g, folder, false)
			k := normalize(r.Exe)
			if k == "." {
				k = normalize(folder)
			}
			if !seen[k] {
				out = append(out, r)
				seen[k] = true
			}
		}
	}
	var custom struct{ Games []ascGame }
	if local(cfg.DownloadDirectory) {
		if err := readJSON(filepath.Join(cfg.DownloadDirectory, "games.json"), &custom); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		for _, g := range custom.Games {
			if !g.Deleted && local(g.Executable) && !seen[normalize(g.Executable)] {
				out = append(out, ascRow(g, filepath.Dir(g.Executable), true))
				seen[normalize(g.Executable)] = true
			}
		}
	}
	return out, nil
}
