package crypto

import (
	"bytes"
	"testing"
)

func TestCompress(t *testing.T) {
	data := []byte("hello world this is test data for compression")
	compressed, err := Compress(data)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	if len(compressed) == 0 {
		t.Fatal("compressed data is empty")
	}

	if bytes.Equal(compressed, data) {
		t.Fatal("compressed data should not equal original")
	}
}

func TestDecompress(t *testing.T) {
	original := []byte("hello world this is test data for decompression")
	compressed, err := Compress(original)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	decompressed, err := Decompress(compressed)
	if err != nil {
		t.Fatalf("Decompress failed: %v", err)
	}

	if !bytes.Equal(original, decompressed) {
		t.Fatal("decompressed data does not match original")
	}
}

func TestCompressEmpty(t *testing.T) {
	compressed, err := Compress([]byte{})
	if err != nil {
		t.Fatalf("Compress empty failed: %v", err)
	}

	decompressed, err := Decompress(compressed)
	if err != nil {
		t.Fatalf("Decompress empty failed: %v", err)
	}

	if len(decompressed) != 0 {
		t.Fatal("decompressed empty data should be empty")
	}
}

func TestCompressLarge(t *testing.T) {
	data := make([]byte, 1024*1024)
	for i := range data {
		data[i] = byte(i % 256)
	}

	compressed, err := Compress(data)
	if err != nil {
		t.Fatalf("Compress large failed: %v", err)
	}

	decompressed, err := Decompress(compressed)
	if err != nil {
		t.Fatalf("Decompress large failed: %v", err)
	}

	if !bytes.Equal(data, decompressed) {
		t.Fatal("large data roundtrip failed")
	}
}

func TestDecompressInvalid(t *testing.T) {
	_, err := Decompress([]byte("not compressed data"))
	if err == nil {
		t.Fatal("expected error for invalid compressed data")
	}
}

func TestEncryptDecryptChunk(t *testing.T) {
	t.Setenv("ENCRYPTION_KEY", "test-encryption-key-for-testing")

	original := []byte("sensitive data to encrypt and decrypt")
	userID := "testuser123"

	encrypted, err := EncryptChunk(original, userID)
	if err != nil {
		t.Fatalf("EncryptChunk failed: %v", err)
	}

	if len(encrypted) == 0 {
		t.Fatal("encrypted data is empty")
	}

	decrypted, err := DecryptChunk(encrypted, userID)
	if err != nil {
		t.Fatalf("DecryptChunk failed: %v", err)
	}

	if !bytes.Equal(original, decrypted) {
		t.Fatal("decrypted data does not match original")
	}
}

func TestEncryptDecryptDifferentUser(t *testing.T) {
	t.Setenv("ENCRYPTION_KEY", "test-encryption-key-for-testing")

	original := []byte("data for user A")
	encrypted, err := EncryptChunk(original, "userA")
	if err != nil {
		t.Fatalf("EncryptChunk failed: %v", err)
	}

	_, err = DecryptChunk(encrypted, "userB")
	if err == nil {
		t.Fatal("expected error when decrypting with different user")
	}
}

func TestCompressDecompressRoundtrip(t *testing.T) {
	samples := []string{
		"",
		"a",
		"hello",
		"the quick brown fox jumps over the lazy dog",
		"a\nb\nc\n",
		"  spaces  ",
	}

	for _, s := range samples {
		compressed, err := Compress([]byte(s))
		if err != nil {
			t.Fatalf("Compress(%q) failed: %v", s, err)
		}

		decompressed, err := Decompress(compressed)
		if err != nil {
			t.Fatalf("Decompress(%q) failed: %v", s, err)
		}

		if string(decompressed) != s {
			t.Fatalf("roundtrip mismatch for %q: got %q", s, string(decompressed))
		}
	}
}
