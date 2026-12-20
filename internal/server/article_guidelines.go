package server

import _ "embed"

// defaultArticleGuidelines is the built-in default value for site_article_guidelines.
// The database site_config value overrides it when present.
//
//go:embed article_guidelines_default.md
var defaultArticleGuidelines string
