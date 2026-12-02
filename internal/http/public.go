package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/nzinovev/nize-echo/internal/render"
	"github.com/nzinovev/nize-echo/internal/store/sqlc"
	"github.com/nzinovev/nize-echo/web"
)

var (
	publicTemplate = template.Must(template.ParseFS(web.Files, "templates/*.html"))
	locales        = readLocales()
	telegramHandle = regexp.MustCompile(`^[A-Za-z0-9_]{5,32}$`)
)

func readLocales() map[string]map[string]string {
	result := map[string]map[string]string{}
	for _, lang := range []string{"ru", "en"} {
		data, err := web.Files.ReadFile("locales/" + lang + ".json")
		if err != nil {
			panic(err)
		}
		var labels map[string]string
		if err = json.Unmarshal(data, &labels); err != nil {
			panic(err)
		}
		result[lang] = labels
	}
	return result
}

type publicSite struct {
	q      *sqlc.Queries
	origin string
	logger *slog.Logger
}

type pageLink struct {
	URL, Text string
	Current   bool
}
type (
	service    struct{ Text, Description string }
	entryCard  struct{ URL, Label, Title, Excerpt, Date, ISODate string }
	publicPage struct {
		Lang, Other, Kind, Title, Lead, Eyebrow                       string
		SEOTitle, Description, Canonical, Alternate, Switch, Original string
		Email, Telegram                                               string
		CustomTitle                                                   bool
		T                                                             map[string]string
		Nav, Filters                                                  []pageLink
		Sections, TOC                                                 []render.Heading
		Projects, Articles                                            []entryCard
		Body                                                          template.HTML
		Services                                                      []service
		Topics                                                        []string
	}
)

var segments = map[string]string{"home": "", "projects": "projects/", "writing": "writing/", "about": "about/", "work": "work/", "product": "products/", "case": "cases/", "experiment": "experiments/", "article": "writing/"}

func pagePath(lang, kind, slug string) string {
	path := "/" + lang + "/" + segments[kind]
	if slug != "" {
		path += slug + "/"
	}
	return path
}

func (site publicSite) register(mux *http.ServeMux) {
	assets, err := fs.Sub(web.Files, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(assets)))
	mux.HandleFunc("GET /{$}", redirectToLanguage)
	for _, suffix := range []string{"", "/{$}"} {
		mux.HandleFunc("GET /posts/{slug}"+suffix, func(w http.ResponseWriter, r *http.Request) {
			site.redirectArticle(w, r, "ru", jekyllSlugs[r.PathValue("slug")])
		})
	}
	for _, lang := range []string{"ru", "en"} {
		for _, kind := range []string{"home", "projects", "writing", "about", "work"} {
			mux.HandleFunc("GET "+pagePath(lang, kind, "")+"{$}", site.handler(lang, kind))
		}
		for _, suffix := range []string{"", "/{$}"} {
			mux.HandleFunc("GET /"+lang+"/blog/{slug}"+suffix, func(w http.ResponseWriter, r *http.Request) { site.redirectArticle(w, r, lang, r.PathValue("slug")) })
			mux.HandleFunc("GET /"+lang+"/blog"+suffix, func(w http.ResponseWriter, r *http.Request) {
				redirectPublic(w, r, pagePath(lang, "writing", ""), http.StatusMovedPermanently)
			})
		}
		for _, kind := range []string{"product", "case", "experiment", "article"} {
			mux.HandleFunc("GET "+pagePath(lang, kind, "")+"{slug}/{$}", site.handler(lang, kind))
		}
	}
}

