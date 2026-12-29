package code

import (
	"code/internal"
)

func GenDiff(format, filepath1, filepath2 string) (string, error) {
	data1, err := internal.ParseFile(filepath1)
	if err != nil {
		return "", err
	}

	data2, err := internal.ParseFile(filepath2)
	if err != nil {
		return "", err
	}

	diff := internal.Differ(data1, data2)
	out := internal.Formatter(diff, format)

	return out, nil
}
