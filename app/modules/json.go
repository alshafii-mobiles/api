package modules

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var (
	JsonEncoderPrefix = "  "
	JsonEscapeHTML    = false
)

func JsonWrite[T any](data T, path string) (err error) {
	err = os.MkdirAll(filepath.Dir(path), 0755)
	if err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}

	defer f.Close()

	encoder := json.NewEncoder(f)
	encoder.SetEscapeHTML(JsonEscapeHTML)
	if JsonEncoderPrefix != "" {
		encoder.SetIndent("", JsonEncoderPrefix)
	}

	return encoder.Encode(data)
}
