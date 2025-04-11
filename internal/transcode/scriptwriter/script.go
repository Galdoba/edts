package scriptwriter

import (
	"fmt"

	"github.com/Galdoba/edts/internal/transcode"
)

const (
	key_destination = "DESTINATION"
	key_archive     = "ARCHIVE"
	key_outbase     = "OUTBASE"
	key_video_size  = "SIZE"
	key_fc_scale    = "FC_SCALE"
	key_fc_amerge   = "AMERGE"
	key_out_layout  = "OUT_LAYOUT"
)

type Script struct {
	Sources          []string
	Priority         int
	Values           map[string]string
	Parameters_Video *VideoInfo
	Parameters_Audio []*AudioInfo
	Commands         map[string]string
}

func New(prj *transcode.Project, i int) (*Script, error) {
	sc := Script{}
	sc.Priority = 5
	sc.Values = make(map[string]string)
	sc.Commands = make(map[string]string)
	sc.Values[key_destination] = prj.EditPath
	sc.Values[key_archive] = prj.ArchivePath
	sc.Values[key_outbase] = prj.ConfirmedBase
	vi := collectVideoInfo(prj.TargetProducts[i])
	if vi.Err != nil {
		return nil, vi.Err
	}
	aiAll := collectAudioInfo(prj.TargetProducts[i])
	if err := injectFromVideo(aiAll, vi); err != nil {
		return nil, err
	}

	sc.Values[key_fc_scale] = vi.Demands[key_fc_scale]
	sc.Values[key_video_size] = vi.Demands[key_video_size]
	for i, ai := range aiAll {
		sc.Values[fmt.Sprintf("%v_%v", key_fc_amerge, i)] = ai.Demands[key_fc_amerge]
		sc.Values[fmt.Sprintf("%v_%v", key_out_layout, i)] = ai.Demands[key_out_layout]
	}
	sc.Parameters_Video = vi
	sc.Parameters_Audio = aiAll
	sc.Commands["video"] = generateVideoCommand(&sc)
	sc.Commands["audio"] = generateAudioCommand(&sc)

	return &sc, nil
}

type VideoInfo struct {
	Source          string
	StreamNum       int
	FPS             float64
	InitialDuration float64
	TargetDuration  float64
	Width           int
	Height          int
	Demands         map[string]string
	Err             error
}

/*
video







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
