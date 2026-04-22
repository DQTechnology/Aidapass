package common

import (
	crand "crypto/rand"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	TokenCredentialTypeV1      = "token-wrap-v1"
	tokenCredentialAADPrefix   = "new-api/token-wrap/v1"
	tokenCredentialUsernameTag = "nu1_"
	tokenCredentialPasswordTag = "np1"
	tokenCredentialSaltLen     = 16
	tokenCredentialNonceLen    = 12
	tokenCredentialSecretLen   = 32
	tokenCredentialUsernameLen = 10
	tokenCredentialArgonMemKiB = 19456
	tokenCredentialArgonTime   = 2
	tokenCredentialArgonLanes  = 1
	tokenCredentialArgonOutLen = 32
)

var (
	tokenCredentialBase32 = base32.StdEncoding.WithPadding(base32.NoPadding)
	tokenCredentialBase64 = base64.RawURLEncoding
)

type TokenCredential struct {
	Username       string
	Password       string
	CredentialType string
}

func IssueTokenCredentialV1(realTokenKey string) (*TokenCredential, error) {
	if realTokenKey == "" {
		return nil, errors.New("real token key is required")
	}

	usernameSeed, err := randomBytes(tokenCredentialUsernameLen)
	if err != nil {
		return nil, err
	}
	secret, err := randomBytes(tokenCredentialSecretLen)
	if err != nil {
		return nil, err
	}
	salt, err := randomBytes(tokenCredentialSaltLen)
	if err != nil {
		return nil, err
	}
	nonce, err := randomBytes(tokenCredentialNonceLen)
	if err != nil {
		return nil, err
	}

	username := tokenCredentialUsernameTag + strings.ToLower(tokenCredentialBase32.EncodeToString(usernameSeed))
	derivedKey := deriveTokenCredentialKey(secret, username, salt)
	aad := []byte(tokenCredentialAADPrefix + "|" + username)

	block, err := aes.NewCipher(derivedKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	sealed := gcm.Seal(nil, nonce, []byte(realTokenKey), aad)
	password := fmt.Sprintf(
		"%s.%s.%s.%s.%s",
		tokenCredentialPasswordTag,
		tokenCredentialBase64.EncodeToString(salt),
		tokenCredentialBase64.EncodeToString(nonce),
		tokenCredentialBase64.EncodeToString(secret),
		tokenCredentialBase64.EncodeToString(sealed),
	)

	return &TokenCredential{
		Username:       username,
		Password:       password,
		CredentialType: TokenCredentialTypeV1,
	}, nil
}

func RecoverTokenFromCredentialV1(username, password string) (string, error) {
	if !strings.HasPrefix(username, tokenCredentialUsernameTag) {
		return "", errors.New("invalid credential username")
	}

	parts := strings.Split(password, ".")
	if len(parts) != 5 || parts[0] != tokenCredentialPasswordTag {
		return "", errors.New("invalid credential password")
	}

	salt, err := tokenCredentialBase64.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	nonce, err := tokenCredentialBase64.DecodeString(parts[2])
	if err != nil {
		return "", err
	}
	secret, err := tokenCredentialBase64.DecodeString(parts[3])
	if err != nil {
		return "", err
	}
	sealed, err := tokenCredentialBase64.DecodeString(parts[4])
	if err != nil {
		return "", err
	}
	if len(salt) != tokenCredentialSaltLen || len(nonce) != tokenCredentialNonceLen || len(secret) != tokenCredentialSecretLen {
		return "", errors.New("invalid credential payload")
	}

	derivedKey := deriveTokenCredentialKey(secret, username, salt)
	block, err := aes.NewCipher(derivedKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plaintext, err := gcm.Open(nil, nonce, sealed, []byte(tokenCredentialAADPrefix+"|"+username))
	if err != nil {
		return "", err
	}
	if len(plaintext) == 0 {
		return "", errors.New("empty token")
	}
	return string(plaintext), nil
}

func deriveTokenCredentialKey(secret []byte, username string, salt []byte) []byte {
	usernameBytes := []byte(username)
	input := make([]byte, 0, len(secret)+1+len(usernameBytes))
	input = append(input, secret...)
	input = append(input, 0x1f)
	input = append(input, usernameBytes...)
	return argon2.IDKey(
		input,
		salt,
		tokenCredentialArgonTime,
		tokenCredentialArgonMemKiB,
		tokenCredentialArgonLanes,
		tokenCredentialArgonOutLen,
	)
}

func randomBytes(size int) ([]byte, error) {
	buf := make([]byte, size)
	if _, err := crand.Read(buf); err != nil {
		return nil, err
	}
	return buf, nil
}
