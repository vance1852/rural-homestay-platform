package utils

import (
	"testing"
)

func TestHash(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty string",
			input: "",
			want:  "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:  "hello world",
			input: "hello world",
			want:  "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Hash(tt.input)
			if got != tt.want {
				t.Errorf("Hash() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHash_Deterministic(t *testing.T) {
	input := "test input"
	hash1 := Hash(input)
	hash2 := Hash(input)

	if hash1 != hash2 {
		t.Error("Hash should be deterministic")
	}
}

func TestHash_DifferentInputs(t *testing.T) {
	hash1 := Hash("input1")
	hash2 := Hash("input2")

	if hash1 == hash2 {
		t.Error("different inputs should produce different hashes")
	}
}

func TestHashBytes(t *testing.T) {
	input := []byte("test data")
	hash := HashBytes(input)

	if len(hash) != 64 {
		t.Errorf("hash length = %d, want 64", len(hash))
	}
}

func TestHashBytes_Deterministic(t *testing.T) {
	input := []byte("test data")
	hash1 := HashBytes(input)
	hash2 := HashBytes(input)

	if hash1 != hash2 {
		t.Error("HashBytes should be deterministic")
	}
}

func TestHashBytes_DifferentInputs(t *testing.T) {
	hash1 := HashBytes([]byte("data1"))
	hash2 := HashBytes([]byte("data2"))

	if hash1 == hash2 {
		t.Error("different inputs should produce different hashes")
	}
}
