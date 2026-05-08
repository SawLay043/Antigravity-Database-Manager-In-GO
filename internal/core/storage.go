package core

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ReadStorage atomically reads and parses the storage.json file.
func ReadStorage(storagePath string) (map[string]interface{}, error) {
	if _, err := os.Stat(storagePath); os.IsNotExist(err) {
		return make(map[string]interface{}), nil
	}

	file, err := os.Open(storagePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return make(map[string]interface{}), nil // Return empty if corrupt
	}

	return result, nil
}

// WriteStorage writes data to storage.json, creating a backup first.
func WriteStorage(storagePath string, data map[string]interface{}, reason string) (string, error) {
	backupPath := fmt.Sprintf("%s.%s_%d_%s", storagePath, BackupPrefix, time.Now().Unix(), reason)

	if _, err := os.Stat(storagePath); err == nil {
		// Copy file for backup
		input, err := os.ReadFile(storagePath)
		if err == nil {
			os.WriteFile(backupPath, input, 0644)
		}
	}

	output, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(storagePath, output, 0644); err != nil {
		return "", err
	}

	return backupPath, nil
}

// FlattenKeys recursively flattens a nested map into a list of StorageEntry objects.
func FlattenKeys(data map[string]interface{}, prefix string) []StorageEntry {
	var entries []StorageEntry

	// Get keys and sort them for deterministic output
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		val := data[key]
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}

		entry := StorageEntry{Key: fullKey, Value: val}

		switch v := val.(type) {
		case map[string]interface{}:
			entry.ValueType = "object"
			entry.ValuePreview = fmt.Sprintf("{%d keys}", len(v))
			entries = append(entries, entry)
			entries = append(entries, FlattenKeys(v, fullKey)...)
		case []interface{}:
			entry.ValueType = "array"
			entry.ValuePreview = fmt.Sprintf("[%d items]", len(v))
			entries = append(entries, entry)
		case bool:
			entry.ValueType = "bool"
			entry.ValuePreview = strconv.FormatBool(v)
			entries = append(entries, entry)
		case float64:
			entry.ValueType = "number"
			entry.ValuePreview = strconv.FormatFloat(v, 'f', -1, 64)
			entries = append(entries, entry)
		case string:
			entry.ValueType = "string"
			preview := v
			if len(preview) > 60 {
				preview = preview[:57] + "..."
			}
			entry.ValuePreview = preview
			entries = append(entries, entry)
		case nil:
			entry.ValueType = "null"
			entry.ValuePreview = "null"
			entries = append(entries, entry)
		default:
			entry.ValueType = "unknown"
			entry.ValuePreview = fmt.Sprintf("%v", v)
			entries = append(entries, entry)
		}
	}

	return entries
}

// PatchKey updates a nested key by dotted path.
func PatchKey(data map[string]interface{}, jsonPath string, value interface{}) (map[string]interface{}, error) {
	parts := strings.Split(jsonPath, ".")
	if len(parts) == 0 {
		return data, fmt.Errorf("empty path")
	}

	// Coerce string values to their native JSON types when possible (scalars only)
	if s, ok := value.(string); ok {
		var parsed interface{}
		if err := json.Unmarshal([]byte(s), &parsed); err == nil {
			switch parsed.(type) {
			case bool, float64, nil:
				value = parsed
			}
		}
	}

	parent, finalKey, err := resolvePath(data, parts)
	if err != nil {
		return data, err
	}

	parent[finalKey] = value
	return data, nil
}

// DeleteKey removes a nested key by dotted path.
func DeleteKey(data map[string]interface{}, jsonPath string) (map[string]interface{}, error) {
	parts := strings.Split(jsonPath, ".")
	if len(parts) == 0 {
		return data, fmt.Errorf("empty path")
	}

	parent, finalKey, err := resolvePath(data, parts)
	if err != nil {
		return data, err
	}

	delete(parent, finalKey)
	return data, nil
}

func resolvePath(data map[string]interface{}, parts []string) (map[string]interface{}, string, error) {
	current := data
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if next, ok := current[part].(map[string]interface{}); ok {
			current = next
		} else {
			return nil, "", fmt.Errorf("path segment '%s' not found or not an object", part)
		}
	}
	return current, parts[len(parts)-1], nil
}
