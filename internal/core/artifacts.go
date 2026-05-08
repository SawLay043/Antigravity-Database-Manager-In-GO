package core

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// ArtifactParser extracts human-readable conversation titles from brain artifacts.
type ArtifactParser struct{}

// ExtractTitle attempts to extract a human-readable title from brain artifacts.
func (ap ArtifactParser) ExtractTitle(convUUID string, brainDir string) string {
	targetDir := filepath.Join(brainDir, convUUID)
	
	info, err := os.Stat(targetDir)
	if err != nil || !info.IsDir() {
		return ""
	}

	for _, artifactFile := range TitleArtifactFiles {
		filePath := filepath.Join(targetDir, artifactFile)
		title := ap.readFirstHeading(filePath)
		if title != "" {
			return title
		}
	}

	overviewPath := filepath.Join(targetDir, OverviewSubpath)
	if _, err := os.Stat(overviewPath); err == nil {
		file, err := os.Open(overviewPath)
		if err == nil {
			defer file.Close()
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line != "" && !strings.HasPrefix(line, "#") && len(line) > MinTitleLength {
					title := line
					if len(title) > MaxTitleLength {
						title = title[:MaxTitleLength]
					}
					return title
				}
			}
		}
	}

	return ""
}

func (ap ArtifactParser) readFirstHeading(filePath string) string {
	file, err := os.Open(filePath)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "#") {
			title := strings.TrimSpace(strings.TrimLeft(line, "#"))
			if title != "" {
				if len(title) > MaxTitleLength {
					title = title[:MaxTitleLength]
				}
				return title
			}
		}
	}
	return ""
}

// InferWorkspaceFromBrain heuristically scans brain .md files for file:/// URIs.
func (ap ArtifactParser) InferWorkspaceFromBrain(convUUID string, brainDir string) string {
	targetDir := filepath.Join(brainDir, convUUID)
	info, err := os.Stat(targetDir)
	if err != nil || !info.IsDir() {
		return ""
	}

	var pathPattern *regexp.Regexp
	if runtime.GOOS == "windows" {
		pathPattern = regexp.MustCompile(`file:///([A-Za-z](?:%3A|:)/[^)\s\"'\]>]+)`)
	} else {
		pathPattern = regexp.MustCompile(`file:///([^)\s\"'\]>]+)`)
	}

	pathCounts := make(map[string]int)
	
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".md") || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		
		filePath := filepath.Join(targetDir, entry.Name())
		content, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		// Only scan first 16KB
		limit := len(content)
		if limit > 16384 {
			limit = 16384
		}
		matches := pathPattern.FindAllStringSubmatch(string(content[:limit]), -1)
		for _, match := range matches {
			if len(match) < 2 {
				continue
			}
			raw := match[1]
			raw = strings.ReplaceAll(raw, "%3A", ":")
			raw = strings.ReplaceAll(raw, "%3a", ":")
			raw = strings.ReplaceAll(raw, "%20", " ")
			
			parts := strings.Split(strings.ReplaceAll(raw, "\\", "/"), "/")
			
			depthStart := 3
			if runtime.GOOS == "windows" {
				depthStart = 4
			}
			
			for d := depthStart; d <= len(parts); d++ {
				ws := strings.Join(parts[:d], "/")
				pathCounts[ws]++
			}
		}
	}

	if len(pathCounts) == 0 {
		return ""
	}

	maxCount := 0
	for _, count := range pathCounts {
		if count > maxCount {
			maxCount = count
		}
	}

	var best string
	for ws, count := range pathCounts {
		if count == maxCount {
			if len(ws) > len(best) {
				best = ws
			}
		}
	}

	candidate := filepath.FromSlash(best)
	current := candidate
	for {
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return candidate
}
