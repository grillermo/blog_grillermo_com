// Package theme is blog.grillermo.com's blogllermo theme, built into the
// binary: theme.yml, templates/ and static/.
package theme

import (
	"embed"
	"io/fs"
)

// A directory pattern leaves out names starting with _ (the templates/_*.html
// partials, static/_astro), so those are named too.
//
//go:embed theme.yml templates templates/_*.html static static/_astro
var files embed.FS

// FS is the theme, for blogllermo.Run and theme.Load.
var FS fs.FS = files
