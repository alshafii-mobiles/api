package main

import (
	"path/filepath"

	"github.com/alshafii-mobiles/api/app/modules"
)

var (
	modelsOutputs = filepath.Join(*ARG_OUTPUTS, "v1", "models")

	modelsSelectQuery = `
		SELECT 
			b.slug, b.name,
			m.name, m.slug, m.status, m.type, m.launch,
			COALESCE(i.slug, '')
		FROM models m
		INNER JOIN brands b ON m.brand = b.id
		LEFT JOIN images i ON m.image = i.id
		ORDER BY b.slug
	`
)

type ModelOutput struct {
	Brand struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"brand"`
	Model struct {
		Name   string `json:"name"`
		Slug   string `json:"slug"`
		Status string `json:"status"`
		Type   string `json:"type"`
		Launch int    `json:"launch"`
		Image  string `json:"image,omitempty"`
	} `json:"model"`
}

func models(db *modules.SQLITE) (err error) {
	rows, err := db.Query(modelsSelectQuery)
	if err != nil {
		return err
	}

	defer rows.Close()

	for rows.Next() {
		var out ModelOutput

		if err := rows.Scan(
			&out.Brand.Slug, &out.Brand.Name,
			&out.Model.Name, &out.Model.Slug, &out.Model.Status,
			&out.Model.Type, &out.Model.Launch, &out.Model.Image,
		); err != nil {
			return err
		}

		if out.Brand.Slug == "" || out.Model.Slug == "" {
			continue
		}

		modelPath := filepath.Join(modelsOutputs, out.Brand.Slug, out.Model.Slug+".json")
		if err := modules.JsonWrite(out, modelPath); err != nil {
			return err
		}
	}

	return rows.Err()
}
