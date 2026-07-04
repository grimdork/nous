package templates

import "embed"

//go:embed admin/*.gohtml
//go:embed admin/static/*.css
//go:embed admin/static/*.js
//go:embed themes/core/theme.json
//go:embed themes/core/shared/*.gohtml
//go:embed themes/core/blog/*.gohtml
//go:embed themes/core/post/*.gohtml
//go:embed themes/core/page/*.gohtml
//go:embed themes/core/gallery/*.gohtml
//go:embed themes/core/category/*.gohtml
//go:embed themes/core/*.css
//go:embed themes/neon/theme.json
//go:embed themes/neon/shared/*.gohtml
//go:embed themes/neon/blog/*.gohtml
//go:embed themes/neon/post/*.gohtml
//go:embed themes/neon/page/*.gohtml
//go:embed themes/neon/gallery/*.gohtml
//go:embed themes/neon/category/*.gohtml
//go:embed themes/neon/*.css
//go:embed themes/shared/*.css
var Core embed.FS
