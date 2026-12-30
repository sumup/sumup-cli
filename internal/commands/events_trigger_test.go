package commands_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/commands"
)

func TestEventsTrigger(t *testing.T) {
	t.Run("uses the example resource with a fresh event ID", func(t *testing.T) {
		t.Parallel()
		trigger := func() string {
			t.Helper()
			var out bytes.Buffer
			root := commands.NewRoot(nil, &out, io.Discard)
			require.NoError(t, root.Run(t.Context(), []string{"sumup", "events", "trigger", "checkouts.paid"}))
			var event struct {
				ID, Type  string
				CreatedAt time.Time `json:"created_at"`
				Object    struct{ ID, Type string }
			}
			require.NoError(t, json.Unmarshal(out.Bytes(), &event))
			assert.Equal(t, "checkouts.paid", event.Type)
			assert.Equal(t, "checkout", event.Object.Type)
			assert.NotEmpty(t, event.Object.ID)
			assert.WithinDuration(t, time.Now(), event.CreatedAt, time.Minute)
			require.NotEmpty(t, event.ID)
			return event.ID
		}
		assert.NotEqual(t, trigger(), trigger())
	})

	t.Run("signs the body and reports a rejected delivery", func(t *testing.T) {
		var out bytes.Buffer
		root := commands.NewRoot(nil, &out, io.Discard)
		require.NoError(t, root.Run(t.Context(), []string{"sumup", "events", "generate-secret"}))
		secret := strings.TrimSpace(out.String())
		require.NotEmpty(t, secret)
		t.Setenv("SUMUP_CLI_EVENT_SECRET", secret)

		handler := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			signature := r.Header.Get("X-SumUp-Webhook-Signature")
			stamp, _, _ := strings.Cut(strings.TrimPrefix(signature, "t="), ",")
			body, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write(append([]byte("v1:"+stamp+":"), body...))
			assert.Equal(t, fmt.Sprintf("t=%s,v1=%x", stamp, mac.Sum(nil)), signature)
			w.WriteHeader(http.StatusBadRequest)
		}))
		t.Cleanup(handler.Close)

		args := []string{"sumup", "events", "trigger", "checkouts.paid", "--forward-to", handler.URL}
		err := commands.NewRoot(nil, io.Discard, io.Discard).Run(t.Context(), args)
		require.ErrorContains(t, err, "HTTP 400")
	})

	t.Run("requires a separate local signing secret", func(t *testing.T) {
		t.Setenv("SUMUP_CLI_EVENT_SECRET", "")
		t.Setenv("SUMUP_EVENT_SECRET", "destination-test-only")
		args := []string{"sumup", "events", "trigger", "checkouts.paid", "--forward-to", "http://localhost:0"}
		err := commands.NewRoot(nil, io.Discard, io.Discard).Run(t.Context(), args)
		require.ErrorContains(t, err, "SUMUP_CLI_EVENT_SECRET")
	})
}
