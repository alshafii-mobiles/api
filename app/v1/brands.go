package main

import (
	"math"
	"path/filepath"

	"github.com/alshafii-mobiles/api/app/modules"
)

var (
	brandOutputs = filepath.Join(*ARG_OUTPUTS, "v1", "brands.json")

	brandsSelectQuery = `
		SELECT
			b.slug, b.name,
			SUM(CASE WHEN m.type = 'phone' THEN 1 ELSE 0 END) AS phone,
			SUM(CASE WHEN m.type = 'watch' THEN 1 ELSE 0 END) AS watche,
			SUM(CASE WHEN m.type = 'tablet' THEN 1 ELSE 0 END) AS tablet
		FROM brands AS b
		LEFT JOIN models AS m ON m.brand = b.id
		GROUP BY b.id, b.slug, b.name
		ORDER BY COUNT(m.id) DESC
	`
)

type BrandResult struct {
	Brand struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
	} `json:"brand"`
	Models struct {
		Phone  int `json:"phone,omitempty"`
		Watche int `json:"watche,omitempty"`
		Tablet int `json:"tablet,omitempty"`
	} `json:"models"`
	Pages struct {
		Phone  int `json:"phone,omitempty"`
		Watche int `json:"watche,omitempty"`
		Tablet int `json:"tablet,omitempty"`
	} `json:"pages"`
}

func brands(db *modules.SQLITE) error {
	limit := float64(*ARGS_PAGES)
	if limit <= 0 {
		limit = 30.0
	}

	rows, err := db.Query(brandsSelectQuery)
	if err != nil {
		return err
	}
	defer rows.Close()

	var brandsList []BrandResult

	for rows.Next() {
		var b BrandResult

		if err := rows.Scan(
			&b.Brand.Slug,
			&b.Brand.Name,
			&b.Models.Phone,
			&b.Models.Watche,
			&b.Models.Tablet,
		); err != nil {
			return err
		}

		b.Pages.Phone = int(math.Ceil(float64(b.Models.Phone) / limit))
		b.Pages.Watche = int(math.Ceil(float64(b.Models.Watche) / limit))
		b.Pages.Tablet = int(math.Ceil(float64(b.Models.Tablet) / limit))

		brandsList = append(brandsList, b)
	}

	if err = rows.Err(); err != nil {
		return err
	}

	return modules.JsonWrite(brandsList, brandOutputs)
}
