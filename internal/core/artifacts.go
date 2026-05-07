package core

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ArtifactParser handles extraction of titles and workspace info from brain artifacts.
type ArtifactParser struct {
	BrainDir string
}

// ExtractTitle attempts to find a human-readable title for a conversation.
func (p *ArtifactParser) ExtractTitle(convUUID string) string {
	targetDir := filepath.Join(p.BrainDir, convUUID)

	// 1. Check priority markdown files
	for _, filename := range TitleArtifactFiles {
		path := filepath.Join(targetDir, filename)
		if title := p.readFirstHeading(path); title != "" {
			return p.truncateTitle(title)
		}
	}

	// 2. Fallback to overview.txt
	overviewPath := filepath.Join(targetDir, ".system_generated", "logs", "overview.txt")
	if title := p.readFirstMeaningfulLine(overviewPath); title != "" {
		return p.truncateTitle(title)
	}

	return ""
}

func (p *ArtifactParser) readFirstHeading(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "#") {
			return strings.TrimSpace(strings.TrimLeft(line, "#"))
		}
	}
	return ""
}

func (p *ArtifactParser) readFirstMeaningfulLine(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") && len(line) > MinTitleLength {
			return line
		}
	}
	return ""
}

func (p *ArtifactParser) truncateTitle(title string) string {
	if len(title) > MaxTitleLength {
		return title[:MaxTitleLength]
	}
	return title
}

// InferWorkspaceFromBrain heuristically scans brain .md files for file:/// URIs.
func (p *ArtifactParser) InferWorkspaceFromBrain(convUUID string) string {
	targetDir := filepath.Join(p.BrainDir, convUUID)
	
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return ""
	}

	// Regex for file:/// URIs
	re := regexp.MustCompile(`file:///([^)\s"'\]>]+)`)
	
	pathCounts := make(map[string]int)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		content, err := os.ReadFile(filepath.Join(targetDir, entry.Name()))
		if err != nil {
			continue
		}

		// Only scan first 16KB like the Python version
		limit := 16384
		if len(content) > limit {
			content = content[:limit]
		}

		matches := re.FindAllStringSubmatch(string(content), -1)
		for _, match := range matches {
			raw := match[1]
			raw = strings.ReplaceAll(raw, "%3A", ":")
			raw = strings.ReplaceAll(raw, "%3a", ":")
			raw = strings.ReplaceAll(raw, "%20", " ")
			
			// Normalize to forward slashes for cross-platform prefix counting
			normalized := strings.ReplaceAll(raw, "\\", "/")
			parts := strings.Split(normalized, "/")
			
			// Start from root-ish (skip leading empty or drive-only parts if necessary)
			// Python logic: depth_start = 4 if is_windows else 3
			// Let's just build prefixes for all depths and see which is most common
			for d := 1; d <= len(parts); d++ {
				prefix := strings.Join(parts[:d], "/")
				if prefix != "" {
					pathCounts[prefix]++
				}
			}
		}
	}

	if len(pathCounts) == 0 {
		return ""
	}

	// Find most frequent path prefix
	maxCount := 0
	for _, count := range pathCounts {
		if count > maxCount {
			maxCount = count
		}
	}

	var candidates []string
	for path, count := range pathCounts {
		if count == maxCount {
			candidates = append(candidates, path)
		}
	}

	// Pick longest candidate among most frequent
	best := ""
	for _, c := range candidates {
		if len(c) > len(best) {
			best = c
		}
	}

	// Convert back to OS-specific path
	candidate := filepath.FromSlash(best)
	
	// Check for .git roots upwards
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
