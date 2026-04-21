package service

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubBodyStorage struct {
	data        []byte
	size        int64
	disk        bool
	bytesCalled bool
}

func (s *stubBodyStorage) Read(p []byte) (int, error) {
	return 0, io.EOF
}

func (s *stubBodyStorage) Seek(offset int64, whence int) (int64, error) {
	return 0, nil
}

func (s *stubBodyStorage) Close() error {
	return nil
}

func (s *stubBodyStorage) Bytes() ([]byte, error) {
	s.bytesCalled = true
	return s.data, nil
}

func (s *stubBodyStorage) Size() int64 {
	return s.size
}

func (s *stubBodyStorage) IsDisk() bool {
	return s.disk
}

func gunzipTestBytes(t *testing.T, data []byte) []byte {
	t.Helper()

	reader, err := gzip.NewReader(bytes.NewReader(data))
	require.NoError(t, err)
	defer reader.Close()

	decoded, err := io.ReadAll(reader)
	require.NoError(t, err)
	return decoded
}

func TestShouldCaptureLogInput(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		info     *relaycommon.RelayInfo
		expected bool
	}{
		{
			name: "openai chat completions",
			info: &relaycommon.RelayInfo{
				RelayFormat: types.RelayFormatOpenAI,
				RelayMode:   relayconstant.RelayModeChatCompletions,
			},
			expected: true,
		},
		{
			name: "openai responses",
			info: &relaycommon.RelayInfo{
				RelayFormat: types.RelayFormatOpenAIResponses,
				RelayMode:   relayconstant.RelayModeResponses,
			},
			expected: true,
		},
		{
			name: "claude messages",
			info: &relaycommon.RelayInfo{
				RelayFormat: types.RelayFormatClaude,
			},
			expected: true,
		},
		{
			name: "gemini text path",
			info: &relaycommon.RelayInfo{
				RelayFormat:    types.RelayFormatGemini,
				RequestURLPath: "/v1beta/models/gemini-2.5-pro:generateContent",
			},
			expected: true,
		},
		{
			name: "gemini embed path",
			info: &relaycommon.RelayInfo{
				RelayFormat:    types.RelayFormatGemini,
				RequestURLPath: "/v1beta/models/text-embedding-004:embedContent",
			},
			expected: false,
		},
		{
			name: "image generation excluded",
			info: &relaycommon.RelayInfo{
				RelayFormat: types.RelayFormatOpenAIImage,
				RelayMode:   relayconstant.RelayModeImagesGenerations,
			},
			expected: false,
		},
		{
			name: "audio excluded",
			info: &relaycommon.RelayInfo{
				RelayFormat: types.RelayFormatOpenAIAudio,
				RelayMode:   relayconstant.RelayModeAudioSpeech,
			},
			expected: false,
		},
		{
			name: "rerank included",
			info: &relaycommon.RelayInfo{
				RelayFormat: types.RelayFormatRerank,
				RelayMode:   relayconstant.RelayModeRerank,
			},
			expected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, ShouldCaptureLogInput(tc.info))
		})
	}
}

func TestBuildLogInputPayloadIngress_CapturesAndCompressesPayload(t *testing.T) {
	t.Parallel()

	body := &stubBodyStorage{
		data: []byte(`{"model":"gpt-4.1-mini","messages":[{"role":"user","content":"hello"}]}`),
		size: int64(len(`{"model":"gpt-4.1-mini","messages":[{"role":"user","content":"hello"}]}`)),
	}
	now := time.Unix(1710000000, 0)

	payload, err := BuildLogInputPayloadIngress(LogInputCaptureMeta{
		RequestID:          "req-captured",
		UserID:             11,
		TokenID:            22,
		RequestedModelName: "gpt-4.1-mini",
		RequestPath:        "/v1/chat/completions",
	}, body, 1<<20, now)
	require.NoError(t, err)
	require.NotNil(t, payload)
	assert.True(t, body.bytesCalled)
	assert.Equal(t, "req-captured", payload.RequestId)
	assert.EqualValues(t, 11, payload.UserId)
	assert.Equal(t, 22, payload.TokenId)
	assert.Equal(t, "gpt-4.1-mini", payload.RequestedModelName)
	assert.Equal(t, "/v1/chat/completions", payload.RequestPath)
	assert.Equal(t, model.LogInputPayloadStatusCaptured, payload.CaptureStatus)
	assert.Equal(t, model.LogInputPayloadEncodingGzip, payload.PayloadEncoding)
	assert.EqualValues(t, body.size, payload.PayloadSize)
	assert.NotEmpty(t, payload.PayloadSHA256)
	assert.NotEmpty(t, payload.PayloadBytes)
	assert.Equal(t, body.data, gunzipTestBytes(t, payload.PayloadBytes))
	assert.Equal(t, now.Unix(), payload.CreatedAt)
	assert.Equal(t, now.Add(180*24*time.Hour).Unix(), payload.ExpiresAt)
}

func TestBuildLogInputPayloadIngress_SkipsOversizeDiskBodyWithoutReadingBytes(t *testing.T) {
	t.Parallel()

	body := &stubBodyStorage{
		data: []byte(`{"should_not":"be_read"}`),
		size: 2 << 20,
		disk: true,
	}
	now := time.Unix(1710001000, 0)

	payload, err := BuildLogInputPayloadIngress(LogInputCaptureMeta{
		RequestID:          "req-too-large",
		UserID:             7,
		TokenID:            8,
		RequestedModelName: "gpt-4.1-mini",
		RequestPath:        "/v1/chat/completions",
	}, body, 1<<20, now)
	require.NoError(t, err)
	require.NotNil(t, payload)
	assert.False(t, body.bytesCalled)
	assert.Equal(t, model.LogInputPayloadStatusSkippedTooLarge, payload.CaptureStatus)
	assert.Equal(t, model.LogInputPayloadEncodingNone, payload.PayloadEncoding)
	assert.Empty(t, payload.PayloadBytes)
	assert.EqualValues(t, body.size, payload.PayloadSize)
	assert.NotEmpty(t, payload.FailureReason)
}
