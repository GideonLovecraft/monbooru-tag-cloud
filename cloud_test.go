package main

import (
	"bytes"
	"context"
	"html/template"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func testCategories() []monCategory {
	return []monCategory{
		{ID: 1, Name: "general", Color: "#3d90e3"},
		{ID: 2, Name: "artist", Color: "#cc0000"},
		{ID: 3, Name: "copyright", Color: "#aa00aa"},
		{ID: 4, Name: "character", Color: "#00aa00"},
		{ID: 5, Name: "rating", Color: "#ed5d1f"},
		{ID: 6, Name: "year", Color: "#4a8fa8"},
		{ID: 7, Name: "meta", Color: "#ffaa00"},
	}
}

func TestTagCloudDefaultsAndClamping(t *testing.T) {
	cats := testCategories()
	s := tagCloudParams(url.Values{}, cats)
	if s.CategoriesMode != "core" || len(s.Selected) != 4 ||
		!s.Selected["artist"] || !s.Selected["general"] || !s.Selected["copyright"] || !s.Selected["character"] ||
		s.Selected["rating"] || s.Selected["year"] || s.Selected["meta"] ||
		s.Limit != 100 || s.Colour != "category" || s.Placement != "popularity" ||
		s.Angle != "random" || s.Font != "random" || s.TextSize != 100 || s.Spread != 70 || s.Gap != 0 {
		t.Fatalf("defaults = %+v", s)
	}
	s = tagCloudParams(url.Values{
		"limit": {"9999"}, "spread": {"-5"}, "size": {"999"}, "gap": {"-4"},
		"colour": {"bogus"}, "placement": {"bogus"}, "angle": {"bogus"}, "font": {"bogus"},
	}, cats)
	if s.Limit != tagCloudMaxTags || s.Spread != 0 || s.TextSize != 140 || s.Gap != 0 ||
		s.Colour != "category" || s.Placement != "popularity" || s.Angle != "random" || s.Font != "random" {
		t.Fatalf("clamped = %+v", s)
	}
}

func TestTagCloudTogglesKeepRelativeState(t *testing.T) {
	cats := testCategories()
	q := url.Values{
		"categories": {"general,character"}, "limit": {"137"}, "colour": {"mono"},
		"placement": {"random"}, "angle": {"hv25"}, "font": {"impact"}, "size": {"125"},
		"spread": {"33"}, "gap": {"7"},
	}
	state, data := tagCloudChoices(q, cats)
	if state.CategoriesMode != "general,character" || data.Limit != 137 ||
		data.Angle != "hv25" || data.Font != "impact" || data.TextSize != 125 {
		t.Fatalf("state = %+v data=%+v", state, data)
	}
	var activeAngle bool
	var labels []string
	for _, a := range data.Angles {
		labels = append(labels, a.Label)
		if a.Label == "HV25" && a.Active {
			activeAngle = true
		}
	}
	if got := strings.Join(labels, "|"); got != "H|HV25|HV50|ANGLE" || !activeAngle {
		t.Fatalf("angles = %q active=%v", got, activeAngle)
	}
	u := string(data.Angles[0].URL)
	if !strings.HasPrefix(u, "?") || strings.HasPrefix(u, "/") {
		t.Fatalf("angle URL is not plugin-relative: %q", u)
	}
	parsed, err := url.Parse(u)
	if err != nil {
		t.Fatal(err)
	}
	values := parsed.Query()
	if values.Get("limit") != "137" || values.Get("colour") != "mono" ||
		values.Get("placement") != "random" || values.Get("font") != "impact" ||
		values.Get("size") != "125" || values.Get("spread") != "33" || values.Get("gap") != "7" {
		t.Fatalf("link lost state: %s", u)
	}
	if values.Has("counts") {
		t.Fatalf("counts should be absent: %s", u)
	}
	var presetLabels []string
	for _, preset := range data.Presets {
		presetLabels = append(presetLabels, preset.Label)
	}
	if got := strings.Join(presetLabels, "|"); got != "Core|All tags" {
		t.Fatalf("presets = %q", got)
	}
}

type fakeCaller struct {
	tags       map[string]monTagPage
	categories []monCategory
	visible    map[string]int
	mu         sync.Mutex
	calls      []string
}

func (f *fakeCaller) Call(_ context.Context, method, route string, _ any, out any) error {
	f.mu.Lock()
	f.calls = append(f.calls, method+" "+route)
	f.mu.Unlock()
	u, _ := url.Parse(route)
	switch target := out.(type) {
	case *[]monCategory:
		*target = f.categories
	case *monTagPage:
		*target = f.tags[u.Query().Get("category")]
	default:
		panic("unexpected output type")
	}
	return nil
}

func (f *fakeCaller) Count(_ context.Context, gallery, query string) (int, error) {
	f.mu.Lock()
	f.calls = append(f.calls, "COUNT "+gallery+" "+query)
	f.mu.Unlock()
	return f.visible[strings.Fields(query)[0]], nil
}

func TestLoadTagCloudMergesCategoriesAndRanksByUsage(t *testing.T) {
	cats := testCategories()
	fake := &fakeCaller{categories: cats}
	fake.tags = map[string]monTagPage{
		"general": {Total: 2, Results: []monTag{
			{ID: 1, Name: "zebra", Category: "general", UsageCount: 8},
			{ID: 2, Name: "alpha", Category: "general", UsageCount: 3},
		}},
		"character": {Total: 2, Results: []monTag{
			{ID: 3, Name: "bravo", Category: "character", UsageCount: 8},
			{ID: 4, Name: "charlie", Category: "character", UsageCount: 5},
		}},
	}
	selected := map[string]bool{"general": true, "character": true}
	rows, total, err := loadTagCloud(context.Background(), fake, "sample gallery", cats, selected, 3, "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 4 || len(rows) != 3 {
		t.Fatalf("total=%d rows=%d", total, len(rows))
	}
	got := []string{rows[0].Name, rows[1].Name, rows[2].Name}
	want := []string{"bravo", "zebra", "charlie"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ranking=%v want %v", got, want)
		}
	}
	if rows[1].CategoryName != "general" || rows[1].CategoryColor != "#3d90e3" || rows[0].Tier != 1 {
		t.Fatalf("rows = %+v", rows)
	}
	sawGallery := false
	for _, call := range fake.calls {
		if strings.Contains(call, "gallery=sample+gallery") {
			sawGallery = true
		}
	}
	if !sawGallery {
		t.Fatalf("gallery was not passed to API: %v", fake.calls)
	}
}

