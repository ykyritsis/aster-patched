package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
	"github.com/syndtr/goleveldb/leveldb/util"
)

type object map[string]json.RawMessage
type game struct {
	Cover, Hero, Logo, Icon                                                         string `json:"-"`
	LastPlayed                                                                      any    `json:"lastTimePlayed"`
	Shop, ObjectID, Title, ExecutablePath                                           string
	IsDeleted, IsConcealed                                                          bool
	PlayTimeInMilliseconds, SteamPlayTimeInMilliseconds, EpicPlayTimeInMilliseconds float64
	AchievementCount, UnlockedAchievementCount                                      *float64
	List                                                                            []achievement `json:"-"`
}

const prefix = "hydralauncher://run?shop="

func identity(link string) string { return fmt.Sprintf("hydraneo-%x", sha256.Sum256([]byte(link))) }
func regular(p string) bool       { s, e := os.Stat(p); return e == nil && s.Mode().IsRegular() }
func readGames(dir string) ([]game, int, error) {
	for _, name := range []string{"CURRENT", "LOCK"} {
		if !regular(filepath.Join(dir, name)) {
			return nil, 0, fmt.Errorf("missing %s in %s. Open Hydra Neo once and exit it completely", name, dir)
		}
	}
	db, err := leveldb.OpenFile(dir, &opt.Options{ReadOnly: true, ErrorIfMissing: true, Strict: opt.StrictAll})
	if err != nil {
		return nil, 0, fmt.Errorf("cannot read Hydra. Exit it from the tray first. %w", err)
	}
	defer db.Close()
	it := db.NewIterator(util.BytesPrefix([]byte("!games!")), nil)
	defer it.Release()
	var account string
	if v, e := db.Get([]byte("user"), nil); e == nil {
		var u object
		if json.Unmarshal(v, &u) == nil {
			account = field(u, "id")
		}
	}
	var games []game
	skipped := 0
	for it.Next() {
		var g game
		if json.Unmarshal(it.Value(), &g) != nil || g.IsDeleted || g.IsConcealed || g.Shop == "" || g.ObjectID == "" || string(it.Key()) != "!games!"+g.Shop+":"+g.ObjectID {
			skipped++
			continue
		}
		if !filepath.IsAbs(g.ExecutablePath) || strings.HasPrefix(g.ExecutablePath, `\\`) || strings.HasPrefix(g.ExecutablePath, "//") || !strings.EqualFold(filepath.Ext(g.ExecutablePath), ".exe") || !regular(g.ExecutablePath) {
			g.ExecutablePath = ""
		}
		key := g.Shop + ":" + g.ObjectID
		if v, e := db.Get([]byte("!gameShopAssets!"+key), nil); e == nil {
			var assets object
			if json.Unmarshal(v, &assets) == nil {
				g.Cover = field(assets, "libraryImageUrl")
				if g.Cover == "" {
					g.Cover = field(assets, "coverImageUrl")
				}
				g.Hero = field(assets, "libraryHeroImageUrl")
				g.Logo = field(assets, "logoImageUrl")
				g.Icon = field(assets, "iconUrl")
			}
			if json.Unmarshal(v, &assets) == nil && strings.TrimSpace(field(assets, "title")) != "" {
				g.Title = field(assets, "title")
			}
		}
		if account != "" && len(key) <= 100 {
			file := filepath.Join(filepath.Dir(dir), "AsterAchievements", fmt.Sprintf("%x.json", key))
			if info, e := os.Stat(file); e == nil && info.Size() < 16<<20 {
				var exp struct {
					User string
					List []achievement
				}
				if v, e := os.ReadFile(file); e == nil && json.Unmarshal(v, &exp) == nil && exp.User == account {
					g.List = exp.List
				}
			}
		}
		g.Title = strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, g.Title))
		if g.Title == "" && g.ExecutablePath == "" {
			g.Title = g.Shop + " " + g.ObjectID
		}
		if g.Title == "" {
			g.Title = strings.TrimSuffix(filepath.Base(g.ExecutablePath), filepath.Ext(g.ExecutablePath))
		}
		games = append(games, g)
	}
	return games, skipped, it.Error()
}
func field(o object, k string) string { var s string; _ = json.Unmarshal(o[k], &s); return s }
func raw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
func normalize(p string) string { return strings.ToLower(filepath.Clean(p)) }
func linkFor(g game) string {
	escape := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), ".", "%2E") }
	return prefix + escape(g.Shop) + "&objectId=" + escape(g.ObjectID)
}

