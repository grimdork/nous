package publisher

import (
	"os"
	"strings"

	"github.com/grimdork/climate/fx"
)

func matchPageTypeFilter(filter, pageType string) bool {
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
		fx.Flogln(os.Stderr, "Error loading navbars for site {}: {}", siteID, err)
		return nil
	}
	var navData []NavbarWithItems
	for _, n := range navbars {
		if !matchPageTypeFilter(n.PageTypeFilter, pageType) {
			continue
		}
		items, err := p.db.ListNavbarItems(n.ID)
		if err != nil {
			fx.Flogln(os.Stderr, "Error loading navbar items for navbar {}: {}", n.ID, err)
			continue
		}
		navData = append(navData, NavbarWithItems{Navbar: n, Items: items})
	}
	return navData
}
