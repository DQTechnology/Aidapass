package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
)

func TestSanitizeTokenForCacheClearsCredentialSecrets(t *testing.T) {
	token := Token{
		Id:                 123,
		UserId:             456,
		Key:                "secret-token-key",
		Username:           "nu1_secretusername",
		Password:           "np1.secret-password",
		CredentialType:     common.TokenCredentialTypeV1,
		Status:             common.TokenStatusEnabled,
		Name:               "cached token",
		CreatedTime:        11,
		AccessedTime:       22,
		ExpiredTime:        -1,
		RemainQuota:        789,
		UnlimitedQuota:     true,
		ModelLimitsEnabled: true,
		ModelLimits:        "gpt-4o",
		UsedQuota:          33,
		Group:              "vip",
		CrossGroupRetry:    true,
	}

	cached := sanitizeTokenForCache(token)

	if token.Key == "" || token.Username == "" || token.Password == "" || token.CredentialType == "" {
		t.Fatalf("sanitizeTokenForCache must not mutate DB token copy")
	}
	if cached.Key != "" {
		t.Fatalf("expected cached token key to be empty, got %q", cached.Key)
	}
	if cached.Username != "" {
		t.Fatalf("expected cached credential username to be empty, got %q", cached.Username)
	}
	if cached.Password != "" {
		t.Fatalf("expected cached credential password to be empty, got %q", cached.Password)
	}
	if cached.CredentialType != "" {
		t.Fatalf("expected cached credential type to be empty, got %q", cached.CredentialType)
	}

	if cached.Id != token.Id ||
		cached.UserId != token.UserId ||
		cached.Status != token.Status ||
		cached.Name != token.Name ||
		cached.CreatedTime != token.CreatedTime ||
		cached.AccessedTime != token.AccessedTime ||
		cached.ExpiredTime != token.ExpiredTime ||
		cached.RemainQuota != token.RemainQuota ||
		cached.UnlimitedQuota != token.UnlimitedQuota ||
		cached.ModelLimitsEnabled != token.ModelLimitsEnabled ||
		cached.ModelLimits != token.ModelLimits ||
		cached.UsedQuota != token.UsedQuota ||
		cached.Group != token.Group ||
		cached.CrossGroupRetry != token.CrossGroupRetry {
		t.Fatalf("expected non-secret validation fields to be preserved")
	}
}

func TestRestoreTokenFromCacheOnlyRestoresRequestKey(t *testing.T) {
	cached := Token{
		Id:             123,
		UserId:         456,
		Key:            "",
		Username:       "",
		Password:       "",
		CredentialType: "",
		Status:         common.TokenStatusEnabled,
		RemainQuota:    789,
		Group:          "vip",
	}

	token := restoreTokenKeyFromCache(cached, "request-token-key")

	if token.Key != "request-token-key" {
		t.Fatalf("expected request key to be restored, got %q", token.Key)
	}
	if token.Username != "" {
		t.Fatalf("expected credential username to stay empty, got %q", token.Username)
	}
	if token.Password != "" {
		t.Fatalf("expected credential password to stay empty, got %q", token.Password)
	}
	if token.CredentialType != "" {
		t.Fatalf("expected credential type to stay empty, got %q", token.CredentialType)
	}
	if token.UserId != cached.UserId || token.Status != cached.Status || token.RemainQuota != cached.RemainQuota || token.Group != cached.Group {
		t.Fatalf("expected non-secret cached fields to be preserved")
	}
}