type achievement struct {
	Icon        string   `json:"icon,omitempty"`
	Rarity      *float64 `json:"rarity,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Secret      bool     `json:"secret"`
	Unlocked    bool     `json:"unlocked"`
	UnlockedAt  *int64   `json:"unlockedAt"`
}
type stats struct {
	Installed bool          `json:"installed"`
	Minutes   uint64        `json:"minutes"`
	Total     *uint32       `json:"total"`
	Unlocked  *uint32       `json:"unlocked"`
	List      []achievement `json:"list"`
}

func count(v *float64) *uint32 {
	if v == nil || *v < 0 || *v > math.MaxUint32 || math.Trunc(*v) != *v {
		return nil
	}
	n := uint32(*v)
	return &n
}
func summarize(g game) stats {
	ms := max(0, g.PlayTimeInMilliseconds) + max(0, g.SteamPlayTimeInMilliseconds) + max(0, g.EpicPlayTimeInMilliseconds)
	s := stats{g.ExecutablePath != "", uint64(min(ms/60000, 52596000)), count(g.AchievementCount), count(g.UnlockedAchievementCount), g.List}
	if len(g.List) > 0 {
		total, unlocked := uint32(len(g.List)), uint32(0)
		for _, a := range g.List {
			if a.Unlocked {
				unlocked++
			}
		}
		if (s.Total != nil && *s.Total > total) || (s.Unlocked != nil && *s.Unlocked > unlocked) {
			s.List = nil
		} else {
			s.Total = &total
			s.Unlocked = &unlocked
		}
	}
	return s
}
func (s stats) label() string {
	status := "Not installed"
	if s.Installed {
		status = "Installed"
	}
	a := ""
	if s.Unlocked != nil {
		a = fmt.Sprintf(" · %d unlocked", *s.Unlocked)
	}
	if s.Total != nil && *s.Total > 0 {
		a = fmt.Sprintf(" · %d achievements", *s.Total)
		if s.Unlocked != nil {
			a = fmt.Sprintf(" · %d/%d achievements", *s.Unlocked, *s.Total)
		}
	}
	return fmt.Sprintf("Hydra · %s · %dh %02dm%s", status, s.Minutes/60, s.Minutes%60, a)
}
func plan(data []byte, games []game, remove bool) ([]byte, []string, error) {
	var user object
	var rows []object
	if json.Unmarshal(data, &user) != nil || json.Unmarshal(user["custom"], &rows) != nil || rows == nil {
		return nil, nil, errors.New("unrecognised Aster user.json or missing custom list")
	}
	meta := map[string]object{}
	history := map[string]stats{}
	if (user["meta"] != nil && json.Unmarshal(user["meta"], &meta) != nil) || meta == nil || (user["hydraNeo"] != nil && json.Unmarshal(user["hydraNeo"], &history) != nil) || history == nil {
		return nil, nil, errors.New("invalid Aster metadata")
	}
	result := make([]object, 0, len(rows))
	index := map[string]object{}
	paths := map[string]bool{}
	var changes []string
	for _, row := range rows {
		id, p := field(row, "id"), field(row, "path")
		if id == "" || index[id] != nil {
			return nil, nil, errors.New("invalid or duplicate Aster custom ID")
		}
		if remove && strings.HasPrefix(p, prefix) && id == identity(p) {
			changes = append(changes, "Remove  "+field(row, "name"))
			key := "custom:" + id
			if prev, ok := history[key]; ok && field(meta[key], "userTag") == prev.label() {
				delete(meta[key], "userTag")
			}
			delete(history, key)
			if len(meta[key]) == 0 {
				delete(meta, key)
			}
			continue
		}
		index[id] = row
		paths[normalize(p)] = true
		if target := field(row, "target"); target != "" {
			paths[normalize(target)] = true
		}
		result = append(result, row)
	}
	if !remove {
		for _, g := range games {
			link := linkFor(g)
			id := identity(link)
			key := "custom:" + id
			row := index[id]
			verb := "Update"
			changed := false
			if row == nil {
				if (g.ExecutablePath != "" && paths[normalize(g.ExecutablePath)]) || paths[normalize(link)] {
					continue
				}
				row = object{"id": raw(id), "name": raw(g.Title), "args": raw([]string{}), "path": raw(link)}
				result = append(result, row)
				index[id] = row
				paths[normalize(link)] = true
				verb = "Add"
				changed = true
			} else if field(row, "path") != link {
				continue
			}
			if field(row, "target") != g.ExecutablePath {
				changed = true
				if g.ExecutablePath == "" {
					delete(row, "target")
				} else {
					row["target"] = raw(g.ExecutablePath)
				}
			}
			if g.ExecutablePath != "" {
				paths[normalize(g.ExecutablePath)] = true
			}
			s := summarize(g)
			old, ok := history[key]
			if !ok || !reflect.DeepEqual(old, s) {
				changed = true
			}
			m := meta[key]
			if m == nil {
				m = object{}
				meta[key] = m
			}
			var minutes uint64
			if m["trackedMinutes"] != nil && json.Unmarshal(m["trackedMinutes"], &minutes) != nil {
				return nil, nil, errors.New("invalid trackedMinutes")
			}
			if s.Minutes > minutes {
				m["trackedMinutes"] = raw(s.Minutes)
				changed = true
			}
			tag := field(m, "userTag")
			if tag != s.label() && (tag == "" || (ok && tag == old.label()) || (!ok && (strings.HasPrefix(tag, "Hydra · Installed · ") || strings.HasPrefix(tag, "Hydra · Not installed · ")))) {
				m["userTag"] = raw(s.label())
				changed = true
			}
			history[key] = s
			if changed {
				changes = append(changes, verb+"  "+field(row, "name")+"  |  "+s.label())
			}
		}
	}
	if len(changes) == 0 {
		return data, nil, nil
	}
	user["custom"] = raw(result)
	user["meta"] = raw(meta)
	if len(history) > 0 {
		user["hydraNeo"] = raw(history)
	} else {
		delete(user, "hydraNeo")
	}
	out, err := json.Marshal(user)
	return out, changes, err
}
func staged(dir, pattern string, data []byte) (string, error) {
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
func commit(path string, before, after []byte, check func() error) error {
	dir := filepath.Dir(path)
	tmp, err := staged(dir, "hydra-*.tmp", after)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	backup, err := staged(dir, "user-before-hydra-*.bak", before)
	if err != nil {
		return err
	}
	fmt.Println("Private backup saved at", backup)
	if err = check(); err != nil {
		return err
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, before) {
		return errors.New("Aster data changed. Close Aster and retry")
	}
	return os.Rename(tmp, path)
}

var input = bufio.NewReader(os.Stdin)

func line() string { s, _ := input.ReadString('\n'); return strings.TrimSpace(s) }
func run() error {
	fmt.Println("Aster + Hydra Neo  |  Windows library importer")
	fmt.Println("Close both launchers, including their tray icons.")
	fmt.Print("[1] Import / refresh full library   [2] Remove imports   [Enter] Exit > ")
	action := line()
	if action != "1" && action != "2" {
		return nil
	}
	remove := action == "2"
	if err := closed(remove); err != nil {
		return err
	}
	local := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(local) {
		return errors.New("LOCALAPPDATA missing")
	}
	path := filepath.Join(local, "Aster", "Data", "user.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("run Aster once and exit first. %w", err)
	}
	var games []game
	if !remove {
		if err := protocol(); err != nil {
			fmt.Println("Warning: games may not launch.", err)
		}
		root := os.Getenv("HYDRA_USER_DATA")
		if root == "" {
			root = filepath.Join(os.Getenv("APPDATA"), "hydralauncher-native")
		}
		if !filepath.IsAbs(root) {
			return errors.New("expected absolute Hydra profile path")
		}
		var skipped int
		games, skipped, err = readGames(filepath.Join(root, "hydra-db"))
		if err != nil {
			return err
		}
		installed, lists := 0, 0
		for _, g := range games {
			if g.ExecutablePath != "" {
				installed++
			}
			if len(summarize(g).List) > 0 {
				lists++
			}
		}
		fmt.Printf("%d installed, %d without local EXE, %d detailed lists, %d hidden/deleted/invalid records.\n", installed, len(games)-installed, lists, skipped)
	}
	next, changes, err := plan(data, games, remove)
	if err != nil {
		return err
	}
	if len(changes) == 0 {
		fmt.Println("No changes needed.")
		return nil
	}
	for _, s := range changes {
		fmt.Println(s)
	}
	fmt.Printf("Apply %d changes to Aster? Type YES to save > ", len(changes))
	if line() != "YES" {
		fmt.Println("Cancelled.")
		return nil
	}
	if err = commit(path, data, next, func() error { return closed(remove) }); err != nil {
		return err
	}
	fmt.Println("Saved. Start Aster and rescan your library.")
	return nil
}
func main() {
	if len(os.Args) == 3 && os.Args[1] == "--scan" {
		if err := scan(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	err := run()
	if err != nil {
		fmt.Println("Stopped:", err)
	}
	fmt.Print("Press Enter to close.")
	line()
	if err != nil {
		os.Exit(1)
	}
}
