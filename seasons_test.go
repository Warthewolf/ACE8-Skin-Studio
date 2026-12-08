package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const seasonTwoSkins = "/Game/SeasonData/Season0002/Datatables/Information/DT_Skin_Season0002"

func su30Material(n int) string {
	return fmt.Sprintf("/Game/Vehicles/Aircraft/PP/PP0037_su30sm_L001/Materials/%03d/MI_PP0037_su30sm_L001_%03d_Decal", n, n)
}

// The composite skin table's package names its parent tables; the season ones are picked out.
func TestSeasonTablesIn(t *testing.T) {
	names := []string{
		"/Game/Datatables/Information/CDT_Skin", "CDT_Skin", "/Script/Engine", "/Script/LiveGame",
		"/Game/Datatables/Information/DT_Skin",
		"/Game/SeasonData/Season0003/Datatables/Information/DT_Skin_Season0003",
		seasonTwoSkins, seasonTwoSkins,
		"/Game/UI/Texture/Icon/Skin/T_UI_Icon_Skin_su47",
		"/Game/SeasonData/Season0002/Datatables/Information/DT_Skin_Season0002.DT_Skin_Season0002",
		"/Game/../Datatables/DT_Skin_Evil", "/Game/A/DT_SkinTone",
	}
	got := seasonTablesIn(names)
	want := []string{seasonTwoSkins, "/Game/SeasonData/Season0003/Datatables/Information/DT_Skin_Season0003"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v", got)
	}
}

// Since the Season 2 update the Su-30SM (PP0037_su30sm_L001) has all its skins in the season table,
// under aircraft 137. Its name has a part after the model, which the name pattern must take.
func TestSkinAircraftSeason(t *testing.T) {
	_, a, folder, err := vehicleOfTexture("/Game/Vehicles/Aircraft/PP/PP0037_su30sm_L001/Textures/001/T_PP0037_su30sm_L001_001_C")
	if err != nil || a != 37 || folder != "001" {
		t.Fatalf("vehicle number %d, folder %q, %v", a, folder, err)
	}
	if _, _, _, err := vehicleOfTexture("/Game/Vehicles/Aircraft/PP/PP0037_/Textures/001/T_X"); err == nil {
		t.Fatal("a name with an empty part was taken")
	}
	st := &SkinTable{Rows: []SkinRow{
		fakeSkinRow(skinIDOf(22, 1), "/Game/Vehicles/Aircraft/PP/PP0022_f16c/Materials/001/MI_PP0022_f16c_001_Decal"),
	}, Extra: []SkinRow{
		fakeSkinRow(skinIDOf(22, 112), "/Game/Vehicles/Aircraft/PP/PP0022_f16c/Materials/112/MI_PP0022_f16c_112_Decal"),
		fakeSkinRow(skinIDOf(137, 1), su30Material(1)),
		fakeSkinRow(skinIDOf(137, 401), su30Material(401)),
	}}
	if got := skinAircraft(st, "PP0037_su30sm_L001", 37); got != 137 {
		t.Fatalf("PP0037_su30sm_L001 -> %d, want 137", got)
	}
	if got := skinAircraft(st, "PP0022_f16c", 22); got != 22 {
		t.Fatalf("PP0022_f16c -> %d", got)
	}
	// a version of an aircraft with its own name, listed under the aircraft's number, stays there
	st.Extra = append(st.Extra, fakeSkinRow(skinIDOf(22, 113), "/Game/Vehicles/Aircraft/PP/PP0022_f16c_ms01/Materials/113/MI_X_Decal"))
	if got := skinAircraft(st, "PP0022_f16c_ms01", 22); got != 22 {
		t.Fatalf("PP0022_f16c_ms01 -> %d", got)
	}
	// lookups see the season rows; the table's own rows are what is written
	if st.Find(skinIDOf(137, 1)) == nil || st.Find(skinIDOf(22, 112)) == nil {
		t.Fatal("season rows not found")
	}
	if u := st.UsedSlots(22); !u[1] || !u[112] || !u[113] || len(st.UsedSlots(137)) != 2 {
		t.Fatalf("used slots %v %v", st.UsedSlots(22), st.UsedSlots(137))
	}
	if len(st.Rows) != 1 || len(st.AllRows()) != 5 {
		t.Fatalf("rows %d, all %d", len(st.Rows), len(st.AllRows()))
	}
}

// Another tool's DT_Skin that carries a season table's row (as the game has it, or changed) has not
// made a new skin: it is not taken in, and it is not counted as a change either (the game reads the
// season table after DT_Skin, so a DT_Skin row cannot change it).
func TestAdoptIgnoresSeasonRows(t *testing.T) {
	st, ut := synthGameLists()
	season := synthSkinRow(21112001, gameMaterial(112), "AircraftSkin_Name_su57_112")
	st.Extra = []SkinRow{season}
	copied := synthSkinRow(21112001, "/Game/Other/MI_Other_Decal", "AircraftSkin_Name_su57_112")
	other := otherModLists([]SkinRow{copied, synthSkinRow(21601001, "/Game/Other/MI_New_Decal", "Other_Name")}, synthEntry(1400589, 21601001))
	adopted := []AdoptedMod{{Folder: "Other", NewSkins: []AdoptedSkin{}, read: true}}
	adoptLists(testJob(), st, ut, nil, adopted, []adoptedLists{other}, SkinListState{})
	if adopted[0].Changed != 0 || len(adopted[0].NewSkins) != 1 || adopted[0].NewSkins[0].Number != 601 {
		t.Fatalf("adopted %+v", adopted[0])
	}
	if len(st.Rows) != 3 || st.Find(21112001).Material() != season.Material() {
		t.Fatalf("%d rows; 112 is %s", len(st.Rows), st.Find(21112001).Material())
	}
}

