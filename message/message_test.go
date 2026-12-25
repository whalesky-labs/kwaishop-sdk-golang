package message

import "testing"

// PlatformEventSecurityUtil.encode from the official Java 1.0.7725 SDK.
func TestJavaBatch(t *testing.T) {
	key := "MDEyMzQ1Njc4OWFiY2RlZg=="
	ciphertext := "uv92GiR5uKqFhT6h0qgdOJ3FhmmzN/W4tPmVLuo1fNVpfCjBGFnNeY8J50JhlNpkHtSKpuSS4sni3fWkr6EQ3x+irP6CRSSDBfrgsWW/kvqzTk0DSVZOfm2Z7mYl5YFjD/twMivZA5Ti3yxbHeMUVw=="
	batch, err := Decode(key, []byte(ciphertext))
	if err != nil || len(batch) != 2 || !batch[1].Test {
		t.Fatal(err)
	}
	payload, err := batch[0].Payload()
	if err != nil || payload.(*OrderAddOrder).Oid != "00012" {
		t.Fatal(err)
	}
	if _, err = Decode(key, []byte("bad")); err != ErrInvalidMessage {
		t.Fatal(err)
	}
}
