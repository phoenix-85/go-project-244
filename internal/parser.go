package internal

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
)

func ParseFile(fp string) (map[string]any, error) {
	var out map[string]any

	ext := filepath.Ext(fp)
	file, err := os.ReadFile(fp)
	if err != nil {
		return map[string]any{}, err
	}

	switch ext {
	case ".json":
		err := json.Unmarshal(file, &out)
		if err != nil {
			return map[string]any{}, err
		}
		return out, nil
	default:
		return map[string]any{}, errors.New("unknown format: " + ext)
	}
}
