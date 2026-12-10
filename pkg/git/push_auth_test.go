package git

import "testing"

func TestGetGitPushAuth(t *testing.T) {
	t.Run("uses GITHUB_PR_TOKEN when set", func(t *testing.T) {
		t.Setenv("GITHUB_TOKEN", "default-token")
		t.Setenv("GITHUB_PR_TOKEN", "pr-token")
		auth := GetGitPushAuth()
		if auth == nil || auth.Password != "pr-token" {
			t.Fatalf("expected pr-token, got %+v", auth)
		}
	})

	t.Run("falls back to GITHUB_TOKEN", func(t *testing.T) {
		t.Setenv("GITHUB_TOKEN", "default-token")
		t.Setenv("GITHUB_PR_TOKEN", "")
		auth := GetGitPushAuth()
		if auth == nil || auth.Password != "default-token" {
			t.Fatalf("expected default-token, got %+v", auth)
		}
	})

	t.Run("nil when no token is set", func(t *testing.T) {
		t.Setenv("GITHUB_TOKEN", "")
		t.Setenv("GITHUB_PR_TOKEN", "")
		if auth := GetGitPushAuth(); auth != nil {
			t.Fatalf("expected nil, got %+v", auth)
		}
	})
}
