package core

import (
	"bytes"
	"encoding/base64"
	"fmt"
)

// ProtobufEncoder implements a deterministic Protobuf Wire Format encoder and decoder
// specifically for the trajectorySummaries schema.
type ProtobufEncoder struct{}

// WriteVarint encodes a non-negative integer as a Protobuf base-128 varint.
func (pe ProtobufEncoder) WriteVarint(v uint64) []byte {
	if v == 0 {
		return []byte{0x00}
	}
	var res []byte
	for v > 0x7F {
		res = append(res, byte((v&0x7F)|0x80))
		v >>= 7
	}
	res = append(res, byte(v&0x7F))
	return res
}

// WriteStringField encodes a string as a length-delimited Protobuf field.
func (pe ProtobufEncoder) WriteStringField(fieldNum int, value string) []byte {
	b := []byte(value)
	header := pe.WriteVarint(uint64((fieldNum << 3) | 2))
	length := pe.WriteVarint(uint64(len(b)))
	
	res := make([]byte, 0, len(header)+len(length)+len(b))
	res = append(res, header...)
	res = append(res, length...)
	res = append(res, b...)
	return res
}

// WriteBytesField encodes raw bytes as a length-delimited Protobuf field.
func (pe ProtobufEncoder) WriteBytesField(fieldNum int, value []byte) []byte {
	header := pe.WriteVarint(uint64((fieldNum << 3) | 2))
	length := pe.WriteVarint(uint64(len(value)))
	
	res := make([]byte, 0, len(header)+len(length)+len(value))
	res = append(res, header...)
	res = append(res, length...)
	res = append(res, value...)
	return res
}

// WriteVarintField encodes an integer as a Protobuf varint field.
func (pe ProtobufEncoder) WriteVarintField(fieldNum int, value uint64) []byte {
	header := pe.WriteVarint(uint64((fieldNum << 3) | 0))
	val := pe.WriteVarint(value)
	
	res := make([]byte, 0, len(header)+len(val))
	res = append(res, header...)
	res = append(res, val...)
	return res
}

// WriteTimestamp encodes a Protobuf Timestamp message (seconds + nanos).
func (pe ProtobufEncoder) WriteTimestamp(fieldNum int, epochSeconds int64, nanos int) []byte {
	inner := pe.WriteVarintField(1, uint64(epochSeconds))
	if nanos > 0 {
		inner = append(inner, pe.WriteVarintField(2, uint64(nanos))...)
	}
	return pe.WriteBytesField(fieldNum, inner)
}

// BuildWorkspaceField9 constructs the deeply nested Field 9 workspace metadata.
func (pe ProtobufEncoder) BuildWorkspaceField9(ws map[string]string) []byte {
	inner := pe.WriteStringField(1, ws["uri_encoded"])
	
	// secondary_uri mirrors primary_uri
	inner = append(inner, pe.WriteStringField(2, ws["uri_encoded"])...)
	
	if ws["corpus"] != "" || ws["git_remote"] != "" {
		sub3Inner := pe.WriteStringField(1, ws["corpus"])
		sub3Inner = append(sub3Inner, pe.WriteStringField(2, ws["git_remote"])...)
		inner = append(inner, pe.WriteBytesField(3, sub3Inner)...)
	}
	
	if ws["branch"] != "" {
		inner = append(inner, pe.WriteStringField(4, ws["branch"])...)
	}
	
	return pe.WriteBytesField(9, inner)
}

// BuildWorkspaceField17 constructs the deeply nested Field 17 workspace URI parameters.
func (pe ProtobufEncoder) BuildWorkspaceField17(ws map[string]string, sessionUUID string, epochSeconds int64) []byte {
	// Field 1: SessionWorkspace
	sub1Inner := pe.WriteStringField(1, ws["uri_plain"])
	sub1Inner = append(sub1Inner, pe.WriteStringField(2, ws["uri_plain"])...)
	
	if ws["corpus"] != "" || ws["git_remote"] != "" {
		sub3Inner := pe.WriteStringField(1, ws["corpus"])
		sub3Inner = append(sub3Inner, pe.WriteStringField(2, ws["git_remote"])...)
		sub1Inner = append(sub1Inner, pe.WriteBytesField(3, sub3Inner)...)
	}
	
	if ws["branch"] != "" {
		sub1Inner = append(sub1Inner, pe.WriteStringField(4, ws["branch"])...)
	}
	
	// Field 2: Timestamp session_timestamp
	sub2 := pe.WriteVarintField(1, uint64(epochSeconds))
	// original python had nanos=0 by default
	
	inner := pe.WriteBytesField(1, sub1Inner)
	inner = append(inner, pe.WriteBytesField(2, sub2)...)
	inner = append(inner, pe.WriteStringField(3, sessionUUID)...)
	inner = append(inner, pe.WriteStringField(7, ws["uri_encoded"])...)
	
	return pe.WriteBytesField(17, inner)
}

