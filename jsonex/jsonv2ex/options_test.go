//go:build goexperiment.jsonv2

package jsonv2ex

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type Request struct {
	User  string `json:"user"`
	Limit int    `json:"limit"`
}

func TestRejectUnknownMembers(t *testing.T) {
	in := []byte(`{"user":"amy","limt":10}`) // typo: limt

	var r Request
	require.NoError(t, json.Unmarshal(in, &r), "unknown members are ignored by default")

	// Strict decoding for APIs: a typo becomes an error instead of a silent 0.
	err := json.Unmarshal(in, &r, json.RejectUnknownMembers(true))
	assert.ErrorIs(t, err, json.ErrUnknownName)
}

func TestDeterministic(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1, "c": 3}

	// Map order is unspecified in v2 (v1 always sorted). Ask for sorted keys
	// when the bytes must be stable, e.g. for hashing or golden files.
	b, err := json.Marshal(m, json.Deterministic(true))
	require.NoError(t, err)
	assert.Equal(t, `{"a":1,"b":2,"c":3}`, string(b))
}

func TestStringifyNumbers(t *testing.T) {
	b, err := json.Marshal(Request{User: "amy", Limit: 10}, json.StringifyNumbers(true))
	require.NoError(t, err)
	assert.JSONEq(t, `{"user":"amy","limit":"10"}`, string(b))
}

func TestMatchCaseInsensitiveNames(t *testing.T) {
	var r Request
	err := json.Unmarshal([]byte(`{"USER":"amy"}`), &r, json.MatchCaseInsensitiveNames(true))
	require.NoError(t, err)
	assert.Equal(t, "amy", r.User)
}

func TestFormattingOptions(t *testing.T) {
	v := Request{User: "amy", Limit: 10}

	// jsontext options control the output text; json.Marshal accepts them too.
	b, err := json.Marshal(v, jsontext.WithIndent("  "))
	require.NoError(t, err)
	assert.Equal(t, "{\n  \"user\": \"amy\",\n  \"limit\": 10\n}", string(b))

	b, err = json.Marshal(v, jsontext.SpaceAfterColon(true), jsontext.SpaceAfterComma(true))
	require.NoError(t, err)
	assert.Equal(t, `{"user": "amy", "limit": 10}`, string(b))
}

func TestJoinOptions(t *testing.T) {
	// Bundle a policy once and reuse it everywhere.
	strictAPI := json.JoinOptions(
		json.RejectUnknownMembers(true),
		jsontext.AllowDuplicateNames(false),
	)

	var r Request
	err := json.Unmarshal([]byte(`{"user":"amy","admin":true}`), &r, strictAPI)
	assert.ErrorIs(t, err, json.ErrUnknownName)

	// GetOption reads a setting back, e.g. inside a custom marshaler.
	v, ok := json.GetOption(strictAPI, json.RejectUnknownMembers)
	assert.True(t, ok)
	assert.True(t, v)
}

func TestSemanticErrorLocation(t *testing.T) {
	var v struct {
		Users []Request `json:"users"`
	}
	err := json.Unmarshal([]byte(`{"users":[{"user":"amy","limit":1},{"user":"bob","limit":"x"}]}`), &v)

	// Errors carry a JSON Pointer to the bad value and the Go type involved.
	serr, ok := errors.AsType[*json.SemanticError](err)
	require.True(t, ok, "%v", err)
	assert.Equal(t, jsontext.Pointer("/users/1/limit"), serr.JSONPointer)
}
