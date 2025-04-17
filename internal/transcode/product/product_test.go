package product

import (
	"fmt"
	"testing"
)

func TestNewFilm(t *testing.T) {
	f, err := NewFilm(
		WithVideo(
			NewVideo(1980, 1280,
				WithHardsub(NewHardsub("hardsubFile.srt", WithMarginV(15))),
				WithProxy(true),
			),
		),
		WithAudio(
			NewAudio(30, 30.5, WithSourceNumbers([]int{0}), WithSourcePositions([]int{1})),
		),
	)

	if err == nil {
		fmt.Println(f)
	}
	fmt.Println("")
	fmt.Println(f.ToFilterComplex().String())

}
