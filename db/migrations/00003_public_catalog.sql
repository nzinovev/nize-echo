-- +goose Up
CREATE TABLE projects (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('product','case','experiment')),
    featured boolean NOT NULL DEFAULT false,
    position integer NOT NULL DEFAULT 0
);

CREATE TABLE project_translations (
    project_id bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    lang lang NOT NULL,
    slug text NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title text NOT NULL,
    excerpt text NOT NULL DEFAULT '',
    body_md text NOT NULL DEFAULT '',
    sections jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(sections) = 'object'),
    published boolean NOT NULL DEFAULT false,
    PRIMARY KEY (project_id, lang),
    UNIQUE (lang, slug)
);

-- Preserve visibility of existing published posts, and let editors withhold a translation.
ALTER TABLE post_translations ADD COLUMN visible boolean NOT NULL DEFAULT true;

CREATE VIEW public_entries AS
    SELECT p.id, 'article'::text AS kind, t.lang, t.slug, t.title, t.excerpt, t.body_md,
           coalesce(nullif(t.seo_title,''),t.title) AS seo_title,
           coalesce(nullif(t.seo_description,''),t.excerpt) AS seo_description,
           '{}'::jsonb AS sections, false AS featured, 0 AS position, p.publish_at
    FROM posts p JOIN post_translations t ON t.post_id=p.id
    WHERE p.status='published' AND p.publish_at<=now() AND t.visible
    UNION ALL
    SELECT p.id, p.kind, t.lang, t.slug, t.title, t.excerpt, t.body_md,
           t.title, t.excerpt, t.sections, p.featured, p.position, NULL::timestamptz
    FROM projects p JOIN project_translations t ON t.project_id=p.id
    WHERE t.published;

-- +goose Down
DROP VIEW public_entries;
ALTER TABLE post_translations DROP COLUMN visible;
DROP TABLE project_translations;
DROP TABLE projects;
