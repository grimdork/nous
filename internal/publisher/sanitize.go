package publisher

import "github.com/microcosm-cc/bluemonday"

var contentPolicy = bluemonday.UGCPolicy()

func sanitizeHTML(content string) string {
	return contentPolicy.Sanitize(content)
}
