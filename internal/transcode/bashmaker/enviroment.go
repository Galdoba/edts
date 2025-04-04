package bashmaker

import "github.com/Galdoba/edts/internal/masterconfig"

type Enviroment struct {
	DIR_IN          string
	DIR_IN_PROGRESS string
	DIR_DONE        string
	DIR_EDIT        string
	DIR_ARCHIVE     string
}

var Env = Enviroment{}

func SetEnviroment() {
	mcfg, err := masterconfig.Read()
	if err != nil {
		panic(err.Error())
	}
	Env.DIR_IN = mcfg.Global_Paths[masterconfig.Path_EDTS_IN]
	Env.DIR_IN_PROGRESS = mcfg.Global_Paths[masterconfig.Path_EDTS_PROCESS]
	Env.DIR_DONE = mcfg.Global_Paths[masterconfig.Path_EDTS_DONE]
	Env.DIR_EDIT = mcfg.Global_Paths[masterconfig.Path_EDTS_OUT]
	Env.DIR_ARCHIVE = mcfg.Global_Paths[masterconfig.Path_EDTS_ARCHIVE]
}
