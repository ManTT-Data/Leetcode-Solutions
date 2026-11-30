package string_problems

import (
	"reflect"
	"sort"
	"testing"
)

// normalizeGroups sắp xếp các phần tử trong mỗi nhóm và sắp xếp các nhóm để so sánh không phụ thuộc thứ tự.
func normalizeGroups(groups [][]string) [][]string {
	res := make([][]string, len(groups))
	for i, g := range groups {
		cp := make([]string, len(g))
		copy(cp, g)
		sort.Strings(cp)
		res[i] = cp
	}
	sort.Slice(res, func(i, j int) bool {
		if len(res[i]) != len(res[j]) {
			return len(res[i]) < len(res[j])
		}
		for k := 0; k < len(res[i]); k++ {
			if res[i][k] != res[j][k] {
				return res[i][k] < res[j][k]
			}
		}
		return false
	})
	return res
}

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name string
		strs []string
		want [][]string
	}{
		{
			name: "Example 1: standard anagram groups",
			strs: []string{"eat", "tea", "tan", "ate", "nat", "bat"},
			want: [][]string{{"bat"}, {"nat", "tan"}, {"ate", "eat", "tea"}},
		},
		{
			name: "Example 2: single empty string",
			strs: []string{""},
			want: [][]string{{""}},
		},
		{
			name: "Example 3: single character",
			strs: []string{"a"},
			want: [][]string{{"a"}},
		},
		{
			name: "Multiple empty strings and duplicates",
			strs: []string{"", "", "ab", "ba", "ab"},
			want: [][]string{{"", ""}, {"ab", "ab", "ba"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeGroups(groupAnagrams(tt.strs))
			want := normalizeGroups(tt.want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("groupAnagrams(%v) = %v; want %v", tt.strs, got, want)
			}
		})
	}
}
