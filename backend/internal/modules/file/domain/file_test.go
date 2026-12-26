package domain

import (
	"testing"
	"time"
)

func TestFileLifecycleTransitions(t *testing.T) {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	pending := File{ID: "file-1", Bucket: Private, State: Pending, ConfirmationDeadline: now.Add(time.Hour)}

	if !pending.CanUpload(now) || !pending.CanRenew(now) {
		t.Fatal("pending file before its deadline should accept upload and renewal")
	}
	ready, err := pending.Confirm("audio/mpeg", 123, now)
	if err != nil {
		t.Fatalf("confirm pending file: %v", err)
	}
	if !ready.CanRead(Private) || ready.CanRead(Public) {
		t.Fatal("confirmed private file should only be readable from the private bucket")
	}
	if _, err := ready.Confirm("audio/mpeg", 123, now); err == nil {
		t.Fatal("ready file should reject a second transition")
	}
}

func TestFileCannotTransitionAfterDeadline(t *testing.T) {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	pending := File{ID: "file-1", Bucket: Public, State: Pending, ConfirmationDeadline: now}

	if pending.CanUpload(now) {
		t.Fatal("file should be ineligible at its deadline")
	}
	if _, err := pending.Confirm("text/plain", 1, now); err == nil {
		t.Fatal("expired file should reject confirmation")
	}
}

func TestValidateUploadPolicy(t *testing.T) {
	valid := []string{"text/plain", "image/png"}
	if err := ValidateUploadPolicy(Public, "folder/音.mp3", "音.mp3", valid); err != nil {
		t.Fatalf("valid upload policy rejected: %v", err)
	}
	for _, key := range []string{"", "/absolute", "../outside", "a//b", `a\\b`} {
		if err := ValidateUploadPolicy(Public, key, "x", []string{"text/plain"}); err == nil {
			t.Errorf("invalid key %q accepted", key)
		}
	}
}
