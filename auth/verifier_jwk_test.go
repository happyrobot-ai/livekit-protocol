package auth

import (
	"encoding/base64"
	"encoding/json"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A token is parsed before its signature is checked, so anyone who can reach an
// endpoint that takes a LiveKit token controls the header. An RSA key embedded
// in the "jwk" header with an oversized prime used to cost seconds of CPU per
// request (CVE-2026-116587). Rejecting the token must stay cheap whatever the
// header holds.
func TestParseAPITokenOversizedEmbeddedJWK(t *testing.T) {
	enc := func(i *big.Int) string { return base64.RawURLEncoding.EncodeToString(i.Bytes()) }

	p := new(big.Int).Lsh(big.NewInt(1), 16384-1)
	p.SetBit(p, 0, 1)

	for _, alg := range []string{"HS256", "RS256"} {
		t.Run(alg, func(t *testing.T) {
			header, err := json.Marshal(map[string]any{
				"alg": alg,
				"typ": "JWT",
				"jwk": map[string]string{
					"kty": "RSA",
					"n":   enc(new(big.Int).Lsh(big.NewInt(1), 2048)),
					"e":   enc(big.NewInt(65537)),
					"d":   enc(big.NewInt(3)),
					"p":   enc(p),
					"q":   enc(big.NewInt(3)),
				},
			})
			require.NoError(t, err)

			raw := base64.RawURLEncoding.EncodeToString(header) + "." +
				base64.RawURLEncoding.EncodeToString([]byte(`{"iss":"key"}`)) + "." +
				base64.RawURLEncoding.EncodeToString([]byte("not-a-real-signature"))

			start := time.Now()
			v, err := ParseAPIToken(raw)
			if err == nil {
				_, _, err = v.Verify("secret")
			}
			elapsed := time.Since(start)

			require.Error(t, err)
			require.Less(t, elapsed, 250*time.Millisecond, "handling the token took %s", elapsed)
		})
	}
}
