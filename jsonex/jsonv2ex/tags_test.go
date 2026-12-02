//go:build goexperiment.jsonv2

package jsonv2ex

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOmitZero(t *testing.T) {
	type Point struct{ X, Y int }
	type T struct {
		Count  int    `json:"count,omitzero"`
		Origin Point  `json:"origin,omitzero"` // a zero struct is omitted too
		Name   string `json:"name,omitempty"`  // "" encodes as empty JSON
	}

	b, err := json.Marshal(T{})
	require.NoError(t, err)
	assert.Equal(t, `{}`, string(b))

	b, err = json.Marshal(T{Origin: Point{X: 1}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"origin":{"X":1,"Y":0}}`, string(b))
}

// IsZero decides what omitzero means for a type.
type Money struct{ Cents int64 }

func (m Money) IsZero() bool { return m.Cents == 0 }

func TestOmitZeroUsesIsZero(t *testing.T) {
	b, err := json.Marshal(struct {
		Price Money `json:"price,omitzero"`
	}{})
	require.NoError(t, err)
	assert.Equal(t, `{}`, string(b))
}

type Base struct {
	ID      int64  `json:"id"`
	Created string `json:"created"`
}

func TestEmbed(t *testing.T) {
	// embed flattens a struct's fields into the parent object, even when the
	// field is named (v1 only flattens anonymous embedded structs).
	// The json/v2 experiment called this option "inline"; Go 1.27 names it
	// "embed" and silently ignores "inline".
	type Product struct {
		Meta Base   `json:",embed"`
		Name string `json:"name"`
	}

	b, err := json.Marshal(Product{Meta: Base{ID: 1, Created: "today"}, Name: "pen"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":1,"created":"today","name":"pen"}`, string(b))

	var p Product
	require.NoError(t, json.Unmarshal(b, &p))
	assert.Equal(t, int64(1), p.Meta.ID)
}

func TestEmbeddedFallback(t *testing.T) {
	// An embedded jsontext.Value or map collects every member that matches no
	// other field, and writes them back out on Marshal: a lossless round trip.
	// The experiment spelled this `unknown`; Go 1.27 uses `embed` here too.
	type Event struct {
		Type  string         `json:"type"`
		Extra jsontext.Value `json:",embed"`
	}
	in := `{"type":"click","x":10,"y":20}`

	var e Event
	require.NoError(t, json.Unmarshal([]byte(in), &e))
	assert.Equal(t, "click", e.Type)
	assert.JSONEq(t, `{"x":10,"y":20}`, string(e.Extra))

	out, err := json.Marshal(e)
	require.NoError(t, err)
	assert.JSONEq(t, in, string(out))

	// A map works as well and is easier to inspect.
	var m struct {
		Type  string         `json:"type"`
		Extra map[string]any `json:",embed"`
	}
	require.NoError(t, json.Unmarshal([]byte(in), &m))
	assert.Equal(t, map[string]any{"x": 10.0, "y": 20.0}, m.Extra)
}

func TestCaseIgnore(t *testing.T) {
	// case:ignore matches names case-insensitively and ignores - and _.
	type Config struct {
		MaxConns int `json:"max_conns,case:ignore"`
		Port     int `json:"port"`
	}
	var c Config
	require.NoError(t, json.Unmarshal([]byte(`{"MaxConns":5,"PORT":80}`), &c))
	assert.Equal(t, 5, c.MaxConns)
	assert.Zero(t, c.Port, "port is still case-sensitive")
}

func TestStringTag(t *testing.T) {
	// string encodes a number as a JSON string, for example for int64 IDs
	// that JavaScript cannot represent exactly.
	type T struct {
		ID int64 `json:"id,string"`
	}
	b, err := json.Marshal(T{ID: 9007199254740993})
	require.NoError(t, err)
	assert.Equal(t, `{"id":"9007199254740993"}`, string(b))

	var v T
	require.NoError(t, json.Unmarshal(b, &v))
	assert.Equal(t, int64(9007199254740993), v.ID)
}
