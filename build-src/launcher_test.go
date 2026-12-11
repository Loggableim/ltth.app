package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test shouldCheckForUpdates rate limiting
func TestShouldCheckForUpdates(t *testing.T) {
	// Isolated launcher directory instead of the test executable directory
	exeDir := t.TempDir()

	// First check should return true (no previous check)
	if !shouldCheckForUpdatesIn(exeDir) {
		t.Error("First check should return true")
	}

	// Write recent check time
	checkFile := filepath.Join(exeDir, updateCheckFile)
	if err := os.MkdirAll(filepath.Dir(checkFile), 0755); err != nil {
		t.Fatalf("Failed to create runtime directory: %v", err)
	}
	recentTime := time.Now().Add(-1 * time.Hour).Format(time.RFC3339)
	if err := os.WriteFile(checkFile, []byte(recentTime), 0644); err != nil {
		t.Fatalf("Failed to write check file: %v", err)
	}

	// Should return false (recent check)
	if shouldCheckForUpdatesIn(exeDir) {
		t.Error("Should return false for recent check (< 24h)")
	}

	// Write old check time (25 hours ago)
	oldTime := time.Now().Add(-25 * time.Hour).Format(time.RFC3339)
	if err := os.WriteFile(checkFile, []byte(oldTime), 0644); err != nil {
		t.Fatalf("Failed to write check file: %v", err)
	}

	// Should return true (old check)
	if !shouldCheckForUpdatesIn(exeDir) {
		t.Error("Should return true for old check (> 24h)")
	}
}

// Test updateLastCheckTime
func TestUpdateLastCheckTime(t *testing.T) {
	// Isolated launcher directory instead of the test executable directory
	exeDir := t.TempDir()

	// Update check time
	updateLastCheckTimeIn(exeDir)

	// Verify file was created
	checkFile := filepath.Join(exeDir, updateCheckFile)
	if _, err := os.Stat(checkFile); os.IsNotExist(err) {
		t.Error("Check file was not created")
		return
	}

	// Verify content is a valid timestamp
	data, err := os.ReadFile(checkFile)
	if err != nil {
		t.Fatalf("Failed to read check file: %v", err)
	}

	if _, err := time.Parse(time.RFC3339, string(data)); err != nil {
		t.Errorf("Check file content is not a valid RFC3339 timestamp: %v", err)
	}

	// A fresh timestamp must suppress the next update check
	if shouldCheckForUpdatesIn(exeDir) {
		t.Error("Should return false directly after recording a check")
	}
}

// ============================================
// Tests for GitHub Releases functionality
// ============================================

// Test compareVersions semantic version comparison
func TestCompareVersions(t *testing.T) {
	tests := []struct {
		v1       string
		v2       string
		expected int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"1.0.1", "1.0.0", 1},
		{"1.1.0", "1.0.9", 1},
		{"2.0.0", "1.9.9", 1},
		{"v1.0.0", "v1.0.0", 0},
		{"v1.2.3", "1.2.3", 0},
		{"1.0.0", "v1.0.0", 0},
		{"1.0.0-beta", "1.0.0", 0}, // Pre-release tags are ignored
		{"1.0", "1.0.0", 0},
		{"1", "1.0.0", 0},
	}

	for _, test := range tests {
		result := compareVersions(test.v1, test.v2)
		if result != test.expected {
			t.Errorf("compareVersions(%q, %q) = %d, expected %d",
				test.v1, test.v2, result, test.expected)
		}
	}
}

// Test version write and read round trip
func TestVersionReadWrite(t *testing.T) {
	// Isolated launcher directory instead of the test executable directory
	exeDir := t.TempDir()
	versionFilePath := filepath.Join(exeDir, versionFile)

	testVersion := "v1.3.21"

	// The runtime directory does not exist yet and must be created on write
	if _, err := os.Stat(filepath.Dir(versionFilePath)); !os.IsNotExist(err) {
		t.Fatalf("Runtime directory should not exist before the first write: %v", err)
	}

	// Write version
	if err := writeLocalVersionTo(versionFilePath, testVersion); err != nil {
		t.Fatalf("Failed to write version: %v", err)
	}

	// Read version
	readVersion, err := readLocalVersion(versionFilePath)
	if err != nil {
		t.Fatalf("Failed to read version: %v", err)
	}

	// Compare
	if readVersion != testVersion {
		t.Errorf("Expected version %s, got %s", testVersion, readVersion)
	}
}
