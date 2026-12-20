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
			SUM(CASE WHEN m.type = 'phone' THEN 1 ELSE 0 END) AS phones,
			SUM(CASE WHEN m.type = 'watch' THEN 1 ELSE 0 END) AS watches,
			SUM(CASE WHEN m.type = 'tablet' THEN 1 ELSE 0 END) AS tablets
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
		Phones  int `json:"phones,omitempty"`
		Watches int `json:"watches,omitempty"`
		Tablets int `json:"tablets,omitempty"`
	} `json:"models"`
	Pages struct {
		Phones  int `json:"phones,omitempty"`
		Watches int `json:"watches,omitempty"`
		Tablets int `json:"tablets,omitempty"`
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
			&b.Models.Phones,
			&b.Models.Watches,
			&b.Models.Tablets,
		); err != nil {
			return err
		}

		b.Pages.Phones = int(math.Ceil(float64(b.Models.Phones) / limit))
		b.Pages.Watches = int(math.Ceil(float64(b.Models.Watches) / limit))
		b.Pages.Tablets = int(math.Ceil(float64(b.Models.Tablets) / limit))

		brandsList = append(brandsList, b)
	}

	if err = rows.Err(); err != nil {
		return err
	}

	return modules.JsonWrite(brandsList, brandOutputs)
}
