//go:build goexperiment.jsonv2

package jsonv2ex

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Celsius streams straight to and from the encoder and decoder, so v2 does
// not allocate an intermediate []byte the way MarshalJSON does.
type Celsius float64

func (c Celsius) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteToken(jsontext.String(fmt.Sprintf("%.1fC", float64(c))))
}

func (c *Celsius) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	var f float64
	if _, err := fmt.Sscanf(tok.String(), "%fC", &f); err != nil {
		return err
	}
	*c = Celsius(f)
	return nil
}

func TestMarshalerToAndUnmarshalerFrom(t *testing.T) {
	b, err := json.Marshal(map[string]Celsius{"room": 21.5})
	require.NoError(t, err)
	assert.Equal(t, `{"room":"21.5C"}`, string(b))

	var m map[string]Celsius
	require.NoError(t, json.Unmarshal(b, &m))
	assert.Equal(t, Celsius(21.5), m["room"])
}

type Account struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func TestCallerSideMarshalers(t *testing.T) {
	acct := Account{Email: "amy@example.com", Password: "hunter2"}

	// Change how a type is encoded for one call only, without touching the
	// type: here, redact passwords in logs.
	redact := json.WithMarshalers(json.MarshalFunc(func(a Account) ([]byte, error) {
		return json.Marshal(map[string]string{"email": a.Email, "password": "***"})
	}))

	b, err := json.Marshal(acct, redact)
	require.NoError(t, err)
	assert.JSONEq(t, `{"email":"amy@example.com","password":"***"}`, string(b))

	b, err = json.Marshal(acct)
	require.NoError(t, err)
	assert.Contains(t, string(b), "hunter2")
}

func TestMarshalersForTypesYouDoNotOwn(t *testing.T) {
	upper := json.MarshalToFunc(func(enc *jsontext.Encoder, s string) error {
		return enc.WriteToken(jsontext.String(strings.ToUpper(s)))
	})
	ipAsBytes := json.MarshalFunc(func(ip netip.Addr) ([]byte, error) {
		return json.Marshal(ip.AsSlice())
	})

	b, err := json.Marshal(map[string]any{
		"name": "amy",
		"ip":   netip.MustParseAddr("10.0.0.1"),
	}, json.WithMarshalers(json.JoinMarshalers(upper, ipAsBytes)), json.Deterministic(true))
	require.NoError(t, err)
	// A marshaler for string also runs for map keys, which are strings too.
	assert.Equal(t, `{"IP":"CgAAAQ==","NAME":"AMY"}`, string(b))
}

func TestCallerSideUnmarshalers(t *testing.T) {
	trim := json.WithUnmarshalers(json.UnmarshalFromFunc(func(dec *jsontext.Decoder, s *string) error {
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		*s = strings.TrimSpace(tok.String())
		return nil
	}))

	var a Account
	require.NoError(t, json.Unmarshal([]byte(`{"email":"  amy@example.com  "}`), &a, trim))
	assert.Equal(t, "amy@example.com", a.Email)
}
