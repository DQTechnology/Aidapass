package middleware

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func openAuthTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	gin.SetMode(gin.TestMode)
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.RedisEnabled = false

	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}
	model.DB = db
	model.LOG_DB = db

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func setupAuthTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := openAuthTestDB(t)
	if err := db.AutoMigrate(&model.User{}, &model.Token{}); err != nil {
		t.Fatalf("failed to migrate auth test db: %v", err)
	}
	return db
}

func seedAuthTestUser(t *testing.T, db *gorm.DB, id int) *model.User {
	t.Helper()

	user := &model.User{
		Id:          id,
		Username:    "auth_user_" + strings.ReplaceAll(t.Name(), "/", "_"),
		Password:    "unused-pass",
		DisplayName: "Auth User",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
		Group:       "default",
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("failed to create auth test user: %v", err)
	}
	return user
}

func seedAuthTestToken(t *testing.T, db *gorm.DB, userID int, withCredential bool) (*model.Token, *common.TokenCredential) {
	t.Helper()

	token := &model.Token{
		UserId:         userID,
		Name:           "auth-token",
		Key:            "authkey1234567890",
		Status:         common.TokenStatusEnabled,
		CreatedTime:    1,
		AccessedTime:   1,
		ExpiredTime:    -1,
		RemainQuota:    100,
		UnlimitedQuota: true,
		Group:          "default",
	}
	var credential *common.TokenCredential
	var err error
	if withCredential {
		credential, err = common.IssueTokenCredentialV1(token.Key)
		if err != nil {
			t.Fatalf("failed to issue credential: %v", err)
		}
		token.Username = credential.Username
		token.Password = credential.Password
		token.CredentialType = credential.CredentialType
	}
	if err := db.Create(token).Error; err != nil {
		t.Fatalf("failed to create auth test token: %v", err)
	}
	return token, credential
}

func newAuthTestContext(method string, target string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(method, target, nil)
	return ctx, recorder
}

func basicHeaderValue(username, password string) string {
	raw := username + ":" + password
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(raw))
}

func TestTokenAuthAcceptsBasicCredentialBackedToken(t *testing.T) {
	db := setupAuthTestDB(t)
	user := seedAuthTestUser(t, db, 1)
	token, credential := seedAuthTestToken(t, db, user.Id, true)

	ctx, recorder := newAuthTestContext(http.MethodPost, "/v1/chat/completions")
	ctx.Request.Header.Set("Authorization", basicHeaderValue(credential.Username, credential.Password))

	TokenAuth()(ctx)

	if ctx.IsAborted() {
		t.Fatalf("expected Basic auth to succeed, got status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if got := ctx.GetInt("id"); got != user.Id {
		t.Fatalf("expected user id %d, got %d", user.Id, got)
	}
	if got := ctx.GetInt("token_id"); got != token.Id {
		t.Fatalf("expected token id %d, got %d", token.Id, got)
	}
	if got := ctx.GetString("token_key"); got != token.Key {
		t.Fatalf("expected token key %q, got %q", token.Key, got)
	}
}

func TestTokenAuthBasicUsesStoredCredentialPasswordWithoutRecovery(t *testing.T) {
	db := setupAuthTestDB(t)
	user := seedAuthTestUser(t, db, 1)
	token, credential := seedAuthTestToken(t, db, user.Id, true)

	token.Password = "stored-secret-not-recoverable"
	if err := db.Model(token).Select("password").Updates(token).Error; err != nil {
		t.Fatalf("failed to update stored credential password: %v", err)
	}

	ctx, recorder := newAuthTestContext(http.MethodPost, "/v1/chat/completions")
	ctx.Request.Header.Set("Authorization", basicHeaderValue(credential.Username, token.Password))

	TokenAuth()(ctx)

	if ctx.IsAborted() {
		t.Fatalf("expected Basic auth to use stored password directly, got status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if got := ctx.GetString("token_key"); got != token.Key {
		t.Fatalf("expected token key %q, got %q", token.Key, got)
	}
}

func TestTokenAuthRejectsBasicForKeyOnlyToken(t *testing.T) {
	db := setupAuthTestDB(t)
	user := seedAuthTestUser(t, db, 1)
	token, _ := seedAuthTestToken(t, db, user.Id, false)

	credential, err := common.IssueTokenCredentialV1(token.Key)
	if err != nil {
		t.Fatalf("failed to issue credential: %v", err)
	}

	ctx, recorder := newAuthTestContext(http.MethodPost, "/v1/chat/completions")
	ctx.Request.Header.Set("Authorization", basicHeaderValue(credential.Username, credential.Password))

	TokenAuth()(ctx)

	if !ctx.IsAborted() {
		t.Fatalf("expected Basic auth for key-only token to fail")
	}
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestTokenAuthReadOnlyAcceptsBasicCredentialBackedToken(t *testing.T) {
	db := setupAuthTestDB(t)
	user := seedAuthTestUser(t, db, 1)
	token, credential := seedAuthTestToken(t, db, user.Id, true)

	ctx, recorder := newAuthTestContext(http.MethodGet, "/api/usage/token")
	ctx.Request.Header.Set("Authorization", basicHeaderValue(credential.Username, credential.Password))

	TokenAuthReadOnly()(ctx)

	if ctx.IsAborted() {
		t.Fatalf("expected read-only Basic auth to succeed, got status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if got := ctx.GetInt("id"); got != user.Id {
		t.Fatalf("expected user id %d, got %d", user.Id, got)
	}
	if got := ctx.GetInt("token_id"); got != token.Id {
		t.Fatalf("expected token id %d, got %d", token.Id, got)
	}
	if got := ctx.GetString("token_key"); got != token.Key {
		t.Fatalf("expected token key %q, got %q", token.Key, got)
	}
}

func TestTokenAuthRejectsMalformedBasicHeader(t *testing.T) {
	setupAuthTestDB(t)

	ctx, recorder := newAuthTestContext(http.MethodPost, "/v1/chat/completions")
	ctx.Request.Header.Set("Authorization", "Basic !!!not-base64!!!")

	TokenAuth()(ctx)

	if !ctx.IsAborted() {
		t.Fatalf("expected malformed Basic auth to fail")
	}
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestTokenAuthRejectsBasicWhenAliasTokenSourceAlsoExists(t *testing.T) {
	db := setupAuthTestDB(t)
	user := seedAuthTestUser(t, db, 1)
	_, credential := seedAuthTestToken(t, db, user.Id, true)

	ctx, recorder := newAuthTestContext(http.MethodPost, "/v1/messages")
	ctx.Request.Header.Set("Authorization", basicHeaderValue(credential.Username, credential.Password))
	ctx.Request.Header.Set("x-api-key", "anthropic-token")

	TokenAuth()(ctx)

	if !ctx.IsAborted() {
		t.Fatalf("expected Basic auth with alias token source to fail")
	}
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestTokenAuthRejectsMultipleAuthorizationHeaders(t *testing.T) {
	db := setupAuthTestDB(t)
	user := seedAuthTestUser(t, db, 1)
	_, credential := seedAuthTestToken(t, db, user.Id, true)

	ctx, recorder := newAuthTestContext(http.MethodPost, "/v1/chat/completions")
	ctx.Request.Header.Add("Authorization", "Bearer sk-existing")
	ctx.Request.Header.Add("Authorization", basicHeaderValue(credential.Username, credential.Password))

	TokenAuth()(ctx)

	if !ctx.IsAborted() {
		t.Fatalf("expected multiple Authorization headers to fail")
	}
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}
