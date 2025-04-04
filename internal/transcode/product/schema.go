package product

import (
	"fmt"
	"strings"
)

type TargetSchema struct {
	Video []string
	Audio []int
	Subs  int
	HSub  string
	Notes []string
}

func (sc *TargetSchema) String() string {
	s := ""
	switch len(sc.Video) {
	case 0:
	default:
		s += "V"
		for _, vid := range sc.Video {
			s += vid
		}
		s += ":"
	}
	switch len(sc.Audio) {
	case 0:
	default:
		s += "A"
		for _, aud := range sc.Audio {
			s += fmt.Sprintf("%v", aud)
		}
		s += ":"
	}
	switch sc.Subs {
	case 0:
	default:
		s += "S" + fmt.Sprintf("%v", sc.Subs) + ":"
	}
	if sc.HSub != "" {
		s += sc.HSub
	}
	s = strings.TrimSuffix(s, ":")
	return s
}

func (sc *TargetSchema) AudioType() string {
	s := ""
	switch len(sc.Audio) {
	case 0:
	default:
		s += "A"
		for _, aud := range sc.Audio {
			s += fmt.Sprintf("%v", aud)
		}
	}
	return s
}
