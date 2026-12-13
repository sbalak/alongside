package topics

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var worldNameToSlug = map[string]string{
	"the human world":                  "the-human-world",
	"the world of machines":            "the-world-of-machines",
	"the world of stories & history":   "the-world-of-stories-and-history",
	"the world of stories and history": "the-world-of-stories-and-history",
	"the world of numbers":             "the-world-of-numbers",
	"the world around us":              "the-world-around-us",
	"the human society":                "the-human-society",
}

// LoadApprovedFromDir reads all markdown topic files under root and returns
// only those explicitly marked `status: approved`.
func LoadApprovedFromDir(root string) ([]Topic, error) {
	var approved []Topic
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		topic, ok, err := parseTopicMarkdown(path, string(raw))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if ok {
			approved = append(approved, topic)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return approved, nil
}

func parseTopicMarkdown(path, content string) (Topic, bool, error) {
	content = strings.TrimPrefix(content, "\uFEFF")
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return Topic{}, false, fmt.Errorf("missing frontmatter")
	}

	meta := map[string]string{}
	bodyStart := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			bodyStart = i + 1
			break
		}
		k, v, ok := strings.Cut(lines[i], ":")
		if !ok {
			continue
		}
		meta[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	if bodyStart < 0 {
		return Topic{}, false, fmt.Errorf("unterminated frontmatter")
	}

	if !strings.EqualFold(meta["status"], "approved") {
		return Topic{}, false, nil
	}

	ageWindow := meta["age"]
	worldSlug := worldNameToSlug[strings.ToLower(meta["world"])]
	if worldSlug == "" {
		// Fall back to the parent folder name if it is already a canonical slug.
		parent := filepath.Base(filepath.Dir(path))
		worldSlug = parent
	}
	title := meta["title"]
	subject := meta["subject"]
	if ageWindow == "" || worldSlug == "" || title == "" || subject == "" {
		return Topic{}, false, fmt.Errorf("missing required frontmatter fields")
	}

	var summaryParts []string
	var whyReal string
	var whatToNotice string
	for _, line := range lines[bodyStart:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(trimmed, "Why this is real:"); ok {
			whyReal = strings.TrimSpace(rest)
			continue
		}
		if rest, ok := strings.CutPrefix(trimmed, "What to notice together:"); ok {
			whatToNotice = strings.TrimSpace(rest)
			continue
		}
		summaryParts = append(summaryParts, trimmed)
	}
	summary := strings.Join(summaryParts, " ")
	if summary == "" {
		return Topic{}, false, fmt.Errorf("missing summary body")
	}

	slug := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return Topic{
		Slug:          strings.ToLower(slug),
		AgeWindow:     ageWindow,
		LearningWorld: worldSlug,
		Subject:       subject,
		Title:         title,
		Summary:       summary,
		WhyReal:       whyReal,
		WhatToNotice:  whatToNotice,
		IsActive:      true,
	}, true, nil
}
