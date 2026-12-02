# nize-echo

A bilingual engineering website with Go server-rendered pages, PostgreSQL content and a React admin workspace.

## Run locally

Start PostgreSQL with `docker compose up -d`, then run `make run`. Open `http://localhost:8080/ru/` or `http://localhost:8080/en/`. The server applies migrations at startup. An empty database supports navigation, filters and both language shells.

Project and post detail routes appear as their translations are published. See [the database schema](db/SCHEMA.md) for editorial fields, visibility and scheduling. Set `SITE_URL` to the public origin when deploying. The application serves its own templates, CSS, JavaScript and fonts.

## Verify

Run `make build lint test`. With a local Postgres running, use `TEST_DATABASE_REQUIRED=1 make test` to require database integration coverage. Run `make image` for the production build with the repository's Node and Go versions.

See [AGENTS.md](AGENTS.md) for design provenance and [CLAUDE.md](CLAUDE.md) for engineering conventions.

## Previous article URLs

The Go server redirects `/{lang}/blog/{slug}` and historical slugs recorded in `post_slug_history` to the current address of the published translation. During import, assign these Russian slugs or record them in the slug history:

| Jekyll path | Russian import slug |
| --- | --- |
| `/posts/Spring-DI-and-IoC/` | `spring-di-and-ioc` |
| `/posts/DBUI-configuration-in-LazyVim/` | `dbui-configuration-in-lazyvim` |

If the public hostname changes, configure redirects on the old host during cutover. The redirects on the Go server take effect on requests that reach it.
