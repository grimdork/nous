package publisher

import (
	"html/template"
	"log"
	"strings"
)

func matchFooterType(typeFilter, pageType string) bool {
	if typeFilter == "" {
		return true
	}
	for _, t := range strings.Split(typeFilter, ",") {
		if strings.TrimSpace(t) == pageType {
			return true
		}
	}
	return false
}

func (p *Publisher) loadFooter(siteID int64) (template.HTML, string) {
	settings, err := p.db.GetAllSettings(siteID)
	if err != nil {
		log.Printf("Error loading settings for site %d footer: %s", siteID, err)
	}
	footerHTML := ""
	typeFilter := ""
	for k, v := range settings {
		switch k {
		case "site_footer":
			footerHTML = v
		case "footer_page_types":
			typeFilter = v
		}
	}
	return template.HTML(footerHTML), typeFilter
}
