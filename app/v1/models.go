package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/alshafii-mobiles/api/app/modules"
)

var modelsOutputs = filepath.Join(*ARG_OUTPUTS, "v1", "models")

var modelSelctQuery = `
	SELECT 
		b.slug,
		b.name, 
		m.name, 
		m.slug, 
		m.status, 
		m.type, 
		m.launch, 
		COALESCE(i.slug, ''),
		COALESCE(
			(SELECT json_group_object(s.key, json(s.value)) FROM specs s WHERE s.model = m.id),
			'{}'
		)
	FROM models m
	INNER JOIN brands b ON m.brand = b.id
	LEFT JOIN images i ON m.image = i.id
	ORDER BY b.slug
`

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

	Specs map[string]any `json:"specs,omitempty"`
}

func models(db *modules.SQLITE) error {
	rows, err := db.Query(modelSelctQuery)
	if err != nil {
		return fmt.Errorf("querying models: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var out ModelOutput
		var specsJSON string

		if err := rows.Scan(
			&out.Brand.Slug, &out.Brand.Name,
			&out.Model.Name, &out.Model.Slug, &out.Model.Status,
			&out.Model.Type, &out.Model.Launch, &out.Model.Image,
			&specsJSON,
		); err != nil {
			return fmt.Errorf("scanning row: %w", err)
		}

		if out.Brand.Slug == "" || out.Model.Slug == "" {
			continue
		}

		if err := json.Unmarshal([]byte(specsJSON), &out.Specs); err != nil {
			return fmt.Errorf("parsing specs for %s: %w", out.Model.Slug, err)
		}

		filePath := filepath.Join(modelsOutputs, out.Brand.Slug, out.Model.Slug+".json")
		if err := modules.JsonWrite(out, filePath); err != nil {
			return fmt.Errorf("writing %s: %w", filePath, err)
		}
	}

	return rows.Err()
}
