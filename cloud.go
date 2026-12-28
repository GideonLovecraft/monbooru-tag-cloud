package main

import (
	"context"
	"html/template"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	tagCloudMinTags = 1
	tagCloudMaxTags = 250
	tagPageSize     = 500
)

var categoryColorRe = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

type monCategory struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	IsBuiltin bool   `json:"is_builtin"`
	Position  int    `json:"position"`
}

type monTag struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Color      string `json:"color"`
	UsageCount int    `json:"usage_count"`
}

type monTagPage struct {
	Page    int      `json:"page"`
	Limit   int      `json:"limit"`
	Total   int      `json:"total"`
	Results []monTag `json:"results"`
}

type cloudCaller interface {
	Call(ctx context.Context, method, route string, in, out any) error
	Count(ctx context.Context, gallery, query string) (int, error)
}

type tagCloudState struct {
	Selected       map[string]bool
	CategoriesMode string
	Limit          int
	Colour         string
	Placement      string
	Angle          string
	Font           string
	TextSize       int
	Spread         int
	Gap            int
}

type tagCloudLink struct {
	Label  string
	URL    template.URL
	Active bool
	Colour string
	Title  string
}

type tagCloudTag struct {
	ID            int64
	Name          string
	CategoryName  string
	CategoryColor string
	UsageCount    int
	Tier          int
}

type cloudData struct {
	Categories     []tagCloudLink
	Presets        []tagCloudLink
	Placements     []tagCloudLink
	Colours        []tagCloudLink
	Angles         []tagCloudLink
	Tags           []tagCloudTag
	CategoriesMode string
	Limit          int
	Colour         string
	Placement      string
	Angle          string
	Font           string
	TextSize       int
	Spread         int
	Gap            int
	MatchingCount  int
	ShownCount     int
	Gallery        string
}

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"catColor": func(color string) template.CSS {
			if !categoryColorRe.MatchString(color) {
				color = "#888888"
			}
			return template.CSS("var(--cat-" + strings.ToLower(strings.TrimPrefix(color, "#")) + "," + color + ")")
		},
		"tagSearchURL": func(category, name string) template.URL {
			return template.URL("/?q=" + url.QueryEscape(category+":"+name))
		},
		"plural": func(n int, one, many string) string {
			if n == 1 {
				return one
			}
			return many
		},
	}
}

var tagCloudCoreCategories = []string{"artist", "general", "copyright", "character"}

func coreCategoryNames(cats []monCategory) []string {
	available := make(map[string]bool, len(cats))
	for _, c := range cats {
		available[c.Name] = true
	}
	names := make([]string, 0, len(tagCloudCoreCategories))
	for _, name := range tagCloudCoreCategories {
		if available[name] {
			names = append(names, name)
		}
	}
	return names
}

func tagCloudParams(q url.Values, cats []monCategory) tagCloudState {
	s := tagCloudState{
		Selected: map[string]bool{}, Limit: 100, Colour: "category",
		Placement: "popularity", Angle: "random", Font: "random",
		TextSize: 100, Spread: 70, Gap: 0,
	}
	available := make(map[string]bool, len(cats))
	for _, c := range cats {
		available[c.Name] = true
	}
	raw := q.Get("categories")
	if !q.Has("categories") {
		raw = "core"
	}
	s.CategoriesMode = raw
	switch raw {
	case "core":
		for _, name := range coreCategoryNames(cats) {
			s.Selected[name] = true
		}
	case "all":
		for _, c := range cats {
			s.Selected[c.Name] = true
		}
	default:
		for _, name := range strings.Split(raw, ",") {
			name = strings.TrimSpace(name)
			if available[name] {
				s.Selected[name] = true
			}
		}
	}
	switch {
	case s.sameSelection(coreCategoryNames(cats)):
		s.CategoriesMode = "core"
	case s.allSelected(cats):
		s.CategoriesMode = "all"
	default:
		s.CategoriesMode = s.explicitCategories(cats)
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("limit"))); err == nil {
		s.Limit = max(tagCloudMinTags, min(n, tagCloudMaxTags))
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("spread"))); err == nil {
		s.Spread = max(0, min(n, 100))
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("size"))); err == nil {
		s.TextSize = max(40, min(n, 140))
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("gap"))); err == nil {
		s.Gap = max(0, min(n, 32))
	}
	if q.Get("colour") == "mono" {
		s.Colour = "mono"
	}
	if q.Get("placement") == "random" {
		s.Placement = "random"
	}
	switch q.Get("angle") {
	case "horizontal", "hv25", "hv50":
		s.Angle = q.Get("angle")
	case "random":
		s.Angle = "random"
	}
	switch f := q.Get("font"); f {
	case "ui", "serif", "quill", "hand", "gothic", "greengoth", "ruslan", "random",
		"marck", "impact", "arialblack", "trebuchet", "verdana", "tahoma", "comic", "courier",
		"palatino", "cambria", "constantia", "segoepr", "segoesc", "gabriola",
		"bahnschrift", "candara", "corbel", "segoeui":
		s.Font = f
	}
	return s
}

