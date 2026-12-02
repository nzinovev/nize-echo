-- name: ListPublicEntries :many
SELECT kind, slug, title, excerpt, publish_at FROM public_entries
WHERE lang = sqlc.arg(locale)
  AND (kind = 'article') = sqlc.arg(writing)::boolean
  AND (sqlc.arg(filter_kind)::text = '' OR kind = sqlc.arg(filter_kind))
  AND (NOT sqlc.arg(featured_only)::boolean OR featured)
ORDER BY position, publish_at DESC NULLS LAST, id DESC
LIMIT NULLIF(sqlc.arg(max_items)::int, 0);

-- name: PublicEntry :one
SELECT e.kind, e.slug, e.title, e.excerpt, e.body_md, e.sections, e.seo_title, e.seo_description,
       coalesce(other.slug,'')::text AS other_slug
FROM public_entries e LEFT JOIN public_entries other
  ON other.id=e.id AND other.kind=e.kind AND other.lang<>e.lang
WHERE e.lang=sqlc.arg(locale) AND e.kind=sqlc.arg(kind) AND e.slug=sqlc.arg(slug);

-- name: PublicPage :one
SELECT t.title, t.body_md, t.fields, coalesce(t.seo_title,'') AS seo_title,
       coalesce(t.seo_description,'') AS seo_description
FROM page_translations t JOIN pages p ON p.id=t.page_id
WHERE p.key=sqlc.arg(page_key) AND t.lang=sqlc.arg(locale);

-- name: PublicArticleRedirect :one
SELECT e.slug FROM public_entries e
WHERE e.kind = 'article' AND e.lang = sqlc.arg(locale)
  AND (e.slug = sqlc.arg(old_slug) OR e.id = (
    SELECT h.post_id FROM post_slug_history h
    WHERE h.lang = e.lang AND h.slug = sqlc.arg(old_slug)
  ))
ORDER BY (e.slug = sqlc.arg(old_slug)) DESC
LIMIT 1;
