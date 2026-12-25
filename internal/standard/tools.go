package standard

import "regexp"

var toolProgram = regexp.MustCompile(`^tools/([^/]+)/main\.go$`)

type taskConfig struct {
	Tasks map[string]any `yaml:"tasks"`
}

func (r *repository) checkTools() error {
	text, err := r.read(taskFile)
	if text == "" {
		return err
	}

	var config taskConfig

	if err := parseYAML(taskFile, text, &config); err != nil {
		return err
	}

	for _, source := range r.sources {
		program := toolProgram.FindStringSubmatch(source.name)
		if program == nil {
			continue
		}

		if _, isTask := config.Tasks[program[1]]; !isTask {
			r.reportf(source.name, 0,
				"Name this folder after the task of %s that runs it: there is no task `%s`.",
				taskFile, program[1])
		}
	}

	return nil
}
