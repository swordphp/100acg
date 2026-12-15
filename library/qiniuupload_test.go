package library

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

// TestGetUpTokenForScopedPolicy 校验音频直传票据包含前缀、大小与仅新增限制。
func TestGetUpTokenForScopedPolicy(t *testing.T) {
	old := *QiNiuUploader
	defer func() { *QiNiuUploader = old }()

	QiNiuUploader.ak = "test-ak"
	QiNiuUploader.sk = "test-sk"
	QiNiuUploader.bucket = "test-bucket"

	token := QiNiuUploader.GetUpTokenFor("works/audio/", 50<<20)
	parts := strings.Split(token, ":")
	if len(parts) != 3 {
		t.Fatalf("token format invalid: %q", token)
	}
	if parts[0] != "test-ak" {
		t.Fatalf("access key = %q, want test-ak", parts[0])
	}
	raw, err := base64.URLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatalf("decode policy: %v", err)
	}
	var policy struct {
		Scope           string `json:"scope"`
		Deadline        int64  `json:"deadline"`
		InsertOnly      int    `json:"insertOnly"`
		FsizeLimit      int64  `json:"fsizeLimit"`
		IsPrefixalScope int    `json:"isPrefixalScope"`
	}
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatalf("parse policy: %v", err)
	}
	if policy.Scope != "test-bucket:works/audio/" {
		t.Fatalf("scope = %q", policy.Scope)
	}
	if policy.InsertOnly != 1 {
		t.Fatalf("insertOnly = %d, want 1", policy.InsertOnly)
	}
	if policy.IsPrefixalScope != 1 {
		t.Fatalf("isPrefixalScope = %d, want 1", policy.IsPrefixalScope)
	}
	if policy.FsizeLimit != 50<<20 {
		t.Fatalf("fsizeLimit = %d, want %d", policy.FsizeLimit, 50<<20)
	}
	if policy.Deadline == 0 {
		t.Fatalf("deadline is empty")
	}
}
