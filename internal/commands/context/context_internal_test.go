package context

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/app"
)

func TestModelUpdate(t *testing.T) {
	t.Parallel()

	t.Run("accepts q in the search field", func(t *testing.T) {
		t.Parallel()
		input := textinput.New()
		input.Focus()
		picker := model{searching: true, searchInput: input}
		updated, _ := picker.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
		got, ok := updated.(model)
		require.True(t, ok)
		assert.Equal(t, "q", got.searchInput.Value())
	})

	t.Run("ignores stale search results", func(t *testing.T) {
		t.Parallel()
		currentItems := []membership{{Resource: membershipResource{ID: "current"}}}
		m := model{
			currentLevel:   navigationLevel{memberships: currentItems},
			displayed:      currentItems,
			loading:        true,
			activeSearchID: 2,
		}

		updated, cmd := m.Update(searchResultMsg{
			requestID:   1,
			memberships: []membership{{Resource: membershipResource{ID: "stale"}}},
		})

		assert.Nil(t, cmd)

		got, ok := updated.(model)
		require.True(t, ok)
		assert.True(t, got.loading)
		require.NotEmpty(t, got.displayed)
		assert.Equal(t, "current", got.displayed[0].Resource.ID)
	})

	t.Run("applies active search results", func(t *testing.T) {
		t.Parallel()
		m := model{
			currentLevel:   navigationLevel{},
			displayed:      nil,
			loading:        true,
			activeSearchID: 3,
		}

		updated, cmd := m.Update(searchResultMsg{
			requestID:   3,
			memberships: []membership{{Resource: membershipResource{ID: "fresh"}}},
		})

		assert.Nil(t, cmd)

		got, ok := updated.(model)
		require.True(t, ok)
		assert.False(t, got.loading)
		require.Len(t, got.displayed, 1)
		assert.Equal(t, "fresh", got.displayed[0].Resource.ID)
	})
}

func TestSearchMemberships(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/prefix/v0.1/memberships", r.URL.Path)
		assert.Equal(t, "accepted", r.URL.Query().Get("status"))
		assert.Equal(t, "Coffee & Tea", r.URL.Query().Get("resource.name"))
		assert.Equal(t, "org_123", r.URL.Query().Get("resource.parent.id"))
		assert.Equal(t, "organization", r.URL.Query().Get("resource.parent.type"))
		_, err := io.WriteString(w, `{"items":[{"resource":{"id":"M123","name":"Coffee & Tea","type":"merchant","attributes":{"merchant_code":"M123"}}}]}`)
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	picker := model{
		ctx:    t.Context(),
		client: app.NewContext("test-key", server.URL+"/prefix", false, io.Discard, io.Discard),
	}
	result, ok := picker.searchMemberships(1, "Coffee & Tea", "org_123", "organization")().(searchResultMsg)
	require.True(t, ok)
	require.NoError(t, result.err)
	require.Len(t, result.memberships, 1)
	assert.Equal(t, "M123", result.memberships[0].Resource.ID)
	assert.Equal(t, "M123", result.memberships[0].Resource.Attributes["merchant_code"])
}
