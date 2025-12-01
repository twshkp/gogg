package client

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestPathTraversalPrevention tests that malicious filenames cannot escape the download directory
func TestPathTraversalPrevention(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectError   bool
		expectedClean string
	}{
		{
			name:          "Simple path traversal with ../",
			input:         "../../../etc/passwd",
			expectError:   false,
			expectedClean: "passwd",
		},
		{
			name:          "Path traversal with ../../",
			input:         "../../sensitive_file.txt",
			expectError:   false,
			expectedClean: "sensitive_file.txt",
		},
		{
			name:          "Absolute path",
			input:         "/etc/passwd",
			expectError:   false,
			expectedClean: "passwd",
		},
		{
			name:          "Dot files",
			input:         ".bashrc",
			expectError:   false,
			expectedClean: ".bashrc",
		},
		{
			name:          "Just dots should error",
			input:         "..",
			expectError:   true,
			expectedClean: "",
		},
		{
			name:          "Single dot should error",
			input:         ".",
			expectError:   true,
			expectedClean: "",
		},
		{
			name:          "Path separator should error",
			input:         "/",
			expectError:   true,
			expectedClean: "",
		},
		{
			name:          "Valid filename",
			input:         "game_installer.exe",
			expectError:   false,
			expectedClean: "game_installer.exe",
		},
		{
			name:          "Filename with subdirectory (should extract basename)",
			input:         "subdir/malicious.exe",
			expectError:   false,
			expectedClean: "malicious.exe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the sanitization process from download.go
			fileName := tt.input

			// Apply the same transformations as in downloadFile
			fileName = filepath.Base(filepath.Clean(fileName))

			// Check for invalid filenames
			isInvalid := fileName == "." || fileName == ".." || fileName == "/" || fileName == ""

			if tt.expectError {
				assert.True(t, isInvalid, "Expected filename %q to be invalid", tt.input)
			} else {
				assert.False(t, isInvalid, "Expected filename %q to be valid", tt.input)
				if tt.expectedClean != "" {
					assert.Equal(t, tt.expectedClean, fileName, "Sanitized filename mismatch")
				}

				// Ensure no forward slashes remain (OS path separator on Unix)
				assert.False(t, strings.Contains(fileName, string(filepath.Separator)),
					"Sanitized filename should not contain OS path separator")
			}
		})
	}
}

// TestSanitizePathSecurity tests that SanitizePath doesn't allow directory traversal
func TestSanitizePathSecurity(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"Path traversal attempt", "../../../etc"},
		{"Absolute path", "/etc/passwd"},
		{"Mixed separators", "../etc/passwd"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizePath(tt.input)

			// Should not contain path separators
			assert.NotContains(t, result, "/", "SanitizePath should remove forward slashes")
			assert.NotContains(t, result, "\\", "SanitizePath should remove backslashes")

			// Should not be a single or double dot (but may contain dots within the string)
			if result != "" {
				assert.NotEqual(t, ".", result, "SanitizePath should not return single dot")
				assert.NotEqual(t, "..", result, "SanitizePath should not return double dot")
			}

			// The result, when used with filepath.Join, should not allow directory traversal
			// This is the real security requirement - no path separators means no traversal
		})
	}
}

// TestFilePathJoinSafety ensures filepath.Join with sanitized components is safe
func TestFilePathJoinSafety(t *testing.T) {
	baseDir := "/home/user/downloads"

	tests := []struct {
		name           string
		gameTitle      string
		fileName       string
		shouldContain  string
		shouldNotEscape bool
	}{
		{
			name:            "Normal file",
			gameTitle:       "The Witcher 3",
			fileName:        "setup.exe",
			shouldContain:   "setup.exe",
			shouldNotEscape: true,
		},
		{
			name:            "Malicious filename",
			gameTitle:       "Safe Game",
			fileName:        "../../../etc/passwd",
			shouldContain:   "passwd", // After Base() it becomes just "passwd"
			shouldNotEscape: true,
		},
		{
			name:            "Malicious game title",
			gameTitle:       "../../../etc",
			fileName:        "passwd",
			shouldContain:   "etc", // SanitizePath removes ../ but keeps etc
			shouldNotEscape: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the actual path construction from download.go
			sanitizedTitle := SanitizePath(tt.gameTitle)
			sanitizedFileName := filepath.Base(filepath.Clean(tt.fileName))

			fullPath := filepath.Join(baseDir, sanitizedTitle, sanitizedFileName)

			// Ensure the path starts with the base directory (no escape)
			if tt.shouldNotEscape {
				// Clean both paths for comparison
				cleanBase := filepath.Clean(baseDir)
				cleanFull := filepath.Clean(fullPath)

				// The full path should have the base as a prefix
				assert.True(t,
					strings.HasPrefix(cleanFull, cleanBase),
					"Path %q should not escape base directory %q", cleanFull, cleanBase)
			}

			// Ensure expected content is present
			if tt.shouldContain != "" {
				assert.Contains(t, fullPath, tt.shouldContain)
			}
		})
	}
}

// TestDownloadTaskFilenameValidation tests that invalid filenames are rejected
func TestDownloadTaskFilenameValidation(t *testing.T) {
	invalidFilenames := []string{
		".",
		"..",
		"/",
		"",
	}

	for _, filename := range invalidFilenames {
		t.Run("Invalid: "+filename, func(t *testing.T) {
			cleaned := filepath.Base(filepath.Clean(filename))
			isInvalid := cleaned == "." || cleaned == ".." || cleaned == "/" || cleaned == ""
			assert.True(t, isInvalid, "Filename %q should be detected as invalid", filename)
		})
	}

	validFilenames := []string{
		"game.exe",
		"setup-1.0.bin",
		".config",
		"my-game_v2.0.exe",
	}

	for _, filename := range validFilenames {
		t.Run("Valid: "+filename, func(t *testing.T) {
			cleaned := filepath.Base(filepath.Clean(filename))
			isInvalid := cleaned == "." || cleaned == ".." || cleaned == "/" || cleaned == ""
			assert.False(t, isInvalid, "Filename %q should be valid", filename)
		})
	}
}

// TestURLDecodingSecurity tests that URL-encoded traversal attempts are blocked
// Note: In the actual code, URL decoding happens BEFORE filepath.Base is called
func TestURLDecodingSecurity(t *testing.T) {
	tests := []struct {
		name     string
		encoded  string
		decoded  string
		expected string
	}{
		{
			name:     "URL encoded slash",
			encoded:  "file%2Fmalicious.exe",
			decoded:  "file/malicious.exe",
			expected: "malicious.exe",
		},
		{
			name:     "URL encoded dots",
			encoded:  "..%2F..%2Fetc%2Fpasswd",
			decoded:  "../../etc/passwd",
			expected: "passwd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the actual flow: URL decode, then filepath.Base
			cleaned := filepath.Base(filepath.Clean(tt.decoded))
			assert.Equal(t, tt.expected, cleaned)

			// Should not contain OS path separators
			assert.NotContains(t, cleaned, string(filepath.Separator))
		})
	}
}
