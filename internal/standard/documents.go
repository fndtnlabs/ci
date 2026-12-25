package standard

import (
	"regexp"
	"slices"
	"strings"
)

const (
	doneGate  = "- Finish only when `task ready` passes."
	testFirst = "- A fix starts with a test that fails without it."
)

var badge = regexp.MustCompile(
	`(?:<img [^>]*src="|!\[[^\]]*\]\()https?://[^")]*(?:badge|shield)`,
)

type section struct {
	title string
	line  int
	rules []string
}

func (r *repository) checkInstructions() error {
	text, err := r.read(instructionsFile)
	if text == "" {
		return err
	}

	if !strings.HasPrefix(text, "# "+r.name+"\n") {
		r.reportf(instructionsFile, 1, "Start with the title `# %s`.", r.name)
	}

	sections := sectionsOf(text)

	r.checkSections(instructionsFile, sections, []string{
		"Principles",
		"Commands",
		"Architecture",
		"Conventions",
		"Testing",
		"Workflow",
		"References",
	})
	r.checkFirstRule(sections, "Commands", doneGate)

	if slices.ContainsFunc(r.sources, source.isTest) {
		r.checkFirstRule(sections, "Testing", testFirst)
	}

	return nil
}

func (r *repository) checkReadme() error {
	text, err := r.read(readmeFile)
	if text == "" {
		return err
	}

	if !strings.HasPrefix(text, "<div align=\"center\">\n  <h1>"+r.name+"</h1>\n") {
		r.reportf(readmeFile, 1,
			"Start with `<div align=\"center\">` and, on the next line, `<h1>%s</h1>`.", r.name)
	}

	if match := badge.FindStringIndex(text); match != nil {
		r.reportf(readmeFile, lineAt(text[:match[0]]),
			"Remove the badges: a README says in words what a reader needs.")
	}

	r.checkSections(readmeFile, sectionsOf(text), []string{
		"Getting Started", "Usage", "Options", "Development", "Documentation", "License",
	})

	return nil
}

func (r *repository) checkSections(file string, sections []section, order []string) {
	next := 0

	for _, section := range sections {
		position := slices.Index(order, section.title)
		if position < next {
			r.reportf(file, section.line,
				"Move `%s`: the sections are, in this order, %s.",
				section.title, strings.Join(order, ", "))

			return
		}

		next = position + 1
	}
}

func (r *repository) checkFirstRule(sections []section, title, rule string) {
	i := slices.IndexFunc(sections, func(section section) bool { return section.title == title })
	if i < 0 {
		r.reportf(
			instructionsFile,
			0,
			"Add the section %s, which starts with this rule: %s",
			title,
			rule,
		)

		return
	}

	if len(sections[i].rules) == 0 || sections[i].rules[0] != rule {
		r.reportf(instructionsFile, sections[i].line, "Start %s with this rule: %s", title, rule)
	}
}

func sectionsOf(text string) []section {
	var sections []section

	isCode := false

	for i, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			isCode = !isCode
		}

		if isCode {
			continue
		}

		if title, ok := strings.CutPrefix(line, "## "); ok {
			sections = append(sections, section{title: title, line: i + 1})
		}

		if strings.HasPrefix(line, "- ") && len(sections) > 0 {
			last := &sections[len(sections)-1]
			last.rules = append(last.rules, line)
		}
	}

	return sections
}
