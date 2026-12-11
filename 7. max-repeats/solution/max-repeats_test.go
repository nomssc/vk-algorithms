package solution

import (
	"testing"
)

func Test_MaxRepeats(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{
			name: "a has max repeats",
			s:    "adeuuuuio",
			want: 4,
		},
		{
			name: "b has max repeats",
			s:    "bbbbba",
			want: 5,
		},
		{
			name: "empty string",
			s:    "",
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaxRepeats(tt.s)
			if got != tt.want {
				t.Errorf("want %v, but got %v", tt.want, got)
			}
		})
	}
}
