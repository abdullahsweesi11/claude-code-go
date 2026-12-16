package skills

import (
	"bufio"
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
	Body        string
}

func LoadSkills() (map[string]Skill, error) {
	skills := make(map[string]Skill, 5)

	entries, err := os.ReadDir(rootDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return skills, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillFolderName := entry.Name()
		skillFolderPath := path.Join(rootDir, skillFolderName)

		files, err := os.ReadDir(skillFolderPath)
		if err != nil {
			return nil, err
		}

		for _, f := range files {
			if !f.IsDir() && strings.ToLower(f.Name()) == "skill.md" {
				frontMatter, body, err := readSkillFile(path.Join(skillFolderPath, f.Name()))
				if err != nil {
					return nil, err
				}

				var curSkill = Skill{Body: body}

				for k, v := range frontMatter {
					switch k {
					case "name":
						curSkill.Name = v
					case "description":
						curSkill.Description = v
					default:
						return nil, fmt.Errorf("Error: Invalid frontmatter key `%s`", k)
					}
				}

				if curSkill.Name == "" || curSkill.Description == "" {
					return nil, fmt.Errorf("Error: Skill `%s` does not have a complete frontmatter", skillFolderName)
				} else if curSkill.Name != skillFolderName {
					return nil, fmt.Errorf("Error: Skill folder name (`%s`) not equal to name in frontmatter (`%s')", skillFolderName, curSkill.Name)
				}

				skills[curSkill.Name] = curSkill
			}

		}
	}

	return skills, nil
}

func readSkillFile(path string) (map[string]string, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	frontMatter := make(map[string]string, 2)
	var body strings.Builder

	inFrontMatter := false
	lineNum := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		if lineNum == 1 {
			if line == "---" {
				inFrontMatter = true
				continue
			}
			return nil, "", errors.New("Error: could not find start of frontmatter")
		}

		if inFrontMatter && line == "---" {
			inFrontMatter = false
			continue
		}

		if inFrontMatter {
			key, value, found := strings.Cut(line, ":")
			if found {
				key, value = strings.TrimSpace(key), strings.TrimSpace(value)
				frontMatter[key] = value
			} else {
				return nil, "", errors.New("Error: Invalid frontmatter line (no colon)")
			}
		} else {
			body.WriteString(line)
			body.WriteString("\n")
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, "", err
	}

	return frontMatter, body.String(), nil
}

func HandleArguments(body string, args []string) string {
	var result string

	re := regexp.MustCompile(`\$(?:ARGUMENTS\[(\d+)\]|(\d+))`)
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
		if idx < 0 || idx > len(args) {
			return ""
		}
		return args[idx]
	})

	result = strings.ReplaceAll(result, "$ARGUMENTS", strings.Join(args, " "))

	return result
}
