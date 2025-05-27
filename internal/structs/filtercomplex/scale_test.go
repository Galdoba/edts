package filtercomplex

import (
	"testing"
)

func TestScale_String(t *testing.T) {
	noScale := NewScale(NoScale())
	sc1 := NewScale(With_Width(1920))
	tests := []struct {
		name string
		sc   *Scale
		want string
	}{
		{
			name: "no scale",
			sc:   &noScale,
			want: "",
		}, // TODO: Add test cases.
		{
			name: "scale height",
			sc:   &sc1,
			want: "scale=1920:0",
		}, // TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.sc.String(); got != tt.want {
				t.Errorf("Scale.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
