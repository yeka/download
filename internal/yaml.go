package internal

import (
	"os"

	"github.com/goccy/go-yaml"
)

func LoadYaml(file string, target any) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	return yaml.NewDecoder(f).Decode(target)
}

func SaveYaml(file string, obj any) error {
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := yaml.NewEncoder(f,
		yaml.IndentSequence(true),
		yaml.UseLiteralStyleIfMultiline(true),
	)
	return enc.Encode(obj)
}