func (site publicSite) handler(lang, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		p := newPublicPage(lang, kind, slug)
		err := site.populate(r, &p, slug)
		if errors.Is(err, pgx.ErrNoRows) {
			if kind == "article" {
				site.redirectArticle(w, r, lang, slug)
				return
			}
			http.NotFound(w, r)
			return
		}
		var body bytes.Buffer
		if err == nil {
			p.Canonical = site.origin + p.Canonical
			if p.Alternate != "" {
				p.Alternate = site.origin + p.Alternate
			}
			if p.SEOTitle == "" {
				p.SEOTitle = p.Title
			}
			if p.Description == "" {
				p.Description = p.Lead
			}
			if p.Description == "" {
				p.Description = p.Title
			}
			err = publicTemplate.ExecuteTemplate(&body, "page", &p)
		}
		if err != nil {
			site.logger.ErrorContext(r.Context(), "public page", "path", r.URL.Path, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		w.Header().Add("Vary", "Cookie")
		rememberLanguage(w, r, lang, strings.HasPrefix(site.origin, "https://"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body.Bytes())
	}
}

func newPublicPage(lang, kind, slug string) publicPage {
	other := "en"
	if lang == "en" {
		other = "ru"
	}
	t := locales[lang]
	p := publicPage{Lang: lang, Other: other, Kind: kind, T: t, Title: t[kind], Lead: t[kind+"Lead"], Eyebrow: "nize·echo", Canonical: pagePath(lang, kind, slug), Switch: pagePath(other, kind, slug)}
	p.Alternate = p.Switch
	section := kind
	switch kind {
	case "article":
		section = "writing"
	case "case", "product", "experiment":
		section = "projects"
	case "about":
		p.Title = t["author"]
		p.Eyebrow = t["about"]
	}
	for _, key := range []string{"projects", "writing", "about", "work"} {
		p.Nav = append(p.Nav, pageLink{pagePath(lang, key, ""), t[key], section == key})
	}
	p.Topics = []string{"Software Engineering", "Backend & Architecture", "AI & Agentic Engineering", "Technical Leadership", "Product Building"}
	for _, key := range []string{"featured", "latest", "expertise"} {
		p.Sections = append(p.Sections, render.Heading{ID: key, Text: t[key]})
	}
	p.Services = []service{{"Architecture & Backend", t["architecture"]}, {"AI & Automation", t["automation"]}, {"Technical Consulting", t["consulting"]}, {"MVP & Prototyping", t["prototype"]}}
	return p
}

func (site publicSite) populate(r *http.Request, p *publicPage, slug string) error {
	ctx := r.Context()
	var err error
	switch p.Kind {
	case "home":
		if err = site.editorial(ctx, p); err != nil {
			return err
		}
		p.Projects, err = site.list(ctx, p, false, "", true, 2)
		if err == nil {
			p.Articles, err = site.list(ctx, p, true, "", false, 3)
		}
	case "about", "work":
		return site.editorial(ctx, p)
	case "projects", "writing":
		filter := ""
		if p.Kind == "projects" {
			filter = r.URL.Query().Get("type")
			if filter != "product" && filter != "case" && filter != "experiment" {
				filter = ""
			}
			for _, k := range []string{"", "product", "case", "experiment"} {
				label := "all"
				u := p.Canonical
				if k != "" {
					label = strings.TrimSuffix(segments[k], "/")
					u += "?type=" + k
				}
				p.Filters = append(p.Filters, pageLink{u, p.T[label], k == filter})
			}
			if filter != "" {
				p.Switch += "?type=" + filter
			}
			p.Projects, err = site.list(ctx, p, false, filter, false, 0)
		} else {
			p.Articles, err = site.list(ctx, p, true, "", false, 0)
		}
		if err == nil {
			err = site.translationNotice(ctx, p, r.URL.Query())
		}
	default:
		return site.detail(ctx, p, slug)
	}
	return err
}

func (site publicSite) list(ctx context.Context, p *publicPage, writing bool, filter string, featured bool, limit int32) ([]entryCard, error) {
	if site.q == nil {
		return nil, nil
	}
	rows, err := site.q.ListPublicEntries(ctx, sqlc.ListPublicEntriesParams{Locale: sqlc.Lang(p.Lang), Writing: writing, FilterKind: filter, FeaturedOnly: featured, MaxItems: limit})
	if err != nil {
		return nil, err
	}
	cards := make([]entryCard, 0, len(rows))
	for _, r := range rows {
		c := entryCard{URL: pagePath(p.Lang, r.Kind, r.Slug), Label: p.T[r.Kind], Title: r.Title, Excerpt: r.Excerpt}
		if r.PublishAt.Valid {
			date := r.PublishAt.Time.UTC()
			c.ISODate = date.Format("2006-01-02")
			c.Date = c.ISODate
			if p.Lang == "ru" {
				c.Date = date.Format("02.01.2006")
			}
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func (site publicSite) editorial(ctx context.Context, p *publicPage) error {
	if site.q == nil {
		return nil
	}
	row, err := site.q.PublicPage(ctx, sqlc.PublicPageParams{PageKey: p.Kind, Locale: sqlc.Lang(p.Lang)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var fields struct{ Intro, Email, Telegram string }
	if err = json.Unmarshal(row.Fields, &fields); err != nil {
		return fmt.Errorf("decode page fields: %w", err)
	}
	if row.Title != "" {
		p.Title = row.Title
		p.CustomTitle = true
	}
	if fields.Intro != "" {
		p.Lead = fields.Intro
	}
	p.SEOTitle = row.SeoTitle
	p.Description = row.SeoDescription
	if p.Kind == "about" {
		p.Body, _, err = render.Markdown(row.BodyMd)
	}
	if addr, e := mail.ParseAddress(fields.Email); e == nil && addr.Address == fields.Email {
		p.Email = addr.Address
	}
	if h := strings.TrimPrefix(fields.Telegram, "@"); telegramHandle.MatchString(h) {
		p.Telegram = h
	}
	return err
}

func (site publicSite) detail(ctx context.Context, p *publicPage, slug string) error {
	if site.q == nil {
		return pgx.ErrNoRows
	}
	row, err := site.q.PublicEntry(ctx, sqlc.PublicEntryParams{Locale: sqlc.Lang(p.Lang), Kind: p.Kind, Slug: slug})
	if err != nil {
		return err
	}
	p.Title = row.Title
	p.Lead = row.Excerpt
	p.Eyebrow = p.T[p.Kind]
	p.SEOTitle = row.SeoTitle
	p.Description = row.SeoDescription
	source, err := detailMarkdown(p, row)
	if err != nil {
		return err
	}
	p.Body, p.TOC, err = render.Markdown(source)
	if row.OtherSlug != "" {
		p.Switch = pagePath(p.Other, p.Kind, row.OtherSlug)
		p.Alternate = p.Switch
	} else {
		section := "projects"
		if p.Kind == "article" {
			section = "writing"
		}
		query := url.Values{"kind": {p.Kind}, "from": {slug}}
		p.Switch = pagePath(p.Other, section, "") + "?" + query.Encode()
		p.Alternate = ""
	}
	return err
}

// Product and case pages each have their own editorial structure.
func detailMarkdown(p *publicPage, row sqlc.PublicEntryRow) (string, error) {
	var keys []string
	switch p.Kind {
	case "product":
		keys = []string{"need", "workflow", "availability"}
	case "case":
		keys = []string{"context", "decision", "outcome"}
	default:
		return row.BodyMd, nil
	}
	var sections map[string]string
	if err := json.Unmarshal(row.Sections, &sections); err != nil {
		return "", fmt.Errorf("read project sections: %w", err)
	}
	var body strings.Builder
	body.WriteString(row.BodyMd)
	for _, key := range keys {
		if text := strings.TrimSpace(sections[key]); text != "" {
			fmt.Fprintf(&body, "\n\n## %s\n\n%s\n", p.T[key], text)
		}
	}
	return body.String(), nil
}

func (site publicSite) translationNotice(ctx context.Context, p *publicPage, query url.Values) error {
	kind, slug := query.Get("kind"), query.Get("from")
	if site.q == nil || slug == "" {
		return nil
	}
	if p.Kind == "writing" && kind != "article" || p.Kind == "projects" && kind != "product" && kind != "case" && kind != "experiment" {
		return nil
	}
	row, err := site.q.PublicEntry(ctx, sqlc.PublicEntryParams{Locale: sqlc.Lang(p.Other), Kind: kind, Slug: slug})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.OtherSlug == "" {
		p.Original = pagePath(p.Other, kind, slug)
		p.Switch = p.Original
	}
	return nil
}
