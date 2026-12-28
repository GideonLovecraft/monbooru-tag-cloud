// Command tag-cloud-v2 is a Monbooru contract-2 plugin that renders a
// read-only tag cloud as a top-level navigation page.
package main

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"mime"
	"net/http"
	"path"
	"strings"

	monplug "github.com/monbooru/registry/sdk/go"
)

//go:embed templates static
var assets embed.FS

type app struct {
	*monplug.Plugin
	page *template.Template
}

func main() {
	log.SetFlags(0)
	a := &app{Plugin: monplug.New()}
	a.page = template.Must(template.New("tag_cloud.html").Funcs(templateFuncs()).ParseFS(assets, "templates/tag_cloud.html"))
	a.Handle("GET /cloud/{gallery}/", a.cloudPage)
	a.Handle("GET /cloud/{gallery}/static/{asset...}", a.staticAsset)
	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *app) cloudPage(w http.ResponseWriter, r *http.Request) {
	gallery := r.PathValue("gallery")
	cats, err := fetchCategories(r.Context(), a.Plugin, gallery)
	if err != nil {
		http.Error(w, "Could not read tag categories: "+err.Error(), http.StatusBadGateway)
		return
	}
	state, data := tagCloudChoices(r.URL.Query(), cats)
	tags, total, err := loadTagCloud(r.Context(), a.Plugin, gallery, cats, state.Selected, state.Limit, monplug.Visible(r))
	if err != nil {
		http.Error(w, "Could not read tags: "+err.Error(), http.StatusBadGateway)
		return
	}
	data.Tags = tags
	data.MatchingCount = total
	data.ShownCount = len(tags)
	data.Gallery = gallery
	var out bytes.Buffer
	if err := a.page.Execute(&out, data); err != nil {
		log.Printf("render cloud: %v", err)
		http.Error(w, "Could not render tag cloud", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(out.Bytes())
}

func (a *app) staticAsset(w http.ResponseWriter, r *http.Request) {
	name := path.Clean("/" + r.PathValue("asset"))
	name = strings.TrimPrefix(name, "/")
	if name == "" || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	data, err := assets.ReadFile("static/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if kind := mime.TypeByExtension(path.Ext(name)); kind != "" {
		w.Header().Set("Content-Type", kind)
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(data)
}
