package checks

import (
	"os"
	"strings"
	"testing"
)

func TestReadSecretRejectsGroupReadableFile(t *testing.T) {
	path := writeSecretFile(t, 0o640)

	_, err := ReadSecret(path)

	if err == nil {
		t.Fatal("ReadSecret error = nil, want permissions error")
	}
	if !strings.Contains(err.Error(), "too permissive") {
		t.Fatalf("ReadSecret error = %q, want too permissive", err)
	}
}

func TestReadSecretRejectsWorldReadableFile(t *testing.T) {
	path := writeSecretFile(t, 0o644)

	_, err := ReadSecret(path)

	if err == nil {
		t.Fatal("ReadSecret error = nil, want permissions error")
	}
	if !strings.Contains(err.Error(), "too permissive") {
		t.Fatalf("ReadSecret error = %q, want too permissive", err)
	}
}

func TestReadSecretAllowsOwnerOnlyFile(t *testing.T) {
	path := writeSecretFile(t, 0o600)

	secret, err := ReadSecret(path)

	if err != nil {
		t.Fatalf("ReadSecret error = %v, want nil", err)
	}
	if secret != "secret-value" {
		t.Fatalf("ReadSecret = %q, want secret-value", secret)
	}
}

func writeSecretFile(t *testing.T, mode os.FileMode) string {
	t.Helper()
	path := t.TempDir() + "/secret"
	if err := os.WriteFile(path, []byte("secret-value\n"), mode); err != nil {
		t.Fatalf("write secret: %v", err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod secret: %v", err)
	}
	return path
}
