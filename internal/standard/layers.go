package standard

import (
	"slices"
	"strings"
)

const internalFolder = "internal"

type lintConfig struct {
	Linters linters `yaml:"linters"`
}

type linters struct {
	Settings settings `yaml:"settings"`
}

type settings struct {
	Depguard depguard `yaml:"depguard"`
}

type depguard struct {
	Rules map[string]importRule `yaml:"rules"`
}

type importRule struct {
	Files []string       `yaml:"files"`
	Deny  []deniedImport `yaml:"deny"`
}

type deniedImport struct {
	Package string `yaml:"pkg"`
}

func (r *repository) checkLayers() error {
	layers := r.layers()
	if len(layers) <= 1 {
		return nil
	}

	text, err := r.read(localLintFile)
	if text == "" {
		return err
	}

	var config lintConfig

	if err := parseYAML(localLintFile, text, &config); err != nil {
		return err
	}

	denied := r.module.Module.Mod.Path + "/" + internalFolder

	for _, layer := range layers {
		rule := config.Linters.Settings.Depguard.Rules[layer]

		if !slices.Contains(rule.Deny, deniedImport{Package: denied}) ||
			!slices.Contains(rule.Files, "**/internal/"+layer+"/**") {
			r.reportf(localLintFile, 0, "Add a depguard rule `%s` for the files "+
				"`**/internal/%s/**` that denies `%s` and allows the folder and what it may import.",
				layer, layer, denied)
		}
	}

	return nil
}

func (r *repository) layers() []string {
	var layers []string

	for _, source := range r.sources {
		inside, ok := strings.CutPrefix(source.name, internalFolder+"/")
		if !ok || source.isTest() {
			continue
		}

		if layer, _, nested := strings.Cut(inside, "/"); nested {
			layers = append(layers, layer)
		}
	}

	return slices.Compact(layers)
}
