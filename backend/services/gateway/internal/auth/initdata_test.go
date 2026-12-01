package auth

import (
	"encoding/hex"
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"
)

const token = "123456:TEST-TOKEN"

func sign(values url.Values, exclude string) string {
	secret := hmacSHA256([]byte("WebAppData"), []byte(token))
	values.Set("hash", hex.EncodeToString(hmacSHA256(secret, checkString(values, exclude))))
	return values.Encode()
}

func baseValues(authDate time.Time) url.Values {
	v := url.Values{}
	v.Set("query_id", "AAE")
	v.Set("user", `{"id":987654321,"first_name":"Иван","username":"ivan","allows_write_to_pm":true}`)
	v.Set("auth_date", strconv.FormatInt(authDate.Unix(), 10))
	return v
}

func TestValidate(t *testing.T) {
	now := time.Now()

	data, err := Validate(sign(baseValues(now), ""), token, time.Hour, now)
	if err != nil {
		t.Fatal(err)
	}
	if data.User.ID != 987654321 || data.User.Username != "ivan" || !data.User.AllowsWriteToPM {
		t.Fatalf("unexpected user %+v", data.User)
	}

	// signature included in the signed string
	v := baseValues(now)
	v.Set("signature", "abc")
	if _, err := Validate(sign(v, ""), token, time.Hour, now); err != nil {
		t.Fatalf("signature-included form: %v", err)
	}
	// signature excluded from the signed string
	v = baseValues(now)
	v.Set("signature", "abc")
	if _, err := Validate(sign(v, "signature"), token, time.Hour, now); err != nil {
		t.Fatalf("signature-excluded form: %v", err)
	}
}

func TestValidateRejects(t *testing.T) {
	now := time.Now()

	if _, err := Validate("", token, time.Hour, now); !errors.Is(err, ErrMissing) {
		t.Fatalf("want ErrMissing, got %v", err)
	}

	tampered, _ := url.ParseQuery(sign(baseValues(now), ""))
	tampered.Set("user", `{"id":1,"first_name":"Hacker"}`)
	if _, err := Validate(tampered.Encode(), token, time.Hour, now); !errors.Is(err, ErrSignature) {
		t.Fatalf("want ErrSignature, got %v", err)
	}

	if _, err := Validate(sign(baseValues(now), ""), "other:token", time.Hour, now); !errors.Is(err, ErrSignature) {
		t.Fatalf("want ErrSignature for other token, got %v", err)
	}

	old := sign(baseValues(now.Add(-48*time.Hour)), "")
	if _, err := Validate(old, token, 24*time.Hour, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("want ErrExpired, got %v", err)
	}
}
