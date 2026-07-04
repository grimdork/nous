package publisher

import (
	"log"
	"strings"
)

func matchNavbarType(filter, pageType string) bool {
	if filter == "" {
		return true
	}
	for _, t := range strings.Split(filter, ",") {
		if strings.TrimSpace(t) == pageType {
			return true
		}
	}
	return false
}

func (p *Publisher) loadNavbars(siteID int64, pageType string) []NavbarWithItems {
	navbars, err := p.db.ListNavbars(siteID)
	if err != nil {
		log.Printf("Error loading navbars for site %d: %s", siteID, err)
		return nil
	}
	var navData []NavbarWithItems
	for _, n := range navbars {
		if !matchNavbarType(n.PageTypeFilter, pageType) {
			continue
		}
		items, err := p.db.ListNavbarItems(n.ID)
		if err != nil {
			log.Printf("Error loading navbar items for navbar %d: %s", n.ID, err)
			continue
		}
		navData = append(navData, NavbarWithItems{Navbar: n, Items: items})
	}
	return navData
}
