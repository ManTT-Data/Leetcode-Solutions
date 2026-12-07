package string_problems

import "testing"

func TestCheckInclusion(t *testing.T) {
	tests := []struct {
		name string
		s1   string
		s2   string
		want bool
	}{
		{
			name: "Example 1: s1 = ab, s2 = eidbaooo",
			s1:   "ab",
			s2:   "eidbaooo",
			want: true,
		},
		{
			name: "Example 2: s1 = ab, s2 = eidboaoo",
			s1:   "ab",
			s2:   "eidboaoo",
			want: false,
		},
		{
			name: "s1 longer than s2",
			s1:   "abcd",
			s2:   "ab",
			want: false,
		},
		{
			name: "Permutation at very end of s2",
			s1:   "adc",
			s2:   "dcda",
			want: true,
		},
		{
			name: "Exact match",
			s1:   "hello",
			s2:   "oellh",
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkInclusion(tt.s1, tt.s2)
			if got != tt.want {
				t.Errorf("checkInclusion(%q, %q) = %v; want %v", tt.s1, tt.s2, got, tt.want)
			}
		})
	}
}