// The game's real tables after the Season 2 update, when this machine has them.
func TestSeasonSkinsGame(t *testing.T) {
	needFile(t, gameExports+"/Datatables/Information/CDT_Skin.uasset")
	needFile(t, gameExports+"/SeasonData/Season0002/Datatables/Information/DT_Skin_Season0002.uasset")
	st, ut := loadGameTables(t)
	cp, err := LoadPackage(gameExports + "/Datatables/Information/CDT_Skin")
	if err != nil {
		t.Fatal(err)
	}
	seasons := seasonTablesIn(cp.Names)
	if len(seasons) != 1 || seasons[0] != seasonTwoSkins {
		t.Fatalf("the composite names %v", seasons)
	}
	et, err := loadSkinTableAt(gameExports+"/SeasonData/Season0002/Datatables/Information/DT_Skin_Season0002", seasonTwoSkins, builtinSchema)
	if err != nil {
		t.Fatal(err)
	}
	if len(et.Rows) < 60 {
		t.Fatalf("%d season rows", len(et.Rows))
	}
	for _, r := range et.Rows {
		if n := slotOf(r.SkinID()); n >= firstSlotNumber {
			t.Fatalf("the season has skin %d, in the numbers new skins get", r.SkinID())
		}
	}
	st.Extra = et.Rows
	if got := skinAircraft(st, "PP0037_su30sm_L001", 37); got != 137 {
		t.Fatalf("PP0037_su30sm_L001 -> %d", got)
	}
	if st.SortBase(137) <= 0 {
		t.Fatalf("sort base %d", st.SortBase(137))
	}
	// a new Su-30SM skin based on its skin 001 goes into DT_Skin, after the game's own
	m := fakeSlotMod("Flanker_abcde", UnlockMission)
	sl := &m.Manifest.Slots[0]
	sl.Aircraft, sl.Plane, sl.Template = 137, "su30sm_L001", skinIDOf(137, 1)
	before := len(st.Rows)
	placed, assign, refs := assignNumbers(st, ut, []InstalledSlotMod{m}, SkinListState{})
	if len(assign) != 1 || placed[0].Problem != "" || placed[0].SkinID != skinIDOf(137, firstSlotNumber) {
		t.Fatalf("placed %+v", placed)
	}
	if err := addSlotRows(builtinSchema, st, ut, placed, refs); err != nil {
		t.Fatal(err)
	}
	r := st.Find(placed[0].SkinID)
	if len(st.Rows) != before+1 || r == nil || r.Obj.Int("SortNumber") != st.SortBase(137)+900 {
		t.Fatalf("%d rows; new row %+v", len(st.Rows), r)
	}
	ua, ue, err := st.Write()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writePackageFiles(filepath.Join(dir, "DT_Skin"), ua, ue, nil)
	back, err := LoadSkinTable(filepath.Join(dir, "DT_Skin"), builtinSchema)
	if err != nil || len(back.Rows) != before+1 || back.Find(placed[0].SkinID) == nil {
		t.Fatalf("written list: %v", err)
	}
}

// The season tables are fetched with the base files, once per game version, and their rows are in
// the skin list's Extra.
func TestSeasonTablesFetched(t *testing.T) {
	e := newSlotEnv(t)
	needFile(t, gameExports+"/Datatables/Information/CDT_Skin.uasset")
	needFile(t, gameExports+"/SeasonData/Season0002/Datatables/Information/DT_Skin_Season0002.uasset")
	content := filepath.Join(e.game, "Live", "Content")
	for _, rel := range []string{"Datatables/Information/CDT_Skin", "SeasonData/Season0002/Datatables/Information/DT_Skin_Season0002"} {
		for _, ext := range []string{".uasset", ".uexp"} {
			copyFile(filepath.Join(gameExports, rel+ext), filepath.Join(content, rel+ext))
		}
	}
	for i := 0; i < 2; i++ {
		st, _, err := loadBaseTables(testJob(), e.s)
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Extra) < 60 || st.Find(skinIDOf(137, 1)) == nil {
			t.Fatalf("pass %d: %d season rows", i, len(st.Extra))
		}
	}
	b, _ := os.ReadFile(e.log)
	if n := strings.Count(string(b), "/DT_Skin_Season"); n != 1 {
		t.Fatalf("the season tables were fetched %d times:\n%s", n, b)
	}
	if got := recordedSeasonTables(e.s); len(got) != 1 || got[0] != seasonTwoSkins {
		t.Fatalf("recorded %v", got)
	}
}

// A game from before the seasons has no composite skin table: nothing is left out, and it is not
// asked for again every time.
func TestNoSeasonTables(t *testing.T) {
	e := newSlotEnv(t)
	for i := 0; i < 2; i++ {
		st, _, err := loadBaseTables(testJob(), e.s)
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Extra) != 0 {
			t.Fatalf("%d season rows", len(st.Extra))
		}
	}
	b, _ := os.ReadFile(e.log)
	if n := strings.Count(string(b), "/DT_Skin_Season"); n != 1 {
		t.Fatalf("asked %d times:\n%s", n, b)
	}
}
