package auth_test

import (
	"github.com/algacyrjunior/chirpy/internal/auth"
	"testing"
)

func TestCheckPasswordHash(t *testing.T) {
	// First, we need to create some hashed passwords for testing
	password1 := "correctPassword123!"
	password2 := "anotherPassword456!"
	hash1, _ := auth.HashPassword(password1)
	hash2, _ := auth.HashPassword(password2)

	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		password string
		hash     string
		want     bool
		wantErr  bool
	}{
		{
			name:     "Correct password",
			password: password1,
			hash:     hash1,
			want:     true,
			wantErr:  false,
		},
		{
			name:     "Incorrect password",
			password: "wrongPassword",
			hash:     hash1,
			want:     false,
			wantErr:  false,
		},
		{
			name:     "Empty password",
			password: "",
			hash:     hash1,
			want:     false,
			wantErr:  false,
		},
		{
			name:     "Invalid hash",
			password: password1,
			hash:     "invalidhash",
			want:     false,
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := auth.CheckPasswordHash(tt.password, tt.hash)
			if err != nil {
				if !tt.wantErr {
					t.Errorf("CheckPasswordHash() failed: %v", err)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("CheckPasswordHash() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("CheckPasswordHash() = %v, want %v", got, tt.want)
			}
		})
	}
}
