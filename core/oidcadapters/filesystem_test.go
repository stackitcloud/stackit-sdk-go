package oidcadapters

import (
	"context"
	"os"
	"testing"
)

func TestReadMissingFileFromFileSystem(t *testing.T) {
	_, err := ReadJWTFromFileSystem("/path/to/nonexistent/file.token")(context.Background())
	if err == nil {
		t.Fatalf("Reading JWT from file system must fail")
	}
}

func TestReadJWTFromFileSystem(t *testing.T) {
	const validJwt = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30" // nolint:gosec // This is a fake token for testing purposes only

	tests := []struct {
		name      string
		token     string
		wantToken string
		wantErr   bool
	}{
		{
			name:      "Valid JWT",
			token:     validJwt,
			wantToken: validJwt,
			wantErr:   false,
		},
		{
			name:      "Invalid JWT",
			token:     "invalid random content",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Valid JWT with line break (LF)",
			token:     validJwt + "\n",
			wantToken: validJwt,
			wantErr:   false,
		},
		{
			name:      "Valid JWT with line break (CRLF)",
			token:     validJwt + "\r\n",
			wantToken: validJwt,
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := os.CreateTemp("", "*.token")
			if err != nil {
				t.Fatalf("Creating temporary file: %s", err)
			}
			defer func() {
				if err := os.Remove(file.Name()); err != nil {
					t.Fatalf("Removing temporary file: %s", err)
				}
			}()
			_ = file.Close()

			err = os.WriteFile(file.Name(), []byte(tt.token), os.ModeAppend)
			if err != nil {
				t.Fatalf("Writing temporary file: %s", err)
			}

			token, err := ReadJWTFromFileSystem(file.Name())(context.Background())
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Reading JWT from file system: expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("Reading JWT from file system: %s", err)
			}

			if token != tt.wantToken {
				t.Fatalf("Reading JWT from file system: expected %q, got %q", tt.wantToken, token)
			}
		})
	}
}
