package skills

import (
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var rootDir = ".claude/skills/"

type Skill struct {
	Name        string
	Description string
	Context     string
	Body        string
}

var loadedSkills map[string]Skill

func GetLoadedSkills() map[string]Skill {
	return loadedSkills
}

func LoadSkills() error {
	skills := make(map[string]Skill, 5)

	entries, err := os.ReadDir(rootDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skill, ok, err := loadSkillFromDir(entry.Name())
		if err != nil {
			return err
		}
		if ok {
			skills[skill.Name] = skill
		}
	}

	loadedSkills = skills
	return nil
}

func loadSkillFromDir(folderName string) (Skill, bool, error) {
	folderPath := path.Join(rootDir, folderName)
	files, err := os.ReadDir(folderPath)
	if err != nil {
		return Skill{}, false, err
	}

	for _, f := range files {
		if f.IsDir() || !strings.EqualFold(f.Name(), "skill.md") {
			continue
		}

		frontMatter, body, err := readSkillFile(path.Join(folderPath, f.Name()))
		if err != nil {
			return Skill{}, false, err
		}

		skill := Skill{}
		for k, v := range frontMatter {
			switch k {
			case "name":
				skill.Name = v
			case "description":
				skill.Description = v
			case "context":
				skill.Context = v
			default:
				return Skill{}, false, fmt.Errorf("invalid frontmatter key `%s`", k)
			}
		}

		if skill.Name == "" || skill.Description == "" {
			return Skill{}, false, fmt.Errorf("skill `%s` does not have a complete frontmatter", folderName)
		}
		if skill.Name != folderName {
			return Skill{}, false, fmt.Errorf("skill folder name (`%s`) not equal to name in frontmatter (`%s`)", folderName, skill.Name)
		}

		// add location info to skill body
		body = addPathInfo(body, skill.Name, folderName)
		skill.Body = body

		return skill, true, nil
	}

	return Skill{}, false, nil
}

func readSkillFile(filePath string) (map[string]string, string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, "", err
	}
	content := strings.ReplaceAll(string(raw), "\r\n", "\n")

	firstLine, rest, hasRest := strings.Cut(content, "\n")
	if strings.TrimSpace(firstLine) != "---" {
		return nil, "", errors.New("could not find start of frontmatter")
	}
	if !hasRest {
		return nil, "", errors.New("could not find end of frontmatter")
	}

	frontMatter := make(map[string]string, 2)
	for rest != "" {
		line, next, hasMore := strings.Cut(rest, "\n")
		rest = next

		trimmed := strings.TrimSpace(line)
		if trimmed == "---" {
			return frontMatter, rest, nil
		}

		key, value, found := strings.Cut(trimmed, ":")
		if !found {
			return nil, "", errors.New("invalid frontmatter line (no colon)")
		}
		frontMatter[strings.TrimSpace(key)] = strings.TrimSpace(value)

		if !hasMore {
			break
		}
	}

	return nil, "", errors.New("could not find end of frontmatter")
}

func addPathInfo(body, skillName, folderName string) string {
	prefix := fmt.Sprintf(`
		Skill: %s (located at .claude/skills/%s)\n
		Paths in the instructions below are relative to that folder.\n\n
	`, skillName, folderName)

	return prefix + body
}

var re = regexp.MustCompile(`\$(?:ARGUMENTS\[(\d+)\]|(\d+))`)

func HandleArguments(body string, args []string) string {
	var result string

	result = re.ReplaceAllStringFunc(body, func(match string) string {
		sub := re.FindStringSubmatch(match)
		idxStr := sub[1]
		if idxStr == "" {
			idxStr = sub[2]
		}

		idx, err := strconv.Atoi(idxStr)
		if err != nil {
			return match
		}
		if idx < 0 || idx >= len(args) {
			return ""
		}
		return args[idx]
	})

	result = strings.ReplaceAll(result, "$ARGUMENTS", strings.Join(args, " "))

	return result
}

func FormatSystemPrompt(loaded map[string]Skill) string {
	if len(loaded) == 0 {
		return ""
	}

	var skillsSystemPrompt strings.Builder
	skillsSystemPrompt.WriteString("You have access to the following skills:\n\n")
	for _, s := range loaded {
		fmt.Fprintf(&skillsSystemPrompt, "- %s: %s.\n", s.Name, s.Description)
	}
	skillsSystemPrompt.WriteString(`
		If a skill matches the user's request, 
		call the Skill tool with its name and follow the instructions it returns.
	`)

	return skillsSystemPrompt.String()
}

func ExpandPrompt(loaded map[string]Skill, prompt string) []string {
	var result = make([]string, 0, len(loaded))

	requestedSkills := make([]Skill, 0, 10)
	skillArgs := make([]string, 0, 10)
	expanding := true

	for _, item := range strings.Fields(prompt) {
		if expanding && len(item) > 1 && item[0] == '/' {
			name := item[1:]
			if s, ok := loaded[name]; ok {
				requestedSkills = append(requestedSkills, s)
				continue
			}
		}
		skillArgs = append(skillArgs, item)
		expanding = false
	}

	for _, s := range requestedSkills {
		result = append(result, HandleArguments(s.Body, skillArgs))
	}

	return result
}