// DecodeVarint decodes a Protobuf varint from raw bytes.
func (pe ProtobufEncoder) DecodeVarint(data []byte, pos int) (uint64, int, error) {
	var res uint64
	var shift uint
	for pos < len(data) {
		b := data[pos]
		res |= uint64(b&0x7F) << shift
		pos++
		if (b & 0x80) == 0 {
			return res, pos, nil
		}
		shift += 7
		if shift >= 64 {
			return 0, pos, fmt.Errorf("varint overflow")
		}
	}
	return 0, pos, fmt.Errorf("unexpected end of varint")
}

// SkipField skips over a Protobuf field value.
func (pe ProtobufEncoder) SkipField(data []byte, pos int, wireType int) (int, error) {
	var err error
	switch wireType {
	case 0: // varint
		_, pos, err = pe.DecodeVarint(data, pos)
	case 1: // 64-bit
		pos += 8
	case 2: // length-delimited
		var length uint64
		length, pos, err = pe.DecodeVarint(data, pos)
		if err == nil {
			pos += int(length)
		}
	case 5: // 32-bit
		pos += 4
	default:
		return pos, fmt.Errorf("unsupported wire type: %d", wireType)
	}
	return pos, err
}

// StripField discards all fields that match the target field number.
func (pe ProtobufEncoder) StripField(data []byte, targetFieldNum int) []byte {
	var res []byte
	pos := 0
	for pos < len(data) {
		start := pos
		tag, newPos, err := pe.DecodeVarint(data, pos)
		if err != nil {
			res = append(res, data[start:]...)
			break
		}
		pos = newPos
		wireType := int(tag & 7)
		fieldNum := int(tag >> 3)
		
		newPos, err = pe.SkipField(data, pos, wireType)
		if err != nil {
			res = append(res, data[start:]...)
			break
		}
		pos = newPos
		
		if fieldNum != targetFieldNum {
			res = append(res, data[start:pos]...)
		}
	}
	return res
}

// HasTimestampFields checks for presence of timestamp fields (3, 7, 10).
func (pe ProtobufEncoder) HasTimestampFields(innerBlob []byte) bool {
	pos := 0
	for pos < len(innerBlob) {
		tag, newPos, err := pe.DecodeVarint(innerBlob, pos)
		if err != nil {
			break
		}
		pos = newPos
		wireType := int(tag & 7)
		fieldNum := int(tag >> 3)
		
		if fieldNum == 3 || fieldNum == 7 || fieldNum == 10 {
			return true
		}
		
		pos, err = pe.SkipField(innerBlob, pos, wireType)
		if err != nil {
			break
		}
	}
	return false
}

// ExtractExistingMetadata parses a concatenated sequence of TrajectorySummary entries.
func (pe ProtobufEncoder) ExtractExistingMetadata(data []byte) (map[string]string, map[string][]byte) {
	titles := make(map[string]string)
	innerBlobs := make(map[string][]byte)
	
	pos := 0
	for pos < len(data) {
		tag, newPos, err := pe.DecodeVarint(data, pos)
		if err != nil {
			break
		}
		pos = newPos
		wireType := int(tag & 7)
		fieldNum := int(tag >> 3)
		
		if fieldNum == 1 && wireType == 2 {
			length, newPos, err := pe.DecodeVarint(data, pos)
			if err != nil {
				break
			}
			pos = newPos
			entryBytes := data[pos : pos+int(length)]
			pos += int(length)
			
			// Parse TrajectorySummaryEntry
			uuid, innerPB := pe.parseSummaryEntry(entryBytes)
			if uuid != "" {
				innerBlobs[uuid] = innerPB
				titles[uuid] = pe.ExtractTitle(innerPB)
			}
		} else {
			pos, err = pe.SkipField(data, pos, wireType)
			if err != nil {
				break
			}
		}
	}
	
	return titles, innerBlobs
}

// parseSummaryEntry extracts UUID and inner PB from a TrajectorySummary entry.
func (pe ProtobufEncoder) parseSummaryEntry(data []byte) (string, []byte) {
	var uuid string
	var innerPB []byte
	
	pos := 0
	for pos < len(data) {
		tag, newPos, err := pe.DecodeVarint(data, pos)
		if err != nil {
			break
		}
		pos = newPos
		wireType := int(tag & 7)
		fieldNum := int(tag >> 3)
		
		if fieldNum == 1 && wireType == 2 {
			length, newPos, err := pe.DecodeVarint(data, pos)
			if err == nil {
				uuid = string(data[newPos : newPos+int(length)])
			}
		} else if fieldNum == 2 && wireType == 2 {
			length, newPos, err := pe.DecodeVarint(data, pos)
			if err == nil {
				wrapperBytes := data[newPos : newPos+int(length)]
				innerPB = pe.parseBase64Wrapper(wrapperBytes)
			}
		}
		
		pos, err = pe.SkipField(data, pos, wireType)
		if err != nil {
			break
		}
	}
	
	return uuid, innerPB
}

