package scriptwriter

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/Galdoba/edts/internal/transcode"
)

func TestNew(t *testing.T) {
	bt, err := os.ReadFile(`c:\Users\pemaltynov\go\src\github.com\Galdoba\edts\internal\transcode\bashmaker\Snova_kartoshka_31.01.2026.json`)
	fmt.Println(err)
	//	fmt.Println(string(bt))
	prj := transcode.Project{}
	err = json.Unmarshal(bt, &prj)
	if err != nil {
		fmt.Println(err)
		panic(0)
	}
	sc, err := New(&prj, 0)
	fmt.Println(err)
	fmt.Println(sc.Commands["video"])
	fmt.Println("==============")
	fmt.Println(sc.Commands["audio"])

}
