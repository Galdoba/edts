package scriptwriter

import (
	"fmt"
	"strings"

	"github.com/Galdoba/edts/internal/transcode/product"
	"github.com/Galdoba/edts/pkg/ump"
)

var audioSplit = "[audio_in];  [audio_in]asplit=2"

type AudioInfo struct {
	Source          string
	StreamNums      []int
	InitialDuration float64
	TargetDuration  float64
	Channels        []int
	Layouts         []string
	Demands         map[string]string
	Err             error
}

func generateAudioCommand(sc *Script) string {
	cmd := Command{}
	switch len(sc.Parameters_Audio) {
	case 0:
		return ""
	case 1:
		cmd.declarations = append(cmd.declarations, fmt.Sprintf(`FILE="%v"`, sc.Parameters_Audio[0].Source))
	default:
		for i, ai := range sc.Parameters_Audio {
			cmd.declarations = append(cmd.declarations, fmt.Sprintf(`FILE_A%v="%v"`, i, ai.Source))
		}
	}
	cmd.declarations = append(cmd.declarations, fmt.Sprintf(`OUTBASE="%v"`, sc.Values[key_outbase]))
	cmd.declarations = append(cmd.declarations, fmt.Sprintf(`DESTINATION="%v"`, sc.Values[key_destination]))
	cmd.initializations = append(cmd.initializations, fmt.Sprintf(`fflite -r 25 -i ${FILE} \`))
	////
	for _, ai := range sc.Parameters_Audio {
		for i, fc_aud := range audio_fc_parameters(ai) {
			cmd.declarations = append(cmd.declarations, fmt.Sprintf(`AUDIO_OUT_%v="%v"`, i, ai.Demands[key_out_layout]))
			cmd.filter_complex_parameters = append(cmd.filter_complex_parameters, fc_aud.withValue(ai.Demands[key_fc_amerge]).withValue("aresample=48000").withValue(fmt.Sprintf("atempo=(%v/%v)%v", ai.InitialDuration, ai.TargetDuration, audioSplit)))
		}
	}

	cmd.filter_complex_mapping = audio_mappings(len(sc.Parameters_Audio))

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

func collectAudioInfo(req *product.ProductRequest) []*AudioInfo {
	aiAll := []*AudioInfo{}
	for _, sourceName := range req.SourceFiles {
		mp := ump.NewProfile()
		path := req.SourceDir + sourceName
		ai := AudioInfo{}
		ai.Demands = make(map[string]string)
		ai.Source = path
		ai.Err = mp.ConsumeFile(path)
		if ai.Err != nil {
			return aiAll
		}
		streamNum := 0
		for _, stream := range mp.Streams {
			if stream.Codec_type != ump.CODEC_TYPE_AUDIO {
				continue
			}
			ai.Channels = append(ai.Channels, stream.Channels)
			ai.StreamNums = append(ai.StreamNums, streamNum)
			ai.Layouts = append(ai.Layouts, stream.Channel_layout)
			ai.InitialDuration = stream.DurationSeconds()
			streamNum++
			layout, fc_amerge := amergeDemands(ai)
			ai.Demands[key_out_layout] = layout
			ai.Demands[key_fc_amerge] = fc_amerge
		}

		aiAll = append(aiAll, &ai)
	}
	return aiAll
}

func injectFromVideo(aiAll []*AudioInfo, vi *VideoInfo) error {
	if vi == nil {
		return fmt.Errorf("can't inject duration parameters: no video info")
	}
	for _, ai := range aiAll {
		ai.TargetDuration = vi.TargetDuration
	}
	return nil
}

func amergeDemands(ai AudioInfo) (string, string) {
	if matchSlices(ai.Channels, []int{2}) {
		return "AUDIO---20", ""
	}
	if matchSlices(ai.Channels, []int{6}) {
		return "AUDIO---51", ""
	}
	if matchSlices(ai.Channels, []int{1, 1}) {
		return "AUDIO---20", "amerge=inputs=2,channelmap=channel_layout=stereo,"
	}
	if matchSlices(ai.Channels, []int{1, 1, 1, 1, 1, 1}) {
		return "AUDIO---51", "amerge=inputs=6"
	}
	if matchSlices(ai.Channels, []int{1, 1, 1, 1, 1, 1, 1, 1}) {
		return "AUDIO---51", "amerge=inputs=6"
	}
	if matchSlices(ai.Channels, []int{2, 1, 1, 2}) {
		return "AUDIO---51", "channelsplit=channel_layout=stereo[FL][FR]; [0:a:3]channelsplit=channel_layout=stereo[BL][BR]; [FL][FR][0:a:1][0:a:2][BL][BR]amerge=inputs=6,"
	}

	return "AUDIO---XX", ""
}

func matchSlices(sl1, sl2 []int) bool {
	if len(sl1) != len(sl2) {
		return false
	}
	for i := range sl1 {
		if sl1[i] != sl2[i] {
			return false
		}
	}
	return true
}

func audio_fc_parameters(ai *AudioInfo) []fc_params {
	fc_all := []fc_params{}
	for _, strNum := range ai.StreamNums {
		fc_audio := fc_params{}
		fc_audio.map_in = fmt.Sprintf("0:a:%v", strNum)
		fc_audio.map_out = []string{fmt.Sprintf("audio_out_%v", strNum), fmt.Sprintf("audio_prx_%v", strNum)}
		fc_audio.withValue(ai.Demands[key_out_layout])
		fc_all = append(fc_all, fc_audio)
	}
	return fc_all

}

func audio_mappings(n int) mappings {
	audMapParam := mappings{}
	audMapParam.parameters = make(map[string]string)
	for i := 0; i < n; i++ {
		audMapParam.parameters[fmt.Sprintf("audio_out_%v", i)] = "-c:a alac -compression_level 0 -map_metadata -1 -map_chapters -1"
		audMapParam.parameters[fmt.Sprintf("audio_prx_%v", i)] = "-c:a ac3 -b:a 128k"
	}
	return audMapParam
}
