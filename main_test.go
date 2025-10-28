package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAbs(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"positive number", 5, 5},
		{"negative number", -5, 5},
		{"zero", 0, 0},
		{"large positive", 1000000, 1000000},
		{"large negative", -1000000, 1000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := abs(tt.input)
			if result != tt.expected {
				t.Errorf("abs(%d) = %d; want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestSolvePart1(t *testing.T) {
	tests := []struct {
		name      string
		leftList  []int
		rightList []int
		expected  int
	}{
		{
			name:      "example from puzzle",
			leftList:  []int{3, 4, 2, 1, 3, 3},
			rightList: []int{4, 3, 5, 3, 9, 3},
			expected:  11,
		},
		{
			name:      "identical lists",
			leftList:  []int{1, 2, 3},
			rightList: []int{1, 2, 3},
			expected:  0,
		},
		{
			name:      "single pair",
			leftList:  []int{5},
			rightList: []int{10},
			expected:  5,
		},
		{
			name:      "empty lists",
			leftList:  []int{},
			rightList: []int{},
			expected:  0,
		},
		{
			name:      "all same value",
			leftList:  []int{5, 5, 5},
			rightList: []int{5, 5, 5},
			expected:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := solvePart1(tt.leftList, tt.rightList)
			if result != tt.expected {
				t.Errorf("solvePart1() = %d; want %d", result, tt.expected)
			}
		})
	}
}

func TestSolvePart2(t *testing.T) {
	tests := []struct {
		name      string
		leftList  []int
		rightList []int
		expected  int
	}{
		{
			name:      "example from puzzle",
			leftList:  []int{3, 4, 2, 1, 3, 3},
			rightList: []int{4, 3, 5, 3, 9, 3},
			expected:  31,
		},
		{
			name:      "no matches",
			leftList:  []int{1, 2, 3},
			rightList: []int{4, 5, 6},
			expected:  0,
		},
		{
			name:      "all match once",
			leftList:  []int{1, 2, 3},
			rightList: []int{1, 2, 3},
			expected:  6, // 1*1 + 2*1 + 3*1
		},
		{
			name:      "multiple occurrences",
			leftList:  []int{5, 5},
			rightList: []int{5, 5, 5},
			expected:  30, // 5*3 + 5*3
		},
		{
			name:      "empty lists",
			leftList:  []int{},
			rightList: []int{},
			expected:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := solvePart2(tt.leftList, tt.rightList)
			if result != tt.expected {
				t.Errorf("solvePart2() = %d; want %d", result, tt.expected)
			}
		})
	}
}

func TestReadInput(t *testing.T) {
	tests := []struct {
		name          string
		fileContent   string
		expectedLeft  []int
		expectedRight []int
		expectError   bool
	}{
		{
			name:          "valid input",
			fileContent:   "3   4\n4   3\n2   5\n",
			expectedLeft:  []int{3, 4, 2},
			expectedRight: []int{4, 3, 5},
			expectError:   false,
		},
		{
			name:          "with empty lines",
			fileContent:   "3   4\n\n4   3\n",
			expectedLeft:  []int{3, 4},
			expectedRight: []int{4, 3},
			expectError:   false,
		},
		{
			name:          "single pair",
			fileContent:   "10   20\n",
			expectedLeft:  []int{10},
			expectedRight: []int{20},
			expectError:   false,
		},
		{
			name:          "empty file",
			fileContent:   "",
			expectedLeft:  []int{},
			expectedRight: []int{},
			expectError:   false,
		},
		{
			name:          "invalid number",
			fileContent:   "3   abc\n",
			expectedLeft:  nil,
			expectedRight: nil,
			expectError:   true,
		},
		{
			name:          "extra whitespace",
			fileContent:   "  10     20  \n",
			expectedLeft:  []int{10},
			expectedRight: []int{20},
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file
			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "input.txt")
			err := os.WriteFile(tmpFile, []byte(tt.fileContent), 0600)
			if err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			// Test readInput
			leftList, rightList, err := readInput(tmpFile)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Compare results
			if len(leftList) != len(tt.expectedLeft) {
				t.Errorf("Left list length = %d; want %d", len(leftList), len(tt.expectedLeft))
				return
			}

			for i := range leftList {
				if leftList[i] != tt.expectedLeft[i] {
					t.Errorf("Left list[%d] = %d; want %d", i, leftList[i], tt.expectedLeft[i])
				}
			}

			if len(rightList) != len(tt.expectedRight) {
				t.Errorf("Right list length = %d; want %d", len(rightList), len(tt.expectedRight))
				return
			}

			for i := range rightList {
				if rightList[i] != tt.expectedRight[i] {
					t.Errorf("Right list[%d] = %d; want %d", i, rightList[i], tt.expectedRight[i])
				}
			}
		})
	}
}

func TestReadInputFileNotFound(t *testing.T) {
	_, _, err := readInput("/nonexistent/file.txt")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}
