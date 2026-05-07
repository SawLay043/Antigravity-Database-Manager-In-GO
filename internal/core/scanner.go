package core

import (
	"os"
	"sort"
	"strings"
)

// DiscoverConversations scans the given directory for .pb files.
// It returns a list of conversation UUIDs (filenames without extension),
// sorted by modification time (newest first).
func DiscoverConversations(convsDir string) ([]string, error) {
	entries, err := os.ReadDir(convsDir)
	if err != nil {
		return nil, err
	}

	type fileInfo struct {
		uuid  string
		mtime int64
	}

	var infos []fileInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".pb") {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			infos = append(infos, fileInfo{
				uuid:  strings.TrimSuffix(name, ".pb"),
				mtime: info.ModTime().Unix(),
			})
		}
	}

	sort.Slice(infos, func(i, j int) bool {
		return infos[i].mtime > infos[j].mtime
	})

	uuids := make([]string, len(infos))
	for i, info := range infos {
		uuids[i] = info.uuid
	}

	return uuids, nil
}
