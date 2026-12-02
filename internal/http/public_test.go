package http

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nzinovev/nize-echo/internal/store"
	"github.com/nzinovev/nize-echo/internal/store/sqlc"
	"github.com/nzinovev/nize-echo/internal/store/storetest"
)

func TestPublicShell(t *testing.T) {
	h := New(Options{})
	for _, lang := range []string{"ru", "en"} {
		for _, section := range []string{"", "projects/", "writing/", "about/", "work/"} {
			path := "/" + lang + "/" + section
			res := serve(t, h, http.MethodGet, path, nil)
			if res.Code != 200 || !strings.Contains(res.Body.String(), `<html lang="`+lang+`">`) || !strings.Contains(res.Body.String(), `rel="canonical" href="`+path+`"`) {
				t.Errorf("%s: incomplete response (%d)", path, res.Code)
			}
		}
	}
}

func TestPublishedContent(t *testing.T) {
	pool := storetest.New(t)
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := store.Migrate(ctx, pool, logger); err != nil {
		t.Fatal(err)
	}
	_, err := pool.Exec(ctx, `
 INSERT INTO posts(status,publish_at) VALUES ('published',now()),('draft',NULL),('published',now()+interval '1 day');
 INSERT INTO post_translations(post_id,lang,slug,title,body_md) VALUES
 (1,'ru','tekst','Published note','## Section'),(2,'ru','draft','Invisible draft',''),(3,'ru','later','Invisible schedule','');
 INSERT INTO projects(kind,featured) VALUES ('product',true),('case',false);
 INSERT INTO project_translations(project_id,lang,slug,title,published) VALUES
 (1,'ru','produkt','Public product',true),(1,'en','tool','Public tool',true),
 (2,'ru','razbor','Public case',true),(2,'en','case','Hidden translation',false);
 UPDATE project_translations SET sections='{"need":"Workflow fixture"}' WHERE project_id=1;
 `)
	if err != nil {
		t.Fatal(err)
	}
	h := New(Options{Queries: sqlc.New(pool), SiteURL: "https://site.example"})
	check := func(path string, status int, contains, excludes []string) {
		t.Helper()
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if res.Code != status {
			t.Errorf("%s: status %d, want %d", path, res.Code, status)
		}
		for _, needle := range contains {
			if !strings.Contains(res.Body.String(), needle) {
				t.Errorf("%s: missing %q", path, needle)
			}
		}
		for _, needle := range excludes {
			if strings.Contains(res.Body.String(), needle) {
				t.Errorf("%s: unexpected %q", path, needle)
			}
		}
	}
	check("/ru/", 200, []string{"Public product", "Published note"}, []string{"Public case", "Invisible"})
	check("/en/projects/?type=case", 200, []string{"No projects"}, []string{"Public tool", "Hidden translation"})
	check("/en/products/tool/", 200, []string{"User need", "Workflow fixture", `hreflang="ru" href="https://site.example/ru/products/produkt/"`}, nil)
	check("/ru/writing/tekst/", 200, []string{`href="#part-1"`, `id="part-1"`, "/en/writing/?from=tekst&amp;kind=article"}, []string{`rel="alternate" hreflang="en"`})
	check("/en/writing/?kind=article&from=tekst", 200, []string{"only in Russian", `href="/ru/writing/tekst/"`}, nil)
	check("/en/cases/case/", 404, nil, []string{"Hidden translation"})
	check("/ru/writing/later/", 404, nil, nil)
}
