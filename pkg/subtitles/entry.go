package subtitles

import (
	"fmt"

	"github.com/Galdoba/edts/pkg/edur"
)

type Entry struct {
	Id    int      `json:"id"`
	Start float64  `json:"start"`
	End   float64  `json:"end"`
	Text  []string `json:"text"`
}

type Subtitles struct {
	Dir     string  `json:"directory,omitempty"`
	Name    string  `json:"filename,omitempty"`
	Content []Entry `json:"content,omitempty"`
}

func (s *Subtitles) evaluate() []error {
	errors := []error{}
	ctrl := 0.0
	for i, entry := range s.Content {
		if entry.Id != i {
			errors = append(errors, fmt.Errorf("entry %v have id=%v", i+1, entry.Id))
		}
		startTime, err := edur.FromFloat64(entry.Start)
		if err != nil {
			errors = append(errors, fmt.Errorf("entry %v starttime: %v", i+1, err))
		}
		if startTime.SecondsTotal < ctrl {
			errors = append(errors, fmt.Errorf("entry %v starttime (%v) is less than control time: %v", i+1, entry.Start, ctrl))
		}
		ctrl = startTime.SecondsTotal

		endTime, err := edur.FromFloat64(entry.End)
		if err != nil {
			errors = append(errors, fmt.Errorf("entry %v endtime: %v", i+1, err))
		}
		if endTime.SecondsTotal < ctrl {
			errors = append(errors, fmt.Errorf("entry %v endTime (%v) is less than control time: %v", i+1, entry.Start, ctrl))
		}
		ctrl = endTime.SecondsTotal
		if len(entry.Text) < 1 {
			errors = append(errors, fmt.Errorf("entry %v have no text", i+1))
		}
	}
}
