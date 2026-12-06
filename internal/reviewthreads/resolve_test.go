package reviewthreads

import "testing"

func TestValidateGraphQLThreadID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"valid minimal", "PRRT_abc123", false},
		{"valid with dash underscore", "PRRT_a-B_c-123", false},
		{"valid max chars", "PRRT_AZaz09_-", false},
		{"empty", "", true},
		{"missing prefix", "abc123", true},
		{"lowercase prefix", "prrt_abc", true},
		{"injection attempt", "PRRT_abc; rm -rf", true},
		{"slash injection", "PRRT_abc/def", true},
		{"space injection", "PRRT_abc 123", true},
		{"unicode", "PRRT_αβγ", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateGraphQLThreadID(tc.id)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateGraphQLThreadID(%q) err=%v wantErr=%v", tc.id, err, tc.wantErr)
			}
		})
	}
}

func TestValidateRestID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"valid", "123456", false},
		{"single digit", "1", false},
		{"empty", "", true},
		{"with letter", "123a", true},
		{"injection", "123; rm", true},
		{"negative", "-1", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateRestID(tc.id)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateRestID(%q) err=%v wantErr=%v", tc.id, err, tc.wantErr)
			}
		})
	}
}

func TestIsNoOpResolveError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		message    string
		want       bool
	}{
		{"404 is no-op", 404, "", true},
		{"422 is no-op", 422, "", true},
		{"404 text fallback", 0, "404 Not Found: thread not found", true},
		{"already_resolved text", 0, "already_resolved", true},
		{"403 is not no-op", 403, "", false},
		{"500 is not no-op", 500, "", false},
		{"empty not no-op", 0, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsNoOpResolveError(tc.statusCode, tc.message)
			if got != tc.want {
				t.Errorf("IsNoOpResolveError(%d, %q)=%v want %v", tc.statusCode, tc.message, got, tc.want)
			}
		})
	}
}

func TestIsHumanThread(t *testing.T) {
	tests := []struct {
		name        string
		authorType  string
		authorLogin string
		allowlist   []string
		want        bool
	}{
		{"human user not in allowlist", "User", "alice", []string{"review-bot"}, true},
		{"bot type", "Bot", "my-bot", []string{"review-bot"}, false},
		{"allowlisted user is not human", "User", "review-bot", []string{"review-bot"}, false},
		{"allowlist case-insensitive", "User", "Review-Bot", []string{"review-bot"}, false},
		{"bot suffix non-human", "User", "dependabot[bot]", []string{"review-bot"}, false},
		{"unknown type with human login but bot suffix", "", "some[bot]", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsHumanThread(tc.authorType, tc.authorLogin, tc.allowlist)
			if got != tc.want {
				t.Errorf("IsHumanThread(%q,%q,%v)=%v want %v", tc.authorType, tc.authorLogin, tc.allowlist, got, tc.want)
			}
		})
	}
}

func TestCanResolveThread(t *testing.T) {
	tests := []struct {
		name         string
		authUser     string
		threadAuthor string
		priorAuthor  string
		wantErr      bool
	}{
		{"allowed same owner", "bot", "bot", "bot", false},
		{"case-insensitive", "Bot", "bot", "BOT", false},
		{"mismatch thread author", "bot", "alice", "bot", true},
		{"mismatch prior author", "bot", "bot", "alice", true},
		{"empty auth", "", "bot", "bot", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CanResolveThread(tc.authUser, tc.threadAuthor, tc.priorAuthor)
			if (err != nil) != tc.wantErr {
				t.Errorf("CanResolveThread(%q,%q,%q) err=%v wantErr=%v", tc.authUser, tc.threadAuthor, tc.priorAuthor, err, tc.wantErr)
			}
		})
	}
}

func TestApprovalAfterReply(t *testing.T) {
	tests := []struct {
		name             string
		reviewState      string
		reviewAuthor     string
		threadAuthor     string
		reviewSubmitted  string
		replyCreated     string
		want             bool
	}{
		{"same reviewer approved after", "APPROVED", "bob", "bob", "2024-01-02T00:00:00Z", "2024-01-01T00:00:00Z", true},
		{"different reviewer not surfaced", "APPROVED", "alice", "bob", "2024-01-02T00:00:00Z", "2024-01-01T00:00:00Z", false},
		{"not approved", "COMMENTED", "bob", "bob", "2024-01-02T00:00:00Z", "2024-01-01T00:00:00Z", false},
		{"dismissed not approved", "DISMISSED", "bob", "bob", "2024-01-02T00:00:00Z", "2024-01-01T00:00:00Z", false},
		{"before reply not after", "APPROVED", "bob", "bob", "2024-01-01T00:00:00Z", "2024-01-02T00:00:00Z", false},
		{"case-insensitive author", "APPROVED", "Bob", "bob", "2024-01-02T00:00:00Z", "2024-01-01T00:00:00Z", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ApprovalAfterReply(tc.reviewState, tc.reviewAuthor, tc.threadAuthor, tc.reviewSubmitted, tc.replyCreated)
			if got != tc.want {
				t.Errorf("ApprovalAfterReply got %v want %v", got, tc.want)
			}
		})
	}
}

func TestUnresolvedCount(t *testing.T) {
	tests := []struct {
		name       string
		isResolved []bool
		want       int
	}{
		{"none", nil, 0},
		{"all resolved", []bool{true, true}, 0},
		{"mixed", []bool{true, false, false}, 2},
		{"all unresolved", []bool{false, false}, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := UnresolvedCount(tc.isResolved)
			if got != tc.want {
				t.Errorf("UnresolvedCount(%v)=%d want %d", tc.isResolved, got, tc.want)
			}
		})
	}
}
