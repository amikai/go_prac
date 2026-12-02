//go:build goexperiment.jsonv2

package jsonv2ex

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNilSliceAndMap(t *testing.T) {
	v := struct {
		Tags []string
		Meta map[string]int
	}{}

	b1, err := jsonv1.Marshal(v)
	require.NoError(t, err)
	assert.JSONEq(t, `{"Tags":null,"Meta":null}`, string(b1))

	// v2 encodes nil slices and maps as empty, which is what most clients expect.
	b2, err := json.Marshal(v)
	require.NoError(t, err)
	assert.JSONEq(t, `{"Tags":[],"Meta":{}}`, string(b2))
}

func TestCaseSensitiveNames(t *testing.T) {
	type User struct {
		Name string `json:"name"`
	}
	in := []byte(`{"NAME":"amy"}`)

	var u1 User
	require.NoError(t, jsonv1.Unmarshal(in, &u1))
	assert.Equal(t, "amy", u1.Name, "v1 matches names case-insensitively")

	var u2 User
	require.NoError(t, json.Unmarshal(in, &u2))
	assert.Empty(t, u2.Name, "v2 matches exactly; NAME is an unknown member")
}

func TestDuplicateNames(t *testing.T) {
	in := []byte(`{"name":"amy","name":"bob"}`)
	var v struct {
		Name string `json:"name"`
	}

	require.NoError(t, jsonv1.Unmarshal(in, &v))
	assert.Equal(t, "bob", v.Name, "v1 silently keeps the last one")

	// Duplicate names are a classic request-smuggling vector, so v2 rejects them.
	assert.Error(t, json.Unmarshal(in, &v))
}

func TestInvalidUTF8(t *testing.T) {
	in := []byte("\"bad \xff byte\"")

	var s1 string
	require.NoError(t, jsonv1.Unmarshal(in, &s1))
	assert.Equal(t, "bad \uFFFD byte", s1, "v1 replaces invalid bytes")

	var s2 string
	assert.Error(t, json.Unmarshal(in, &s2), "v2 rejects invalid UTF-8")
}

func TestDuration(t *testing.T) {
	d := 90 * time.Second

	b1, err := jsonv1.Marshal(d)
	require.NoError(t, err)
	assert.Equal(t, "90000000000", string(b1), "v1: an opaque nanosecond count")

	// v2 has no default representation for time.Duration (go.dev/issue/71631).
	_, err = json.Marshal(d)
	assert.ErrorContains(t, err, "no default representation")

	// The `format:units` tag from the experiment was removed from the standard
	// library in Go 1.27 (go.dev/issue/79071); only go-json-experiment/json
	// still offers it. In the standard library, choose a representation with
	// an option or a caller-side marshaler.
	b2, err := json.Marshal(d, jsonv1.FormatDurationAsNano(true))
	require.NoError(t, err)
	assert.Equal(t, "90000000000", string(b2))

	asString := json.WithMarshalers(json.MarshalFunc(func(d time.Duration) ([]byte, error) {
		return json.Marshal(d.String())
	}))
	b2, err = json.Marshal(map[string]time.Duration{"timeout": d}, asString)
	require.NoError(t, err)
	assert.JSONEq(t, `{"timeout":"1m30s"}`, string(b2))

	_, err = json.Marshal(struct {
		Timeout time.Duration `json:"timeout,format:units"`
	}{d})
	assert.ErrorContains(t, err, "unsupported `format` tag option")
}

func TestHTMLEscaping(t *testing.T) {
	s := "<a>&"

	b1, err := jsonv1.Marshal(s)
	require.NoError(t, err)
	assert.Equal(t, `"\u003ca\u003e\u0026"`, string(b1))

	b2, err := json.Marshal(s)
	require.NoError(t, err)
	assert.Equal(t, `"<a>&"`, string(b2), "v2 does not HTML-escape by default")
}

func TestOmitEmptyMeaning(t *testing.T) {
	type T struct {
		Count int    `json:",omitempty"`
		Name  string `json:",omitempty"`
	}

	b1, err := jsonv1.Marshal(T{})
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(b1))

	// In v2, omitempty means "omit if it encodes as an empty JSON value"
	// (null, "", {}, []). 0 is not empty JSON, so Count stays. Use omitzero
	// for "omit the Go zero value".
	b2, err := json.Marshal(T{})
	require.NoError(t, err)
	assert.JSONEq(t, `{"Count":0}`, string(b2))
}

func TestByteArray(t *testing.T) {
	v := [3]byte{1, 2, 3}

	b1, err := jsonv1.Marshal(v)
	require.NoError(t, err)
	assert.Equal(t, `[1,2,3]`, string(b1))

	b2, err := json.Marshal(v)
	require.NoError(t, err)
	assert.Equal(t, `"AQID"`, string(b2), "v2 treats [N]byte like []byte: base64")
}

func TestV1OptionsRestoreLegacyBehavior(t *testing.T) {
	// The v1 package now exposes options, so v2 can run with v1 semantics,
	// one behavior at a time, during a migration.
	b, err := json.Marshal(struct{ Tags []string }{}, json.FormatNilSliceAsNull(true))
	require.NoError(t, err)
	assert.JSONEq(t, `{"Tags":null}`, string(b))

	b, err = json.Marshal(90*time.Second, jsonv1.FormatDurationAsNano(true))
	require.NoError(t, err)
	assert.Equal(t, "90000000000", string(b))

	// DefaultOptionsV1 is everything at once: v2 functions, v1 behavior.
	var u struct {
		Name string `json:"name"`
	}
	require.NoError(t, json.Unmarshal([]byte(`{"NAME":"amy"}`), &u, jsonv1.DefaultOptionsV1()))
	assert.Equal(t, "amy", u.Name)
}
