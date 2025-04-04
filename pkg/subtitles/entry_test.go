package subtitles

import (
	"fmt"
	"testing"
)

func TestLoadFile(t *testing.T) {
	st, err := LoadFile(`\\192.168.31.4\buffer\IN\hide\Vozvrashenie_tigra--FILM--Vozvrashenie_tigra_TIGER_3_SONGS_-_Copy.srt`)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(len(st.Content), "entries")
	fmt.Println(len(st.evaluationErrors), "errors")
	for e, err := range st.evaluationErrors {
		fmt.Println("error", e)
		fmt.Println(err)
	}
	st.Print()
	st.AddBlankEntries()
	st.Print()
}
