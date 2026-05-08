package core

import (
	"encoding/base64"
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

// ExtractExistingMetadata parses the raw trajectorySummaries database payload.
func ExtractExistingMetadata(decoded []byte) (map[string]string, map[string][]byte) {
	titles := make(map[string]string)
	innerBlobs := make(map[string][]byte)
	pe := ProtobufEncoder{}
	pos := 0

	for pos < len(decoded) {
		tag, newPos, err := pe.DecodeVarint(decoded, pos)
		if err != nil {
			break
		}
		pos = newPos
		wireType := int(tag & 7)

		if wireType != 2 {
			break
		}

		length, newPos, err := pe.DecodeVarint(decoded, pos)
		if err != nil {
			break
		}
		pos = newPos
		outerEntry := decoded[pos : pos+int(length)]
		pos += int(length)

		ep := 0
		var entry []byte
		t, newEP, err := pe.DecodeVarint(outerEntry, ep)
		if err == nil && (t>>3) == 1 && (t&7) == 2 {
			l, newEP2, err := pe.DecodeVarint(outerEntry, newEP)
			if err == nil && newEP2+int(l) == len(outerEntry) {
				entry = outerEntry[newEP2 : newEP2+int(l)]
			} else {
				entry = outerEntry
			}
		} else {
			entry = outerEntry
		}

		ep = 0
		var uid string
		var infoB64 string
		for ep < len(entry) {
			t, newEP, err := pe.DecodeVarint(entry, ep)
			if err != nil {
				break
			}
			ep = newEP
			fn, wt := int(t>>3), int(t&7)
			if wt == 2 {
				l, newEP, err := pe.DecodeVarint(entry, ep)
				if err != nil {
					break
				}
				ep = newEP
				content := entry[ep : ep+int(l)]
				ep += int(l)
				if fn == 1 {
					uid = string(content)
				} else if fn == 2 {
					sp := 0
					_, newSP, err := pe.DecodeVarint(content, sp)
					if err == nil {
						sl, newSP2, err := pe.DecodeVarint(content, newSP)
						if err == nil {
							infoB64 = string(content[newSP2 : newSP2+int(sl)])
						}
					}
				}
			} else {
				newEP, err = pe.SkipField(entry, ep, wt)
				if err != nil {
					break
				}
				ep = newEP
			}
		}

		if uid != "" && infoB64 != "" {
			rawInner, err := base64.StdEncoding.DecodeString(infoB64)
			if err == nil {
				innerBlobs[uid] = rawInner

				ip := 0
				_, newIP, err := pe.DecodeVarint(rawInner, ip)
				if err == nil {
					il, newIP2, err := pe.DecodeVarint(rawInner, newIP)
					if err == nil {
						title := string(rawInner[newIP2 : newIP2+int(il)])
						if !strings.HasPrefix(title, "Conversation (") && !strings.HasPrefix(title, "Conversation ") {
							titles[uid] = title
						}
					}
				}
			}
		}
	}

	return titles, innerBlobs
}

// ExtractWorkspaceCount counts unique workspaces in inner blobs.
func ExtractWorkspaceCount(innerBlobs map[string][]byte) int {
	uniqueWS := make(map[string]bool)
	pe := ProtobufEncoder{}
	for _, rawInner := range innerBlobs {
		uri := pe.ExtractWorkspaceHint(rawInner)
		if uri != "" {
			uniqueWS[uri] = true
		}
	}
	return len(uniqueWS)
}
