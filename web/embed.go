// Package web embeds the public templates, localized interface and shipped assets.
package web

import "embed"

// Files contains only the resources used by the public website.
//
//go:embed templates/*.html locales/*.json static/*.css static/*.js static/fonts/*
var Files embed.FS
