package filtercomplex

import (
	"fmt"
	"strings"
)

type FilterComplex struct {
	Statements []FC_Statement
}

type FC_Statement struct {
	inMap   []string
	outMap  []string
	filters []fmt.Stringer
}

func WithFilterCalls(calls ...FilterCall) *FilterComplex {
	fc := FilterComplex{}
	newCaller()
	for _, modify := range calls {
		modify(defaultCaller)
	}
	fc.addStatement([]string{"[unmapped_video_in]"}, []string{"[unmapped_video_out]"},
		defaultCaller.filter[fv_Subtitle],
		defaultCaller.filter[fv_Crop],
		defaultCaller.filter[fv_Scale],
		defaultCaller.filter[fv_Setsar],
		defaultCaller.filter[fv_Unsharp],
		defaultCaller.filter[fv_Pad],
		defaultCaller.filter[fv_Split],
	)
	fc.addStatement([]string{"[unmapped_audio_in]"}, []string{"[unmapped_audio_out]"},
		defaultCaller.filter[fa_Amerge],
		defaultCaller.filter[fa_Aresample],
		defaultCaller.filter[fa_Atempo],
		defaultCaller.filter[fa_Asplit],
	)
	return &fc
}

//scale=1920:-2,setsar=1/1,unsharp=3:3:0.3:3:3:0,pad=1920:1080:-1:-1

func (fc *FilterComplex) String() string {
	s := ""
	if len(fc.Statements) == 0 {
		return s
	}
	for _, statement := range fc.Statements {
		switch statement.String() {
		case "":
			continue
		default:
			s += statement.String() + "; "
		}
	}
	return strings.TrimSuffix(s, "; ")
}

func (fs *FC_Statement) String() string {
	s := ""
	if len(fs.filters) == 0 {
		return s
	}
	for _, in := range fs.inMap {
		s += in
	}
	for _, f := range fs.filters {
		if f.String() == "" {
			continue
		}
		s += f.String() + ","
	}
	s = strings.TrimSuffix(s, ",")
	for _, out := range fs.outMap {
		s += out
	}
	return s
}

func (fc *FilterComplex) addStatement(in, out []string, stringers ...fmt.Stringer) {
	statement := FC_Statement{
		inMap:  in,
		outMap: out,
	}
	for _, stringer := range stringers {
		if stringer == nil {
			continue
		}
		if stringer.String() == "" {
			continue
		}
		statement.filters = append(statement.filters, stringer)
	}
	fc.Statements = append(fc.Statements, statement)
}
