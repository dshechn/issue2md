package model

import "testing"

func TestReactionsTotal(t *testing.T) {
	tests := []struct {
		name string
		r    Reactions
		want int
	}{
		{
			name: "全零",
			r:    Reactions{},
			want: 0,
		},
		{
			name: "单项 ThumbsUp",
			r:    Reactions{ThumbsUp: 12},
			want: 12,
		},
		{
			name: "两项求和 ThumbsUp+Hooray",
			r:    Reactions{ThumbsUp: 12, Hooray: 3},
			want: 15,
		},
		{
			name: "全部八项各 1",
			r: Reactions{
				ThumbsUp:   1,
				ThumbsDown: 1,
				Laugh:      1,
				Hooray:     1,
				Confused:   1,
				Heart:      1,
				Rocket:     1,
				Eyes:       1,
			},
			want: 8,
		},
		{
			name: "混合数值",
			r: Reactions{
				ThumbsUp: 5,
				Heart:    10,
				Rocket:   2,
				Eyes:     3,
			},
			want: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Total(); got != tt.want {
				t.Errorf("Total() = %d, want %d", got, tt.want)
			}
		})
	}
}
