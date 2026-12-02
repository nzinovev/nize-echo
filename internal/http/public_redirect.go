package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/text/language"

	"github.com/nzinovev/nize-echo/internal/store/sqlc"
)

const languageCookie = "site_lang"

func preferredLanguage(r *http.Request) string {
	if cookie, err := r.Cookie(languageCookie); err == nil && (cookie.Value == "ru" || cookie.Value == "en") {
		return cookie.Value
	}
	tags, _, _ := language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))
	for _, tag := range tags {
		base, _ := tag.Base()
		if code := base.String(); code == "ru" || code == "en" {
			return code
		}
	}
	return "ru"
}

func redirectToLanguage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Add("Vary", "Cookie")
	w.Header().Add("Vary", "Accept-Language")
	redirectPublic(w, r, pagePath(preferredLanguage(r), "home", ""), http.StatusFound)
}

func rememberLanguage(w http.ResponseWriter, r *http.Request, lang string, secure bool) {
	if cookie, err := r.Cookie(languageCookie); err == nil && cookie.Value == lang {
		return
	}
	w.Header().Set("Cache-Control", "private")
	http.SetCookie(w, &http.Cookie{Name: languageCookie, Value: lang, Path: "/", MaxAge: int((365 * 24 * time.Hour) / time.Second), HttpOnly: true, Secure: secure || r.TLS != nil, SameSite: http.SameSiteLaxMode})
}

func redirectPublic(w http.ResponseWriter, r *http.Request, target string, status int) {
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, status)
}

// Known public Jekyll URLs map to the Russian slugs used during content import.
var jekyllSlugs = map[string]string{
	"Spring-DI-and-IoC":             "spring-di-and-ioc",
	"DBUI-configuration-in-LazyVim": "dbui-configuration-in-lazyvim",
}

func (site publicSite) redirectArticle(w http.ResponseWriter, r *http.Request, lang, slug string) {
	if site.q == nil || slug == "" {
		http.NotFound(w, r)
		return
	}
	target, err := site.q.PublicArticleRedirect(r.Context(), sqlc.PublicArticleRedirectParams{Locale: sqlc.Lang(lang), OldSlug: slug})
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		site.logger.ErrorContext(r.Context(), "resolve legacy article", "path", r.URL.Path, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	path := pagePath(lang, "article", target)
	if r.URL.Path == path {
		http.NotFound(w, r)
		return
	}
	redirectPublic(w, r, path, http.StatusMovedPermanently)
}
