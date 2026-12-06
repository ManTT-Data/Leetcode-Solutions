package string_problems

import "testing"

func TestCharacterReplacement(t *testing.T) {
	tests := []struct {
		name string
		s    string
		k    int
		want int
	}{
		{
			name: "Example 1: ABAB, k = 2",
			s:    "ABAB",
			k:    2,
			want: 4,
		},
		{
			name: "Example 2: AABABBA, k = 1",
			s:    "AABABBA",
			k:    1,
			want: 4,
		},
		{
			name: "No replacements allowed k = 0",
			s:    "AAABBC",
			k:    0,
			want: 3,
		},
		{
			name: "Replace entire string k >= len(s)",
			s:    "ABCD",
			k:    4,
			want: 4,
		},
		{
			name: "Single character",
			s:    "Z",
			k:    0,
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := characterReplacement(tt.s, tt.k)
			if got != tt.want {
				t.Errorf("characterReplacement(%q, %d) = %d; want %d", tt.s, tt.k, got, tt.want)
			}
		})
	}
}
