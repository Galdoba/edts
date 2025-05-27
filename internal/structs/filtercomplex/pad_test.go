package filtercomplex

import "testing"

func TestPad_String(t *testing.T) {
	pad1 := NewPad(HD_Centered())
	tests := []struct {
		name string
		p    *Pad
		want string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.String(); got != tt.want {
				t.Errorf("Pad.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
