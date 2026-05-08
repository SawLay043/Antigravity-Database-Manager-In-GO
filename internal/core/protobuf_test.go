package core

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestProtobufEncoder_Varint(t *testing.T) {
	pe := ProtobufEncoder{}
	
	cases := []struct {
		val uint64
		exp []byte
	}{
		{0, []byte{0x00}},
		{1, []byte{0x01}},
		{127, []byte{0x7F}},
		{128, []byte{0x80, 0x01}},
		{300, []byte{0xAC, 0x02}},
	}
	
	for _, tc := range cases {
		got := pe.WriteVarint(tc.val)
		if !bytes.Equal(got, tc.exp) {
			t.Errorf("WriteVarint(%d) = %v, want %v", tc.val, got, tc.exp)
		}
		
		val, pos, err := pe.DecodeVarint(got, 0)
		if err != nil {
			t.Errorf("DecodeVarint(%v) error: %v", got, err)
		}
		if val != tc.val {
			t.Errorf("DecodeVarint(%v) = %d, want %d", got, val, tc.val)
		}
		if pos != len(got) {
			t.Errorf("DecodeVarint(%v) pos = %d, want %d", got, pos, len(got))
		}
	}
}

func TestProtobufEncoder_Fields(t *testing.T) {
	pe := ProtobufEncoder{}
	
	// Test WriteStringField
	s := pe.WriteStringField(1, "hello")
	// Field 1, WT 2 -> (1<<3)|2 = 10 (0x0A)
	// Length 5
	// Content "hello"
	exp := append([]byte{0x0A, 0x05}, []byte("hello")...)
	if !bytes.Equal(s, exp) {
		t.Errorf("WriteStringField(1, 'hello') = %v, want %v", s, exp)
	}
	
	// Test WriteVarintField
	v := pe.WriteVarintField(2, 300)
	// Field 2, WT 0 -> (2<<3)|0 = 16 (0x10)
	// Value 300 -> 0xAC 0x02
	expV := []byte{0x10, 0xAC, 0x02}
	if !bytes.Equal(v, expV) {
		t.Errorf("WriteVarintField(2, 300) = %v, want %v", v, expV)
	}
}

func TestProtobufEncoder_WorkspaceFields(t *testing.T) {
	pe := ProtobufEncoder{}
	
	ws := map[string]string{
		"uri_encoded": "file:///h%3A/repo",
		"uri_plain":   "file:///h:/repo",
		"corpus":      "user/repo",
		"git_remote":  "https://github.com/user/repo",
		"branch":      "main",
	}
	
	// Test BuildWorkspaceField9
	f9 := pe.BuildWorkspaceField9(ws)
	// Tag 0x4A (Field 9, WT 2)
	if f9[0] != 0x4A {
		t.Errorf("BuildWorkspaceField9 tag = 0x%X, want 0x4A", f9[0])
	}
	
	// Test BuildWorkspaceField17
	f17 := pe.BuildWorkspaceField17(ws, "session-uuid", 1000)
	// Tag 0x8A 0x01 (Field 17, WT 2)
	if f17[0] != 0x8A || f17[1] != 0x01 {
		t.Errorf("BuildWorkspaceField17 tag = 0x%X 0x%X, want 0x8A 0x01", f17[0], f17[1])
	}
}

func TestProtobufEncoder_StripField(t *testing.T) {
	pe := ProtobufEncoder{}
	
	// Data with fields 1 and 2
	data := append(pe.WriteStringField(1, "f1"), pe.WriteVarintField(2, 100)...)
	data = append(data, pe.WriteStringField(1, "f1-again")...)
	
	// Strip field 1
	stripped := pe.StripField(data, 1)
	exp := pe.WriteVarintField(2, 100)
	if !bytes.Equal(stripped, exp) {
		t.Errorf("StripField(data, 1) = %v, want %v", stripped, exp)
	}
}

func TestProtobufEncoder_BuildTrajectoryEntry(t *testing.T) {
	pe := ProtobufEncoder{}
	
	uuid := "test-uuid"
	title := "Test Title"
	res := pe.BuildTrajectoryEntry(uuid, title, nil, 1000, 2000, nil)
	
	if len(res) == 0 {
		t.Fatal("BuildTrajectoryEntry returned empty result")
	}
	
	// Result should be WT 2, Field 1
	tag, pos, _ := pe.DecodeVarint(res, 0)
	if (tag >> 3) != 1 || (tag & 7) != 2 {
		t.Errorf("expected Field 1 WT 2, got Field %d WT %d", tag>>3, tag&7)
	}
	
	length, pos, _ := pe.DecodeVarint(res, pos)
	if int(length) != len(res[pos:]) {
		t.Errorf("expected length %d, got %d", len(res[pos:]), length)
	}
	
	// Inner content should contain uuid and wrapper
	inner := res[pos:]
	tag, pos, _ = pe.DecodeVarint(inner, 0)
	if (tag >> 3) != 1 {
		t.Errorf("expected Field 1 (UUID), got %d", tag>>3)
	}
	
	// Skip UUID field to check Field 2 (Wrapper)
	pos, _ = pe.SkipField(inner, pos, int(tag&7))
	tag, pos, _ = pe.DecodeVarint(inner, pos)
	if (tag >> 3) != 2 {
		t.Errorf("expected Field 2 (Wrapper), got %d", tag>>3)
	}
	
	// Wrapper should contain Field 1 (Base64 string)
	lenW, pos, _ := pe.DecodeVarint(inner, pos)
	wrapperContent := inner[pos : pos+int(lenW)]
	
	tagW, posW, _ := pe.DecodeVarint(wrapperContent, 0)
	if (tagW >> 3) != 1 {
		t.Errorf("expected Wrapper Field 1 (B64), got %d", tagW>>3)
	}
	
	lenB64, posW, _ := pe.DecodeVarint(wrapperContent, posW)
	b64Str := string(wrapperContent[posW : posW+int(lenB64)])
	
	// Decode B64 to check inner PB
	innerPB, err := base64.StdEncoding.DecodeString(b64Str)
	if err != nil {
		t.Fatalf("failed to decode base64: %v", err)
	}
	
	// innerPB should have Field 1: "Test Title"
	tagI, posI, _ := pe.DecodeVarint(innerPB, 0)
	if (tagI >> 3) != 1 {
		t.Errorf("expected Inner Field 1 (Title), got %d", tagI>>3)
	}
	lenT, posI, _ := pe.DecodeVarint(innerPB, posI)
	titleGot := string(innerPB[posI : posI+int(lenT)])
	if titleGot != title {
		t.Errorf("expected title %s, got %s", title, titleGot)
	}
}
