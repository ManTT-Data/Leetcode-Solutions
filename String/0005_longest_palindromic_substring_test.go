package string_problems

import "testing"

func isPalindrome(s string) bool {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		if s[i] != s[j] {
			return false
		}
	}
	return true
}

func TestLongestPalindrome(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		wantLen int
	}{
		{
			name:    "Example 1: babad",
			s:       "babad",
			wantLen: 3,
		},
		{
			name:    "Example 2: cbbd",
			s:       "cbbd",
			wantLen: 2,
		},
		{
			name:    "Single character",
			s:       "a",
			wantLen: 1,
		},
		{
			name:    "Entire string is palindrome",
			s:       "racecar",
			wantLen: 7,
		},
		{
			name:    "All identical characters",
			s:       "aaaa",
			wantLen: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := longestPalindrome(tt.s)
			if len(got) != tt.wantLen || !isPalindrome(got) {
				t.Errorf("longestPalindrome(%q) = %q (len %d); want palindrome of len %d", tt.s, got, len(got), tt.wantLen)
			}
		})
	}
}
