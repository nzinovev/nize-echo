package http

import (
	"net/http"
	"time"

	"golang.org/x/text/language"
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
	target := pagePath(preferredLanguage(r), "home", "")
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func rememberLanguage(w http.ResponseWriter, r *http.Request, lang string, secure bool) {
	if cookie, err := r.Cookie(languageCookie); err == nil && cookie.Value == lang {
		return
	}
	w.Header().Set("Cache-Control", "private")
	http.SetCookie(w, &http.Cookie{Name: languageCookie, Value: lang, Path: "/", MaxAge: int((365 * 24 * time.Hour) / time.Second), HttpOnly: true, Secure: secure || r.TLS != nil, SameSite: http.SameSiteLaxMode})
}
