package dynamicprogramming

import "testing"

func TestCoinChange(t *testing.T) {
	tests := []struct {
		name   string
		coins  []int
		amount int
		want   int
	}{
		{
			name:   "Example 1: coins [1, 2, 5], amount 11",
			coins:  []int{1, 2, 5},
			amount: 11,
			want:   3,
		},
		{
			name:   "Example 2: impossible coins [2], amount 3",
			coins:  []int{2},
			amount: 3,
			want:   -1,
		},
		{
			name:   "Example 3: amount 0",
			coins:  []int{1},
			amount: 0,
			want:   0,
		},
		{
			name:   "Greedy fails case: coins [1, 3, 4], amount 6",
			coins:  []int{1, 3, 4},
			amount: 6,
			want:   2,
		},
		{
			name:   "Large denomination larger than amount",
			coins:  []int{186, 419, 83, 408},
			amount: 6249,
			want:   20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := coinChange(tt.coins, tt.amount)
			if got != tt.want {
				t.Errorf("coinChange(%v, %d) = %d; want %d", tt.coins, tt.amount, got, tt.want)
			}
		})
	}
}
