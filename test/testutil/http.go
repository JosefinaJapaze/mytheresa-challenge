package testutil

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func AssertErrorJSON(t *testing.T, rr *httptest.ResponseRecorder, message string) {
	t.Helper()

	expected, err := json.Marshal(map[string]string{"error": message})
	require.NoError(t, err)
	assert.JSONEq(t, string(expected), rr.Body.String())
}
