package templates

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func LoadTemplates(dir string) ([]Template, error) {

	var templates []Template

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {

		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)

		if ext != ".yaml" && ext != ".yml" {
			return nil
		}

		// #nosec G122 -- ignoring TOCTOU as templates are loaded locally
		data, err := os.ReadFile(filepath.Clean(path))

		if err != nil {
			return err
		}

		var t Template

		err = yaml.Unmarshal(data, &t)

		if err != nil {
			return err
		}

		templates = append(templates, t)

		return nil
	})

	return templates, err
}