func (s tagCloudState) explicitCategories(cats []monCategory) string {
	var names []string
	for _, c := range cats {
		if s.Selected[c.Name] {
			names = append(names, c.Name)
		}
	}
	return strings.Join(names, ",")
}

func (s tagCloudState) href(override ...string) template.URL {
	v := url.Values{}
	v.Set("categories", s.CategoriesMode)
	v.Set("limit", strconv.Itoa(s.Limit))
	v.Set("colour", s.Colour)
	v.Set("placement", s.Placement)
	v.Set("angle", s.Angle)
	v.Set("font", s.Font)
	v.Set("size", strconv.Itoa(s.TextSize))
	v.Set("spread", strconv.Itoa(s.Spread))
	v.Set("gap", strconv.Itoa(s.Gap))
	for i := 0; i+1 < len(override); i += 2 {
		v.Set(override[i], override[i+1])
	}
	return template.URL("?" + v.Encode())
}

func (s tagCloudState) sameSelection(names []string) bool {
	if len(s.Selected) != len(names) {
		return false
	}
	for _, name := range names {
		if !s.Selected[name] {
			return false
		}
	}
	return true
}

func (s tagCloudState) allSelected(cats []monCategory) bool {
	if len(cats) == 0 {
		return false
	}
	for _, c := range cats {
		if !s.Selected[c.Name] {
			return false
		}
	}
	return true
}

func tagCloudChoices(q url.Values, cats []monCategory) (tagCloudState, cloudData) {
	state := tagCloudParams(q, cats)
	data := cloudData{
		CategoriesMode: state.CategoriesMode, Limit: state.Limit, Colour: state.Colour,
		Placement: state.Placement, Angle: state.Angle, Font: state.Font,
		TextSize: state.TextSize, Spread: state.Spread, Gap: state.Gap,
	}
	for _, c := range cats {
		next := state
		next.Selected = make(map[string]bool, len(state.Selected)+1)
		for k, v := range state.Selected {
			next.Selected[k] = v
		}
		next.Selected[c.Name] = !next.Selected[c.Name]
		next.CategoriesMode = next.explicitCategories(cats)
		data.Categories = append(data.Categories, tagCloudLink{
			Label: c.Name, URL: next.href(), Active: state.Selected[c.Name], Colour: c.Color,
		})
	}
	presets := []struct{ label, value, title string }{
		{"Core", "core", "General, artist, copyright and character tags"},
		{"All tags", "all", "Every tag category, including meta"},
	}
	for _, p := range presets {
		data.Presets = append(data.Presets, tagCloudLink{
			Label: p.label, URL: state.href("categories", p.value), Active: state.CategoriesMode == p.value, Title: p.title,
		})
	}
	for _, v := range []struct{ label, value, title string }{
		{"Popularity", "popularity", "Most popular tags sit in the centre"},
		{"Random", "random", "Shuffle positions regardless of popularity"},
	} {
		data.Placements = append(data.Placements, tagCloudLink{
			Label: v.label, URL: state.href("placement", v.value), Active: state.Placement == v.value, Title: v.title,
		})
	}
	for _, v := range []struct{ label, value string }{{"Category", "category"}, {"Mono", "mono"}} {
		data.Colours = append(data.Colours, tagCloudLink{
			Label: v.label, URL: state.href("colour", v.value), Active: state.Colour == v.value,
		})
	}
	for _, v := range []struct{ label, value, title string }{
		{"H", "horizontal", "Horizontal"},
		{"HV25", "hv25", "Horizontal + vertical 25%"},
		{"HV50", "hv50", "Horizontal + vertical 50%"},
		{"ANGLE", "random", "Any angle"},
	} {
		data.Angles = append(data.Angles, tagCloudLink{
			Label: v.label, URL: state.href("angle", v.value), Active: state.Angle == v.value, Title: v.title,
		})
	}
	return state, data
}

