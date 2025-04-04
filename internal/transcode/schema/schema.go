package schema

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Galdoba/edts/internal/transcode/product"
)

const (
	TASK_TRL   = "TRL"
	TASK_FILM  = "FILM"
	TASK_VIDEO = "VIDEO"
	TASK_AUDIO = "AUDIO"

	STREAM_NO_VIDEO       = "no_video"
	STREAM_VIDEO          = "video"
	STREAM_VIDEO_HSUB     = "video_hsub"
	STREAM_VIDEO_MULTIPLE = "video_multiple"

	STREAM_NO_AUDIO = "no_audio"
	STREAM_AUDIO_20 = "audio_stereo"
	STREAM_AUDIO_51 = "audio_5.1"

	STREAM_NO_SUBS   = "no_subtitles"
	STREAM_SUBTITLE  = "subtitles"
	STREAM_HARDSUB   = "hardsub"
	STREAM_BOTH_SUBS = "subtitles_and_hardsub"
)

type Schema struct {
	Task              string
	VideoCandidates   []string
	VideoConfirmed    string
	AudioCandidates   []string
	AudioConfirmed    string
	SubsCandidates    []string
	SubsConfirmed     string
	ProductsExpected  int
	EvaluationRequest []string
	MappedStreamData  map[string]streamData
	StreamCount       [3]int
	ChannelSlice      []int
	AllPossible       []string
	TargetDuration    float64
	Error             error
	//////////
	OUTPUT_VIDEO     bool
	OUTPUT_AUDIO1    bool
	OUTPUT_AUDIO2    bool
	OUTPUT_HARDSUB   bool
	OUTPUT_SUBTITLES bool
	OUTPUT_LANG2     string
}

func New(req *product.ProductRequest) *Schema {
	s := Schema{}
	s.Task = req.Type
	s.VideoCandidates = videoCandidates(s.Task)
	s.AudioCandidates = audioCandidates(s.Task)
	s.SubsCandidates = subtitleCandidates(s.Task)
	streamMap, err := mapStreams(req)
	if err != nil {
		s.Error = fmt.Errorf("failed to make stream map: %v", err)
		return &s
	}
	s.MappedStreamData = streamMap.strMap
	s.countStreams()
	s.ChannelSlice = channelSlice(&s)
	s.assesTask()
	fmt.Println(s.TargetDuration)
	return &s
}

func (s *Schema) iteratePossible() []string {
	possibilities := []string{}
	//channelSlice := channelSlice(s)

	return possibilities
}

func channelSlice(s *Schema) []int {
	channelTypes := []int{}
	scKeys := []string{}
	for k := range s.MappedStreamData {
		scKeys = append(scKeys, k)
	}
	slices.Sort(scKeys)
	for _, k := range scKeys {
		if !strings.Contains(k, ":a:") {
			continue
		}
		channelTypes = append(channelTypes, s.MappedStreamData[k].audio_channels)
	}
	return channelTypes
}

func (s *Schema) countStreams() {
	for k := range s.MappedStreamData {
		if strings.Contains(k, ":v:") {
			s.StreamCount[0]++
		}
		if strings.Contains(k, ":a:") {
			s.StreamCount[1]++
		}
		if strings.Contains(k, ":s:") {
			s.StreamCount[2]++
		}
	}
}

func videoCandidates(task string) []string {
	cands := []string{}
	switch task {
	case TASK_TRL:
		cands = []string{STREAM_VIDEO}
	case TASK_FILM:
		cands = []string{STREAM_VIDEO, STREAM_VIDEO_HSUB}
	}
	return cands
}

func audioCandidates(task string) []string {
	cands := []string{}
	switch task {
	case TASK_TRL:
		cands = []string{STREAM_NO_AUDIO, STREAM_AUDIO_20, STREAM_AUDIO_51}
	case TASK_FILM:
		cands = []string{STREAM_NO_AUDIO, STREAM_AUDIO_20, STREAM_AUDIO_51}
	}
	return cands
}

func subtitleCandidates(task string) []string {
	cands := []string{}
	switch task {
	case TASK_TRL:
		cands = []string{STREAM_NO_SUBS, STREAM_HARDSUB}
	case TASK_FILM:
		cands = []string{STREAM_NO_SUBS, STREAM_SUBTITLE, STREAM_HARDSUB, STREAM_BOTH_SUBS}
	}
	return cands
}
