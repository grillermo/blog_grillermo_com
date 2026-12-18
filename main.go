// Command blog serves blog.grillermo.com with blogllermo: posts in SQLite,
// drawn by the theme in theme/, editable in place by the signed-in admin.
//
//	blog serve [-dev]    run the site (the default)
//
// The posts came from the Astro site through cmd/import-astro.
package main

import (
	"bloggrillermo/theme"

	"github.com/grillermo/blogllermo"
)

func main() { blogllermo.Run(blogllermo.Site{Theme: theme.FS}) }