// parseBase64Wrapper extracts and decodes the Base64 payload.
func (pe ProtobufEncoder) parseBase64Wrapper(data []byte) []byte {
	pos := 0
	for pos < len(data) {
		tag, newPos, err := pe.DecodeVarint(data, pos)
		if err != nil {
			break
		}
		pos = newPos
		wireType := int(tag & 7)
		fieldNum := int(tag >> 3)
		
		if fieldNum == 1 && wireType == 2 {
			length, newPos, err := pe.DecodeVarint(data, pos)
			if err == nil {
				b64 := string(data[newPos : newPos+int(length)])
				decoded, _ := base64.StdEncoding.DecodeString(b64)
				return decoded
			}
		}
		
		pos, err = pe.SkipField(data, pos, wireType)
		if err != nil {
			break
		}
	}
	return nil
}

// ExtractTitle scans for the title field (Field 1) in a TrajectoryPayload.
func (pe ProtobufEncoder) ExtractTitle(innerBlob []byte) string {
	pos := 0
	for pos < len(innerBlob) {
		tag, newPos, err := pe.DecodeVarint(innerBlob, pos)
		if err != nil {
			break
		}
		pos = newPos
		wireType := int(tag & 7)
		fieldNum := int(tag >> 3)
		
		if fieldNum == 1 && wireType == 2 {
			length, newPos, err := pe.DecodeVarint(innerBlob, pos)
			if err == nil {
				return string(innerBlob[newPos : newPos+int(length)])
			}
		}
		
		pos, err = pe.SkipField(innerBlob, pos, wireType)
		if err != nil {
			break
		}
	}
	return ""
}

// ExtractWorkspaceHint scans for file:/// URIs in length-delimited fields.
func (pe ProtobufEncoder) ExtractWorkspaceHint(innerBlob []byte) string {
	pos := 0
	for pos < len(innerBlob) {
		tag, newPos, err := pe.DecodeVarint(innerBlob, pos)
		if err != nil {
			break
		}
		pos = newPos
		wireType := int(tag & 7)
		fieldNum := int(tag >> 3)
		
		if wireType == 2 {
			length, newPos, err := pe.DecodeVarint(innerBlob, pos)
			if err != nil {
				break
			}
			pos = newPos
			content := innerBlob[pos : pos+int(length)]
			pos += int(length)
			
			if fieldNum > 1 {
				text := string(content)
				if bytes.Contains(content, []byte("file:///")) {
					return text
				}
			}
		} else {
			pos, err = pe.SkipField(innerBlob, pos, wireType)
			if err != nil {
				break
			}
		}
	}
	return ""
}

// BuildTrajectoryEntry generates a complete trajectorySummaries entry.
func (pe ProtobufEncoder) BuildTrajectoryEntry(
	convUUID string,
	title string,
	workspace map[string]string,
	createEpoch int64,
	modifyEpoch int64,
	existingInnerData []byte,
) []byte {
	var innerPB []byte

	if len(existingInnerData) > 0 {
		innerPB = pe.StripField(existingInnerData, 1)
		innerPB = append(pe.WriteStringField(1, title), innerPB...)

		if workspace != nil {
			innerPB = pe.StripField(innerPB, 9)
			innerPB = pe.StripField(innerPB, 17)
			innerPB = append(innerPB, pe.BuildWorkspaceField9(workspace)...)
			innerPB = append(innerPB, pe.BuildWorkspaceField17(workspace, convUUID, modifyEpoch)...)
		}

		if !pe.HasTimestampFields(existingInnerData) {
			innerPB = append(innerPB, pe.WriteTimestamp(3, createEpoch, 0)...)
			innerPB = append(innerPB, pe.WriteTimestamp(7, modifyEpoch, 0)...)
			innerPB = append(innerPB, pe.WriteTimestamp(10, modifyEpoch, 0)...)
		}
	} else {
		innerPB = pe.WriteStringField(1, title)
		innerPB = append(innerPB, pe.WriteVarintField(2, 1)...) // step_count
		innerPB = append(innerPB, pe.WriteTimestamp(3, createEpoch, 0)...)
		innerPB = append(innerPB, pe.WriteStringField(4, convUUID)...)
		innerPB = append(innerPB, pe.WriteVarintField(5, 1)...) // Status: ACTIVE
		innerPB = append(innerPB, pe.WriteTimestamp(7, modifyEpoch, 0)...)
		if workspace != nil {
			innerPB = append(innerPB, pe.BuildWorkspaceField9(workspace)...)
		}
		innerPB = append(innerPB, pe.WriteTimestamp(10, modifyEpoch, 0)...)
		if workspace != nil {
			innerPB = append(innerPB, pe.BuildWorkspaceField17(workspace, convUUID, modifyEpoch)...)
		}
	}

	innerB64 := base64.StdEncoding.EncodeToString(innerPB)
	wrapper := pe.WriteStringField(1, innerB64)
	entry := pe.WriteStringField(1, convUUID)
	entry = append(entry, pe.WriteBytesField(2, wrapper)...)
	
	return pe.WriteBytesField(1, entry)
}
