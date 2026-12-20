package main

import (
	"math"
	"path/filepath"
	"strconv"

	"github.com/alshafii-mobiles/api/app/modules"
)

var (
	pagesOutputs = filepath.Join(*ARG_OUTPUTS, "v1", "pages")

	pagesGroupsQuery = `
		SELECT b.slug, b.name, m.type, COUNT(m.id)
		FROM brands b
		INNER JOIN models m ON m.brand = b.id
		GROUP BY b.slug, b.name, m.type
	`

	pagesSelectQuery = `
		SELECT 
			m.name, 
			m.slug, 
			COALESCE(i.slug, ''),
			COALESCE((SELECT json_extract(s.value, '$.models') FROM specs s WHERE s.model = m.id AND s.key = 'misc'), '')
		FROM models m
		INNER JOIN brands b ON m.brand = b.id
		LEFT JOIN images i ON m.image = i.id
		WHERE b.slug = ? AND m.type = ?
		ORDER BY m.launch DESC, m.id DESC
		LIMIT ? OFFSET ?
	`
)

type ModelItem struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Image string `json:"image,omitempty"`
	Codes string `json:"codes,omitempty"`
}

type BrandGroup struct {
	Slug  string
	Name  string
	Type  string
	Count int
}

type PageData struct {
	Brand struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
	} `json:"brand"`

	Page struct {
		Current int    `json:"current"`
		Next    int    `json:"next,omitempty"`
		Type    string `json:"type"`
	} `json:"page"`

	Models []ModelItem `json:"models"`
}

func pages(db *modules.SQLITE) (err error) {
	limit := *ARGS_PAGES
	if limit <= 0 {
		limit = 30
	}

	rows, err := db.Query(pagesGroupsQuery)
	if err != nil {
		return err
	}

	defer rows.Close()

	var groups []BrandGroup
	for rows.Next() {
		var g BrandGroup
		if err := rows.Scan(&g.Slug, &g.Name, &g.Type, &g.Count); err != nil {
			return err
		}
		groups = append(groups, g)
	}
	if err = rows.Err(); err != nil {
		return err
	}

	stmt, err := db.Prepare(pagesSelectQuery)
	if err != nil {
		return err
	}

	defer stmt.Close()

	for _, g := range groups {
		totalPages := int(math.Ceil(float64(g.Count) / float64(limit)))

		for page := 1; page <= totalPages; page++ {
			pRows, err := stmt.Query(g.Slug, g.Type, limit, (page-1)*limit)
			if err != nil {
				return err
			}

			var items []ModelItem
			for pRows.Next() {
				var m ModelItem
				if err := pRows.Scan(&m.Name, &m.Slug, &m.Image, &m.Codes); err != nil {
					pRows.Close()
					return err
				}
				items = append(items, m)
			}
			pRows.Close()
			if err := pRows.Err(); err != nil {
				return err
			}

			next := page + 1
			if next > totalPages {
				next = 0
			}

			var data PageData
			data.Brand.Slug = g.Slug
			data.Brand.Name = g.Name
			data.Models = items
			data.Page.Current = page
			data.Page.Next = next
			data.Page.Type = g.Type

			filePath := filepath.Join(pagesOutputs, g.Slug, g.Type, strconv.Itoa(page)+".json")
			if err := modules.JsonWrite(data, filePath); err != nil {
				return err
			}
		}
	}

	return nil
}
