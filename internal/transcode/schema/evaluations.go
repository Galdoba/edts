package schema

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Galdoba/edts/proto/ask"
)

const (
	ASK_USER_HARDSUB      = "Видео с хардсабом?"
	ASK_USER_HARDSUB_FILE = "Какой файл идет в хардсаб? (TODO: написать str-reader)"

	NOTE_2112_to_51   = "2112 to 5.1"
	NOTE_111111_to_51 = "111111 to 5.1"
)

func containsSubSlice(slice []int, sub []int) bool {
	for len(slice) > len(sub) {
		if fullMatch(sub, slice) {
			return true
		}
		slice = slice[1:]
	}
	return false
}

func containsANYSubSlice(slice []int, sub ...[]int) bool {
	for _, sl := range sub {
		if containsSubSlice(slice, sl) {
			return true
		}
	}
	return false
}

func fullMatchANY(long []int, shortSl ...[]int) bool {
	for _, sl := range shortSl {
		if fullMatch(long, sl) {
			return true
		}
	}
	return true
}

func fullMatch(long, short []int) bool {
	if len(short) > len(long) {
		return false
	}
	for i := range short {
		if short[i] != long[i] {
			return false
		}
	}
	return true
}

// ////////////////////////////////////////////////
func (sc *Schema) assesTask() {
	//panic("структурировать алгоритм по сборке схемы. Вычистить это мусорокод!!!!!!!!!")
	switch sc.Task {
	case TASK_FILM, TASK_TRL:
		sc.OUTPUT_VIDEO = true
		if len(sc.streamsWithType("v")) != 1 {
			sc.Error = fmt.Errorf("expect sources with 1 video stream")
		}
		sc.assertSubtitles()
		sc.assertAudio()
	}

}

func (sc *Schema) assertAudio() {
	if sc.filesWithStreamType("a") > 1 {
		sc.Error = fmt.Errorf("to many files with audio")
	}
	//audioStreams := sc.streamsWithType("a")
	channelSlice := sc.ChannelSlice
	if fullMatchANY(channelSlice, []int{2}, []int{6}) {
		sc.OUTPUT_AUDIO1 = true
		return
	}
	if fullMatch(channelSlice, []int{2, 1, 1, 2}) {
		sc.OUTPUT_AUDIO1 = true
		sc.EvaluationRequest = append(sc.EvaluationRequest, NOTE_2112_to_51)
		return
	}
	if fullMatch(channelSlice, []int{1, 1, 1, 1, 1, 1}) {
		sc.OUTPUT_AUDIO1 = true
		sc.EvaluationRequest = append(sc.EvaluationRequest, NOTE_111111_to_51)
		return
	}
	if fullMatchANY(channelSlice, []int{2, 2}, []int{2, 6}, []int{6, 2}, []int{6, 6}) {
		cnf, err := ask.Select("звуковая схема:", "нет звука", "первый стрим", "второй стрим", "оба стрима")
		if err != nil {
			sc.Error = err
			return
		}
		switch cnf {
		case "нет звука":
		case "первый стрим":
			sc.OUTPUT_AUDIO1 = true
		case "второй стрим":
			sc.OUTPUT_AUDIO1 = true
		case "оба стрима":
			sc.OUTPUT_AUDIO1 = true
			sc.OUTPUT_AUDIO2 = true
		}

	}

}

func (sc *Schema) calculateTargetDuration() {
	strm := streamData{}
	for k, st := range sc.MappedStreamData {
		if strings.Contains(k, ":v:") {
			strm = st
		}
	}
	switch strm.video_fps {
	case -1:
		sc.Error = fmt.Errorf("failed to get video fps")
	case 25:
		sc.TargetDuration = strm.duration
	default:
		tdF := (strm.duration / strm.video_fps) * 25
		tdI := int(tdF * 1000)
		sc.TargetDuration = float64(tdI) / 1000
	}
	if sc.TargetDuration < 0 {
		sc.Error = fmt.Errorf("failed to get video target duration")
	}
}

func (sc *Schema) filesWithStreamType(want string) int {
	filesWithAudio := make(map[int]int)
	for k, _ := range sc.MappedStreamData {
		f, t, _ := splitStreamKey(k)
		if t == want {
			filesWithAudio[f]++
		}
	}
	return len(filesWithAudio)
}

func (sc *Schema) streamsWithType(want string) []streamData {
	stData := []streamData{}
	for k, stream := range sc.MappedStreamData {
		_, t, _ := splitStreamKey(k)
		if t == want {
			stData = append(stData, stream)
		}
	}
	return stData
}

func splitStreamKey(key string) (int, string, int) {
	parts := strings.Split(key, ":")
	f, _ := strconv.Atoi(parts[0])
	t := parts[1]
	s, _ := strconv.Atoi(parts[2])
	return f, t, s
}

func (sc *Schema) subtitleFileNum() int {
	num := 0
	for k, _ := range sc.MappedStreamData {
		if strings.HasSuffix(k, ":s:0") {
			num++
		}
	}
	return num
}

func (sc *Schema) assertSubtitles() {
	subtitleFileNum := sc.subtitleFileNum()
	switch subtitleFileNum {
	case 0:
	case 1:
		conf, err := ask.Confirm(ASK_USER_HARDSUB)
		if err != nil {
			sc.Error = err

			return
		}
		sc.OUTPUT_HARDSUB = conf
		sc.OUTPUT_SUBTITLES = !conf

	case 2:
		sc.OUTPUT_HARDSUB = true
		sc.OUTPUT_SUBTITLES = true
		sc.EvaluationRequest = append(sc.EvaluationRequest, ASK_USER_HARDSUB_FILE)
	default:
		sc.Error = fmt.Errorf("to many srt files")
	}

}
