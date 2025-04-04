package schema

import (
	"fmt"

	"github.com/Galdoba/edts/internal/transcode/product"
	"github.com/Galdoba/edts/pkg/ump"
)

type streamMapping struct {
	strMap map[string]streamData
}

type streamData struct {
	fc_key         string
	codec          string
	video_width    int
	video_height   int
	video_fps      float64
	audio_channels int
	audio_lang     string
	duration       float64
}

func mapStreams(req *product.ProductRequest) (streamMapping, error) {
	sm := streamMapping{}
	sm.strMap = make(map[string]streamData)
	for fNum, srt := range req.SourceFiles {
		path := req.SourceDir + srt
		mp := ump.NewProfile()
		if err := mp.ConsumeFile(path); err != nil {
			return sm, fmt.Errorf("failed to consume file: %v")
		}
		vNum, aNum, sNum := -1, -1, -1
		for _, stream := range mp.Streams {
			stNum := -1
			keyType := ""
			switch stream.Codec_type {
			case ump.CODEC_TYPE_VIDEO:
				vNum++
				stNum = vNum
				keyType = "v"
			case ump.CODEC_TYPE_AUDIO:
				aNum++
				stNum = aNum
				keyType = "a"
			case ump.CODEC_TYPE_SUBTITLE:
				sNum++
				stNum = sNum
				keyType = "s"
			default:
				continue
			}
			key := fmt.Sprintf("%v:%v:%v", fNum, keyType, stNum)
			strData := fillStreamData(stream)
			strData.fc_key = key
			sm.strMap[key] = strData
		}
	}
	return sm, nil
}

func fillStreamData(stream *ump.Stream) streamData {
	filled := streamData{}
	filled.codec = stream.Codec_type
	switch filled.codec {
	case ump.CODEC_TYPE_VIDEO:
		filled.video_width = stream.Width
		filled.video_height = stream.Height
		filled.video_fps = stream.Fps()
		filled.duration = stream.DurationSeconds()
	case ump.CODEC_TYPE_AUDIO:
		filled.audio_channels = stream.Channels
		filled.duration = stream.DurationSeconds()
	case ump.CODEC_TYPE_SUBTITLE:

	}
	return filled
}
