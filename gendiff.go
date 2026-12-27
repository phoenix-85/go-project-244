package code

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func GenDiff(format, filepath1, filepath2 string) (string, error) {
	var out string

	data1, err := parser(filepath1)
	if err != nil {
		return "", err
	}

	data2, err := parser(filepath2)
	if err != nil {
		return "", err
	}

	fmt.Println(data1, data2)
	return out, nil
}

func parser(fp string) (map[string]any, error) {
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
