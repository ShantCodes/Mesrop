package dictionary

import (
	"os"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  word  ", "word"},
		{"word\n", "word"},
		{"  ", ""},
		{"word1\nword2", "word1\nword2"},
	}

	for _, tt := range tests {
		if got := Normalize(tt.input); got != tt.expected {
			t.Errorf("Normalize(\"%s\") = \"%s\", want \"%s\"", tt.input, got, tt.expected)
		}
	}
}

func TestDictionary_Load(t *testing.T) {
	// Create a temporary file for testing
	tmpFile, err := os.CreateTemp("", "dict_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	content := `word1
word2
  word3
word1
word4
`
	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	d := New()
	err = d.Load(tmpFile.Name())
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	// Verify contents
	if !d.Contains("word1") {
		t.Errorf("expected to contain word1")
	}
	if !d.Contains("word2") {
		t.Errorf("expected to contain word2")
	}
	if !d.Contains("word3") {
		t.Errorf("expected to contain word3")
	}
	if d.Contains("word5") {
		t.Errorf("expected not to contain word5")
	}
}

func TestDictionary_Contains(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "dict_test_2")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	content := `word1
word2
`
	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	d := New()
	d.Load(tmpFile.Name())

	if !d.Contains("word1") {
		t.Error("expected to contain word1")
	}
	if d.Contains("word3") {
		t.Error("expected not to contain word3")
	}
}

func TestDictionary_LoadMissingFile(t *testing.T) {
	d := New()
	err := d.Load("non_existent_file")
	if err == nil {
		t.Error("expected error when loading non-existent file")
	}
}
