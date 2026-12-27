package pdf

import (
	"errors"
	"testing"
)

func TestUnsupportedEncryptionCountsAsProtected(t *testing.T) {
	if err := error(encryptionError("this PDF uses an unsupported encryption version (V=9)")); !errors.Is(err, ErrPassword) {
		t.Fatal("callers cannot tell that the file must be decrypted first")
	}
}
