package main

import (
	"encoding/json"
	"path/filepath"

	"github.com/alshafii-mobiles/api/app/modules"
)

var (
	specsOutputs = filepath.Join(*ARG_OUTPUTS, "v1", "specs")

	specsSelectQuery = `
		SELECT 
			b.slug, m.slug,
			json_group_object(s.key, json(s.value))
		FROM specs s
		INNER JOIN models m ON m.id = s.model
		INNER JOIN brands b ON b.id = m.brand
		GROUP BY s.model
		ORDER BY b.slug
	`
)

func specs(db *modules.SQLITE) (err error) {
	rows, err := db.Query(specsSelectQuery)
	if err != nil {
		return err
	}

	defer rows.Close()

	for rows.Next() {
		var brandSlug, modelSlug, specsJSON string

		if err := rows.Scan(&brandSlug, &modelSlug, &specsJSON); err != nil {
			return err
		}

		if brandSlug == "" || modelSlug == "" {
			continue
		}

		var specsMap map[string]any
		if err := json.Unmarshal([]byte(specsJSON), &specsMap); err != nil {
			return err
		}

		specsPath := filepath.Join(specsOutputs, brandSlug, modelSlug+".json")
		if err := modules.JsonWrite(specsMap, specsPath); err != nil {
			return err
		}
	}

	return rows.Err()
}
