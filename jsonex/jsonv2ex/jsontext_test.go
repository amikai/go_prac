//go:build goexperiment.jsonv2

package jsonv2ex

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenStream(t *testing.T) {
	dec := jsontext.NewDecoder(strings.NewReader(`{"a":[1,true,null]}`))

	var kinds []string
	for {
		tok, err := dec.ReadToken()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
		kinds = append(kinds, tok.Kind().String())
	}
	assert.Equal(t, []string{"{", "string", "[", "number", "true", "null", "]", "}"}, kinds)
}

func TestStreamLargeArray(t *testing.T) {
	in := `[{"user":"amy","limit":1},{"user":"bob","limit":2},{"user":"carol","limit":3}]`
	dec := jsontext.NewDecoder(strings.NewReader(in))

	// Decode one element at a time instead of loading the whole array.
	tok, err := dec.ReadToken()
	require.NoError(t, err)
	require.Equal(t, jsontext.KindBeginArray, tok.Kind())

	var users []string
	for dec.PeekKind() != jsontext.KindEndArray {
		var r Request
		require.NoError(t, json.UnmarshalDecode(dec, &r))
		users = append(users, r.User)
	}
	assert.Equal(t, []string{"amy", "bob", "carol"}, users)
}

func TestEncoderStream(t *testing.T) {
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf)

	require.NoError(t, enc.WriteToken(jsontext.BeginArray))
	for _, name := range []string{"amy", "bob"} {
		require.NoError(t, json.MarshalEncode(enc, Request{User: name}))
	}
	require.NoError(t, enc.WriteToken(jsontext.EndArray))

	assert.Equal(t, `[{"user":"amy","limit":0},{"user":"bob","limit":0}]`+"\n", buf.String())
}

func TestValueHelpers(t *testing.T) {
	v := jsontext.Value(`{ "b" : 2.0, "a" : [1, 2] }`)
	assert.True(t, v.IsValid())
	assert.False(t, jsontext.Value(`{"a":}`).IsValid())

	compact := v.Clone()
	require.NoError(t, compact.Compact())
	assert.Equal(t, `{"b":2.0,"a":[1,2]}`, string(compact))

	// RFC 8785 canonical form: sorted keys and normalized numbers. Two
	// semantically equal documents canonicalize to the same bytes.
	canon := v.Clone()
	require.NoError(t, canon.Canonicalize())
	assert.Equal(t, `{"a":[1,2],"b":2}`, string(canon))

	indented := compact.Clone()
	require.NoError(t, indented.Indent(jsontext.WithIndent("  ")))
	assert.Equal(t, "{\n  \"b\": 2.0,\n  \"a\": [\n    1,\n    2\n  ]\n}", string(indented))
}

func TestSyntacticErrorLocation(t *testing.T) {
	dec := jsontext.NewDecoder(strings.NewReader(`{"users":[{"user":"amy"},{"user":}]}`))

	_, err := dec.ReadValue()
	serr, ok := errors.AsType[*jsontext.SyntacticError](err)
	require.True(t, ok, "%v", err)
	assert.Equal(t, jsontext.Pointer("/users/1/user"), serr.JSONPointer)
	assert.EqualValues(t, 33, serr.ByteOffset)
}
