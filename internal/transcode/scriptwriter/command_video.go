package scriptwriter

import (
	"fmt"
	"strings"
)

type Command struct {
	declarations              []string
	initializations           []string
	filter_complex_mapping    mappings
	filter_complex_parameters []fc_params
	mappings                  map[string]string
	lines                     []string
}

func generateVideoCommand(sc *Script) string {
	cmd := Command{}
	cmd.declarations = append(cmd.declarations, fmt.Sprintf(`FILE="%v"`, sc.Parameters_Video.Source))
	cmd.declarations = append(cmd.declarations, fmt.Sprintf(`SIZE="%v"`, sc.Values[key_video_size]))
	cmd.declarations = append(cmd.declarations, fmt.Sprintf(`SCALE="%v"`, sc.Values[key_fc_scale]))
	cmd.declarations = append(cmd.declarations, fmt.Sprintf(`OUTBASE="%v"`, sc.Values[key_outbase]))
	cmd.declarations = append(cmd.declarations, fmt.Sprintf(`DESTINATION="%v"`, sc.Values[key_destination]))
	cmd.initializations = append(cmd.initializations, fmt.Sprintf(`fflite -r 25 -i ${FILE} \`))
	cmd.filter_complex_parameters = []fc_params{video_fc_param.withValue(sc.Values[key_fc_scale]).withValue("split=2")}
	cmd.filter_complex_mapping = video_mappings
	for _, d := range cmd.declarations {
		cmd.lines = append(cmd.lines, d)
	}
	cmd.lines = append(cmd.lines, "")
	for _, in := range cmd.initializations {
		cmd.lines = append(cmd.lines, in)
	}
	fc_line := ` -filter_complex "`
	for _, fcp := range cmd.filter_complex_parameters {
		fc_line += fmt.Sprintf(`[%v]%v`, fcp.map_in, strings.Join(fcp.values, ","))
		for _, out := range fcp.map_out {
			fc_line += fmt.Sprintf(`[%v]`, out)
		}
	}
	fc_line += `" \`
	cmd.lines = append(cmd.lines, fc_line)
	for key, val := range cmd.filter_complex_mapping.parameters {
		end := mappingEnd(key)
		cmd.lines = append(cmd.lines, fmt.Sprintf(`  -map "[%v]" %v %v \`, key, val, end))
	}
	last := len(cmd.lines) - 1
	cmd.lines[last] = strings.TrimSuffix(cmd.lines[last], `\`)
	for i := range cmd.lines {
		cmd.lines[i] = strings.ReplaceAll(cmd.lines[i], "-crf xx", sizeToCrf(sc.Values[key_video_size]))
		cmd.lines[i] = pathTranslator.translated(cmd.lines[i])
	}
	text := strings.Join(cmd.lines, "\n")
	return text
}

/*
FILE="_____________"
SCALE="____________"
DESTINATION="______"
OUTBASE="__________"
SIZE="HD"

fflite -r 25 -i ${FILE} \
-filter_complex "[0:v:0]${SCALE}split=2[video][video_pr]" \
  -map "[video]" -c:v libx264 -preset medium -crf 16 -pix_fmt yuv420p -g 0 -map_metadata -1 -map_chapters -1 ${DESTINATION}/${OUTBASE}${SIZE}.mp4  \
  -map "[video_pr]" -c:v libx264 -x264opts interlaced=1 -preset superfast -pix_fmt yuv420p  -b:v 2000k -maxrate 2000k -map_metadata -1 -map_chapters -1 ${DESTINATION}/${OUTBASE}${SIZE}_proxy.mp4  \

*/

type fc_params struct {
	map_in  string
	values  []string
	map_out []string
}

var video_fc_param = fc_params{
	map_in:  "0:v:0",
	map_out: []string{"video_out_1", "video_prx_1"},
}

func mappingEnd(key string) string {
	if strings.HasPrefix(key, "video_out") {
		return "${DESTINATION}${OUTBASE}_${SIZE}.mp4"
	}
	if strings.HasPrefix(key, "video_prx") {
		return "${DESTINATION}${OUTBASE}_${SIZE}_proxy.mp4"
	}
	return key + ".mp4"
}

func (fp fc_params) withValue(val string) fc_params {
	if val != "" {
		fp.values = append(fp.values, val)
	}
	return fp
}

type mappings struct {
	size       string
	parameters map[string]string
}

func sizeToCrf(s string) string {
	switch s {
	case "HD":
		return "-crf 16"
	}
	return "-crf xx"
}

var video_mappings = mappings{
	parameters: map[string]string{
		"video_out_1": "-c:v libx264 -preset medium -crf xx -pix_fmt yuv420p -g 0 -map_metadata -1 -map_chapters -1",
		"video_prx_1": "-c:v libx264 -x264opts interlaced=1 -preset superfast -pix_fmt yuv420p -b:v 2000k -maxrate 2000k -map_metadata -1 -map_chapters -1",
	},
}

type PathTranslator struct {
	paths map[string]string
}

var pathTranslator = PathTranslator{
	paths: map[string]string{
		`//192.168.31.4/buffer/IN/`: `/home/pemaltynov/IN/`,
		`//nas/ROOT/EDIT/`:          `/mnt/pemaltynov/ROOT/EDIT/`,
	},
}

func (pt *PathTranslator) translated(line string) string {
	for k, v := range pt.paths {
		line = strings.ReplaceAll(line, k, v)
	}
	return line
}