func cloudTier(usage, low, high int) int {
	if high <= low {
		return 4
	}
	scale := (math.Log1p(float64(usage)) - math.Log1p(float64(low))) /
		(math.Log1p(float64(high)) - math.Log1p(float64(low)))
	tier := 1 + int(math.Round((1-scale)*5))
	if tier < 1 {
		tier = 1
	} else if tier > 6 {
		tier = 6
	}
	return tier
}

func fetchCategories(ctx context.Context, p cloudCaller, gallery string) ([]monCategory, error) {
	var cats []monCategory
	q := url.Values{"gallery": {gallery}}
	if err := p.Call(ctx, "GET", "/categories?"+q.Encode(), nil, &cats); err != nil {
		return nil, err
	}
	return cats, nil
}

func loadTagCloud(ctx context.Context, p cloudCaller, gallery string, cats []monCategory, selected map[string]bool, limit int, visible string) ([]tagCloudTag, int, error) {
	byName := make(map[string]monCategory, len(cats))
	var chosen []monCategory
	for _, c := range cats {
		byName[c.Name] = c
		if selected[c.Name] {
			chosen = append(chosen, c)
		}
	}
	if len(chosen) == 0 {
		return nil, 0, nil
	}
	fetchLimit := limit
	if visible != "" {
		// Hidden-only tags sink out of the total-usage order, so inspect a wider
		// pool before asking the search API how many of each tag's uses remain.
		// ponytail: at most 500 tags per category; widen past this if a library
		// has more than 500 hidden-heavy tags above its visible top 250.
		fetchLimit = min(tagPageSize, max(limit*2, 50))
	}
	pageSize := min(fetchLimit, tagPageSize)
	type candidate struct {
		tag monTag
		cat monCategory
	}
	var all []candidate
	total := 0
	for _, cat := range chosen {
		for page := 1; ; page++ {
			q := url.Values{
				"gallery": {gallery}, "category": {cat.Name}, "sort": {"usage"}, "order": {"desc"},
				"limit": {strconv.Itoa(pageSize)}, "page": {strconv.Itoa(page)},
				"show_zero": {"0"}, "type": {"tag"},
			}
			var answer monTagPage
			if err := p.Call(ctx, "GET", "/tags?"+q.Encode(), nil, &answer); err != nil {
				return nil, 0, err
			}
			if page == 1 {
				total += answer.Total
			}
			for _, t := range answer.Results {
				if t.UsageCount > 0 {
					all = append(all, candidate{tag: t, cat: cat})
				}
			}
			if len(answer.Results) < pageSize || page*pageSize >= answer.Total || page >= (fetchLimit+pageSize-1)/pageSize {
				break
			}
		}
	}
	if visible != "" && len(all) > 0 {
		var wg sync.WaitGroup
		var once sync.Once
		var firstErr error
		sem := make(chan struct{}, 12)
		for i := range all {
			wg.Add(1)
			sem <- struct{}{}
			go func(i int) {
				defer wg.Done()
				defer func() { <-sem }()
				n, err := p.Count(ctx, gallery, all[i].cat.Name+":"+all[i].tag.Name+" "+visible)
				if err != nil {
					once.Do(func() { firstErr = err })
					return
				}
				all[i].tag.UsageCount = n
			}(i)
		}
		wg.Wait()
		if firstErr != nil {
			return nil, 0, firstErr
		}
		kept := all[:0]
		for _, c := range all {
			if c.tag.UsageCount > 0 {
				kept = append(kept, c)
			}
		}
		all = kept
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i].tag, all[j].tag
		if a.UsageCount != b.UsageCount {
			return a.UsageCount > b.UsageCount
		}
		an, bn := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if an != bn {
			return an < bn
		}
		return a.ID < b.ID
	})
	if len(all) > limit {
		all = all[:limit]
	}
	rows := make([]tagCloudTag, len(all))
	for i, c := range all {
		rows[i] = tagCloudTag{
			ID: c.tag.ID, Name: c.tag.Name, CategoryName: c.cat.Name,
			CategoryColor: c.cat.Color, UsageCount: c.tag.UsageCount,
		}
	}
	if len(rows) > 0 {
		low, high := rows[0].UsageCount, rows[0].UsageCount
		for _, t := range rows {
			low = min(low, t.UsageCount)
			high = max(high, t.UsageCount)
		}
		for i := range rows {
			rows[i].Tier = cloudTier(rows[i].UsageCount, low, high)
		}
	}
	return rows, total, nil
}
