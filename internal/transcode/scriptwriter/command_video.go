package scriptwriter

import (
	"fmt"
	"strings"

	"github.com/Galdoba/edts/internal/transcode/product"
	"github.com/Galdoba/edts/pkg/edur"
	"github.com/Galdoba/edts/pkg/ump"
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

type fc_params struct {
	map_in  string
	values  []string
	map_out []string
}

var video_fc_param = fc_params{
	map_in:  "0:v:0",
	map_out: []string{"video_out_0", "video_prx_0"},
}

func mappingEnd(key string) string {
	if strings.HasPrefix(key, "video_out") {
		return "${DESTINATION}${OUTBASE}_${SIZE}.mp4"
	}
	if strings.HasPrefix(key, "video_prx") {
		return "${DESTINATION}${OUTBASE}_${SIZE}_proxy.mp4"
	}
	if strings.HasPrefix(key, "audio_out_0") {
		return "${DESTINATION}${OUTBASE}_${AUDIO_OUT_0}.m4a"
	}
	if strings.HasPrefix(key, "audio_prx_0") {
		return "${DESTINATION}${OUTBASE}_${AUDIO_OUT_0}_proxy.m4a"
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
		"video_out_0": "-c:v libx264 -preset medium -crf xx -pix_fmt yuv420p -g 0 -map_metadata -1 -map_chapters -1",
		"video_prx_0": "-c:v libx264 -x264opts interlaced=1 -preset superfast -pix_fmt yuv420p -b:v 2000k -maxrate 2000k -map_metadata -1 -map_chapters -1",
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

func collectVideoInfo(req *product.ProductRequest) *VideoInfo {
	vi := VideoInfo{}
	vi.Demands = make(map[string]string)
	dataCollected := false
	for _, sourceName := range req.SourceFiles {
		mp := ump.NewProfile()
		path := req.SourceDir + sourceName
		vi.Source = path
		vi.Err = mp.ConsumeFile(path)
		if vi.Err != nil {
			return &vi
		}
		for _, stream := range mp.Streams {
			if stream.Codec_type != ump.CODEC_TYPE_VIDEO {
				continue
			}
			if dataCollected {
				vi.Err = fmt.Errorf("multiple video streams found")
				return &vi
			}
			vi.FPS = stream.Fps()
			vi.InitialDuration = stream.DurationSeconds()
			vi.TargetDuration = calculateTargetDuration(vi.InitialDuration, vi.FPS)
			vi.Width = stream.Width
			vi.Height = stream.Height
			vi.Demands[key_fc_scale] = fc_scale(vi.Width, vi.Height)
			vi.Demands[key_video_size] = size(vi.Width, vi.Height)
			dataCollected = true
		}
	}
	return &vi
}

func emulateVideoInfo(initialDuration, fps float64) *VideoInfo {
	vi := VideoInfo{}
	vi.InitialDuration = initialDuration
	vi.FPS = fps
	vi.TargetDuration = calculateTargetDuration(vi.InitialDuration, vi.FPS)
	return &vi
}

func fc_scale(w, h int) string {
	if w == 1920 && h == 1080 {
		return ""
	}
	if isBetween(w, 1920, 2200) && isBetween(h, 800, 1200) {
		return "scale=1920:-2,setsar=1/1,unsharp=3:3:0.3:3:3:0,pad=1920:1080:-1:-1,"
	}
	return "##scale unknown##"
}

func size(w, h int) string {
	if isBetween(w, 1920, 2200) && isBetween(h, 800, 1200) {
		return "HD"
	}
	return "##size unknown##"
}

func isBetween(val, min, max int) bool {
	if val < min {
		return false
	}
	if val > max {
		return false
	}
	return true
}

func sizeFromDemands(demands map[string]string) string {
	for _, val := range demands {
		if strings.HasPrefix(val, "HD") {
			return "HD"
		}
	}
	return "UNKNOWN"
}

func calculateTargetDuration(initialDuration, fps float64) float64 {
	dur := edur.FromFloat64((initialDuration / 25.0) * fps)
	return dur.SecondsFl64()
}
