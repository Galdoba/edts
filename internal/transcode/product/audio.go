package product

import (
	"fmt"
	"strings"
)

type Audio struct {
	SourceNumbers   []int
	SourcePositions []int
	DurationInitial float64
	DurationTarget  float64
	Language        string
	Layout          string
	Tag             string
	Proxy           bool
	aresample       int
}

func NewAudio(initialDur, targetDur float64, options ...AudioOption) Audio {
	a := defaultAudio()
	a.DurationInitial = initialDur
	a.DurationTarget = targetDur
	for _, set := range options {
		set(&a)
	}
	return a
}

func (a Audio) ToFilterComplex() *filterComplex {
	fc := newFC()
	mainKeys := []string{}
	for i := range a.SourceNumbers {
		mainKeys = append(mainKeys, fmt.Sprintf("%v:a:%v", a.SourceNumbers[i], a.SourcePositions[i]))
	}
	outs := []string{}
	outs = append(outs, strings.ToLower(fmt.Sprintf("a%v%v%v", a.Language, a.Layout, a.Tag+"_main")))
	fc.addStatement(newStatement(
		Keys(mainKeys...),
		Statement(fmt.Sprintf("aresample=%v", a.aresample)),
		Statement(fmt.Sprintf("atempo=(%v/%v)", a.DurationInitial, a.DurationTarget)),
		MapOutput(outs...),
	))
	if !a.Proxy {
		return fc
	}
	proxyKey := ""
	for i := range fc.statements[0].mapouts {
		fc.statements[0].mapouts[i] = strings.ReplaceAll(fc.statements[0].mapouts[i], "_main", "_presplit")
		proxyKey = fc.statements[0].mapouts[i]
	}
	fc.addStatement(newStatement(
		Keys(proxyKey),
		Statement("asplit=2"),
		MapOutput(
			strings.ToLower(fmt.Sprintf("a%v%v%v", a.Language, a.Layout, a.Tag+"_main")),
			strings.ToLower(fmt.Sprintf("a%v%v%v", a.Language, a.Layout, a.Tag+"_proxy")),
		),
	))
	return fc

}

type AudioOption func(*Audio)

func defaultAudio() Audio {
	return Audio{
		Language:  "RUS",
		Layout:    "51",
		aresample: 48000,
	}
}

func WithSourceNumbers(snums []int) AudioOption {
	return func(a *Audio) {
		a.SourceNumbers = snums
	}
}

func WithSourcePositions(sposs []int) AudioOption {
	return func(a *Audio) {
		a.SourcePositions = sposs
	}
}