func TestLoadTagCloudCountsOnlyVisibleUsesUnderCeiling(t *testing.T) {
	cats := testCategories()
	fake := &fakeCaller{
		categories: cats,
		tags: map[string]monTagPage{
			"general": {Total: 4, Results: []monTag{
				{ID: 1, Name: "hidden_only", Category: "general", UsageCount: 100},
				{ID: 2, Name: "mostly_hidden", Category: "general", UsageCount: 90},
				{ID: 3, Name: "popular_visible", Category: "general", UsageCount: 80},
				{ID: 4, Name: "small_visible", Category: "general", UsageCount: 70},
			}},
		},
		visible: map[string]int{
			"general:hidden_only":     0,
			"general:mostly_hidden":   10,
			"general:popular_visible": 40,
			"general:small_visible":   30,
		},
	}
	visible := "-rating:sensitive -rating:questionable -rating:explicit"
	rows, _, err := loadTagCloud(context.Background(), fake, "sample gallery", cats,
		map[string]bool{"general": true}, 3, visible)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %+v", rows)
	}
	got := []string{
		rows[0].Name + "=" + strconv.Itoa(rows[0].UsageCount),
		rows[1].Name + "=" + strconv.Itoa(rows[1].UsageCount),
		rows[2].Name + "=" + strconv.Itoa(rows[2].UsageCount),
	}
	want := []string{"popular_visible=40", "small_visible=30", "mostly_hidden=10"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("visible ranking = %v, want %v", got, want)
	}
	foundCount := false
	for _, call := range fake.calls {
		if call == "COUNT sample gallery general:hidden_only "+visible {
			foundCount = true
		}
	}
	if !foundCount {
		t.Fatalf("no ceiling-filtered count for hidden_only: %v", fake.calls)
	}
}

func TestCloudTemplateRendersPluginLinks(t *testing.T) {
	cats := testCategories()
	state, data := tagCloudChoices(url.Values{}, cats)
	data.Tags = []tagCloudTag{
		{ID: 1, Name: "zebra", CategoryName: "general", CategoryColor: "#3d90e3", UsageCount: 8, Tier: 1},
	}
	data.ShownCount, data.MatchingCount, data.Gallery = 1, 2, "sample"
	page, err := template.New("tag_cloud.html").Funcs(templateFuncs()).ParseFiles("templates/tag_cloud.html")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := page.Execute(&out, data); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<script src="static/tag-cloud.js" defer></script>`,
		`href="?`,
		`href="/?q=general%3Azebra"`,
		`target="_top"`,
		`style="--cloud-cat: var(--cat-3d90e3,#3d90e3)"`,
		`data-placement="popularity"`,
		`max="250"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("rendered page lacks %q", want)
		}
	}
	if state.CategoriesMode != "core" {
		t.Fatalf("mode = %q", state.CategoriesMode)
	}
}
