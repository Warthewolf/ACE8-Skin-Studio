package main

// Season skin tables. Since the Season 2 update (December 2026) the game reads its skins through a
// composite table, CDT_Skin, whose parent tables are DT_Skin and one table per season:
//
//	/Game/Datatables/Information/CDT_Skin                                     the composite
//	/Game/Datatables/Information/DT_Skin                                      its first parent
//	/Game/SeasonData/Season0002/Datatables/Information/DT_Skin_Season0002     a season's skins
//
// A composite table takes its rows from its parents when it loads, so a mod that changes DT_Skin
// still changes the game's skin list (the Ladon mod's DT_Skin shows in game after the update), and
// new skins keep going into DT_Skin only. The season tables are read, never written: their skins
// can be started from (the Su-30SM, aircraft 137, has all its skins there), their numbers are never
// given to new skins, and the files they use are never written over.
//
// They are fetched once per game version, with the base files (an update empties the base folder).
// base/seasons.json records which season tables the composite named, also when it named none, so a
// game without seasons is not asked again every time.

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	compositeSkinPath = "/Game/Datatables/Information/CDT_Skin"
	seasonsFile       = "seasons.json"
)

type seasonsStamp struct {
	Paks   string   `json:"paks"`   // the game's containers when this was made
	Tables []string `json:"tables"` // the composite's parent skin tables other than DT_Skin, by game path
}

// isSeasonSkinTable tells whether a name in the composite's package is one of its parent skin
// tables other than DT_Skin: a game path whose last part starts with DT_Skin.
func isSeasonSkinTable(name string) bool {
	if !strings.HasPrefix(name, "/Game/") || name == skinTablePath || strings.ContainsAny(name, ".:\\") {
		return false
	}
	return strings.HasPrefix(path.Base(name), "DT_Skin_") && safeGamePath(name)
}

// seasonTablesIn lists the season skin tables a composite's package names, sorted (Season0002
// before Season0003, the order the game adds them in).
func seasonTablesIn(names []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range names {
		if isSeasonSkinTable(n) && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// ensureSeasonTables fetches the composite skin table and the season skin tables once per game
// version and returns the season tables' game paths. It is called after ensureBase, which has
// already emptied the base folder if the game was updated. A game with no composite gives none.
func ensureSeasonTables(j *Job, s Settings) ([]string, error) {
	baseMu.Lock()
	defer baseMu.Unlock()
	dir := s.baseDir()
	sig := paksSignature(s.PaksDir)
	stampPath := filepath.Join(dir, seasonsFile)
	var st seasonsStamp
	if b, err := os.ReadFile(stampPath); err == nil && json.Unmarshal(b, &st) == nil && (sig == "" || st.Paks == sig) {
		return st.Tables, nil
	}
	retoc, err := needExtractSetup(s)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// one run for both: the composite, and every season's skin table (DT_Skin_Season0002, ...)
	if j != nil {
		j.Log("Fetching from the game: the season skin tables")
	}
	if err := retocToLegacy(j, s, retoc, []string{strings.TrimPrefix(compositeSkinPath, "/Game/") + ".", "/DT_Skin_Season"}, dir); err != nil {
		return nil, err
	}
	st = seasonsStamp{Paks: sig, Tables: []string{}}
	if p, err := LoadPackage(gameFile(dir, s.Project, compositeSkinPath)); err == nil {
		for _, t := range seasonTablesIn(p.Names) {
			if _, err := os.Stat(gameFile(dir, s.Project, t) + ".uasset"); err == nil {
				st.Tables = append(st.Tables, t)
			} else if j != nil {
				j.Log("The game's skin list names %s, which could not be fetched; its skins are left out.", t)
			}
		}
	} else if j != nil {
		j.Log("The game has no composite skin list (%s); it has no season skins.", path.Base(compositeSkinPath))
	}
	b, _ := json.Marshal(st)
	os.WriteFile(stampPath, b, 0o644)
	return st.Tables, nil
}

// addSeasonRows reads the season skin tables already in the base folder (as ensureSeasonTables
// recorded them) and puts their rows into st.Extra. A table that cannot be read is left out, with
// a note in the log: the program still works for every other skin.
func addSeasonRows(j *Job, s Settings, st *SkinTable, tables []string) {
	st.Extra = nil
	for _, t := range tables {
		et, err := loadSkinTableAt(gameFile(s.baseDir(), s.Project, t), t, st.sc)
		if err != nil {
			if j != nil {
				j.Log("The season skin table %s could not be read (%v); its skins are left out.", path.Base(t), err)
			}
			continue
		}
		st.Extra = append(st.Extra, et.Rows...)
	}
}

// recordedSeasonTables gives the season tables base/seasons.json lists, without fetching anything
// (nil when they have not been fetched yet).
func recordedSeasonTables(s Settings) []string {
	var st seasonsStamp
	b, err := os.ReadFile(filepath.Join(s.baseDir(), seasonsFile))
	if err != nil || json.Unmarshal(b, &st) != nil {
		return nil
	}
	if sig := paksSignature(s.PaksDir); sig != "" && st.Paks != sig {
		return nil
	}
	return st.Tables
}
