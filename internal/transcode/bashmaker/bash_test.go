package bashmaker

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/Galdoba/edts/internal/transcode"
)

func TestProductRequest_GenerateBashScript(t *testing.T) {
	bt, err := os.ReadFile(`c:\Users\pemaltynov\go\src\github.com\Galdoba\edts\internal\transcode\bashmaker\Snova_kartoshka_31.01.2026.json`)
	fmt.Println(err)
	//	fmt.Println(string(bt))
	prj := transcode.Project{}
	err = json.Unmarshal(bt, &prj)
	if err != nil {
		fmt.Println(err)
		panic(0)
	}
	txt, errS := GenerateBashScript(&prj, 0)
	fmt.Println(errS)
	fmt.Println(txt)

}
