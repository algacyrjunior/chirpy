package auth_test

import (
	"testing"

	"github.com/algacyrjunior/chirpy/internal/auth"
)

func TestHashRoundTrip(t *testing.T) {
	password := "abc"

	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	match, err := auth.CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatal(err)
	}

	if !match {
		t.Errorf(`CheckPasswordHash("abc", hash) = %v, nil, want true, nil`, match)
	}
}

func TestHashRoundTripFail(t *testing.T) {
	password := "abc"
	wrong := "xyz"

	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	match, err := auth.CheckPasswordHash(wrong, hash)
	if err != nil {
		t.Fatal(err)
	}

	if match {
		t.Errorf(`CheckPasswordHash("xyz", hash) = %v, nil, want false, nil`, match)
	}
}

func TestCheckPasswordHashInvalid(t *testing.T) {
	match, err := auth.CheckPasswordHash("abc", "invalid hash")
	if err == nil {
		t.Errorf(`CheckPasswordHash("abc", "invalid hash") = %v, nil, want non-nil error`, match)
	}
}
