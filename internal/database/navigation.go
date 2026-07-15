package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateNavbar(name string, siteID int64, pageTypeFilter string) (*models.Navbar, error) {
	n := &models.Navbar{}
	err := db.QueryRowQ(
		`INSERT INTO navbars (site_id, name, page_type_filter)
		 VALUES (?, ?, ?)
		 RETURNING id, site_id, name, page_type_filter, created_at`,
		siteID, name, pageTypeFilter,
	).Scan(&n.ID, &n.SiteID, &n.Name, &n.PageTypeFilter, &n.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating navbar: %w", err)
	}
	return n, nil
}

func (db *DB) GetNavbar(siteID, id int64) (*models.Navbar, error) {
	n := &models.Navbar{}
	err := db.QueryRowQ(
		`SELECT id, site_id, name, page_type_filter, created_at FROM navbars WHERE id = ? AND site_id = ?`, id, siteID,
	).Scan(&n.ID, &n.SiteID, &n.Name, &n.PageTypeFilter, &n.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting navbar: %w", err)
	}
	return n, nil
}

func (db *DB) ListNavbars(siteID int64) ([]models.Navbar, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, name, page_type_filter, created_at FROM navbars WHERE site_id = ? ORDER BY name`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing navbars: %w", err)
	}
	defer rows.Close()

	var navs []models.Navbar
	for rows.Next() {
		var n models.Navbar
		if err := rows.Scan(&n.ID, &n.SiteID, &n.Name, &n.PageTypeFilter, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning navbar: %w", err)
		}
		navs = append(navs, n)
	}
	return navs, rows.Err()
}

func (db *DB) UpdateNavbar(siteID, id int64, name, pageTypeFilter string) error {
	_, err := db.ExecQ(
		`UPDATE navbars SET name=?, page_type_filter=? WHERE id=? AND site_id=?`,
		name, pageTypeFilter, id, siteID,
	)
	if err != nil {
		return fmt.Errorf("updating navbar: %w", err)
	}
	return nil
}

func (db *DB) DeleteNavbar(siteID, id int64) error {
	if _, err := db.ExecQ(
		"DELETE FROM navbar_items WHERE navbar_id = ? AND navbar_id IN (SELECT id FROM navbars WHERE site_id = ?)",
		id, siteID,
	); err != nil {
		return fmt.Errorf("deleting navbar items: %w", err)
	}
	_, err := db.ExecQ("DELETE FROM navbars WHERE id = ? AND site_id = ?", id, siteID)
	if err != nil {
		return fmt.Errorf("deleting navbar: %w", err)
	}
	return nil
}

func (db *DB) CreateNavbarItem(item *models.NavbarItem) (*models.NavbarItem, error) {
	created := &models.NavbarItem{}
	err := db.QueryRowQ(
		`INSERT INTO navbar_items (navbar_id, parent_id, label, url, page_id, sort_order, target)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 RETURNING id, navbar_id, parent_id, label, url, page_id, sort_order, target, created_at`,
		item.NavbarID, item.ParentID, item.Label, item.URL, item.PageID, item.SortOrder, item.Target,
	).Scan(&created.ID, &created.NavbarID, &created.ParentID, &created.Label, &created.URL,
		&created.PageID, &created.SortOrder, &created.Target, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating navbar item: %w", err)
	}
	return created, nil
}

func (db *DB) ListNavbarItems(navbarID int64) ([]models.NavbarItem, error) {
	rows, err := db.QueryQ(
		`SELECT id, navbar_id, parent_id, label, url, page_id, sort_order, target, created_at
		 FROM navbar_items WHERE navbar_id = ? ORDER BY sort_order, id`, navbarID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing navbar items: %w", err)
	}
	defer rows.Close()

	var items []models.NavbarItem
	for rows.Next() {
		var item models.NavbarItem
		if err := rows.Scan(&item.ID, &item.NavbarID, &item.ParentID, &item.Label, &item.URL,
			&item.PageID, &item.SortOrder, &item.Target, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning navbar item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (db *DB) DeleteNavbarItem(siteID, id int64) error {
	if _, err := db.ExecQ(
		"DELETE FROM navbar_items WHERE parent_id = ? AND navbar_id IN (SELECT id FROM navbars WHERE site_id = ?)",
		id, siteID,
	); err != nil {
		return fmt.Errorf("deleting child navbar items: %w", err)
	}
	_, err := db.ExecQ(
		"DELETE FROM navbar_items WHERE id = ? AND navbar_id IN (SELECT id FROM navbars WHERE site_id = ?)",
		id, siteID,
	)
	if err != nil {
		return fmt.Errorf("deleting navbar item: %w", err)
	}
	return nil
}

func (db *DB) GetNavbarItem(siteID, id int64) (*models.NavbarItem, error) {
	item := &models.NavbarItem{}
	err := db.QueryRowQ(
		`SELECT ni.id, ni.navbar_id, ni.parent_id, ni.label, ni.url, ni.page_id, ni.sort_order, ni.target, ni.created_at
		 FROM navbar_items ni
		 JOIN navbars n ON n.id = ni.navbar_id
		 WHERE ni.id = ? AND n.site_id = ?`, id, siteID,
	).Scan(&item.ID, &item.NavbarID, &item.ParentID, &item.Label, &item.URL,
		&item.PageID, &item.SortOrder, &item.Target, &item.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting navbar item: %w", err)
	}
	return item, nil
}

func (db *DB) UpdateNavbarItem(siteID int64, item *models.NavbarItem) error {
	_, err := db.ExecQ(
		`UPDATE navbar_items SET parent_id=?, label=?, url=?, page_id=?, sort_order=?, target=?
		 WHERE id=? AND navbar_id IN (SELECT id FROM navbars WHERE site_id=?)`,
		item.ParentID, item.Label, item.URL, item.PageID, item.SortOrder, item.Target, item.ID, siteID,
	)
	if err != nil {
		return fmt.Errorf("updating navbar item: %w", err)
	}
	return nil
}

func (db *DB) CreateSidebar(name, content, stype string, siteID, sortOrder int64) (*models.Sidebar, error) {
	s := &models.Sidebar{}
	err := db.QueryRowQ(
		`INSERT INTO sidebars (site_id, name, content, type, sort_order)
		 VALUES (?, ?, ?, ?, ?)
		 RETURNING id, site_id, name, content, type, sort_order, created_at`,
		siteID, name, content, stype, sortOrder,
	).Scan(&s.ID, &s.SiteID, &s.Name, &s.Content, &s.Type, &s.SortOrder, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating sidebar: %w", err)
	}
	return s, nil
}

func (db *DB) ListSidebars(siteID int64) ([]models.Sidebar, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, name, content, type, sort_order, created_at
		 FROM sidebars WHERE site_id = ? ORDER BY sort_order, name`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing sidebars: %w", err)
	}
	defer rows.Close()

	var sidebars []models.Sidebar
	for rows.Next() {
		var s models.Sidebar
		if err := rows.Scan(&s.ID, &s.SiteID, &s.Name, &s.Content, &s.Type, &s.SortOrder, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning sidebar: %w", err)
		}
		sidebars = append(sidebars, s)
	}
	return sidebars, rows.Err()
}

func (db *DB) DeleteSidebar(id int64) error {
	_, err := db.ExecQ("DELETE FROM sidebars WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting sidebar: %w", err)
	}
	return nil
}
