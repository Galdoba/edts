package scriptwriter

import (
	"fmt"
	"strings"

	"github.com/Galdoba/edts/internal/transcode"
	"github.com/Galdoba/edts/internal/transcode/product"
	"github.com/Galdoba/edts/pkg/edur"
	"github.com/Galdoba/edts/pkg/ump"
)

const (
	key_destination = "DESTINATION"
	key_archive     = "ARCHIVE"
	key_outbase     = "OUTBASE"
	key_video_size  = "SIZE"
	key_fc_scale    = "FC_SCALE"
)

type Script struct {
	Sources          []string
	Priority         int
	Values           map[string]string
	Parameters_Video *VideoInfo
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
	sc.Values[key_fc_scale] = vi.Demands[key_fc_scale]
	sc.Values[key_video_size] = vi.Demands[key_video_size]
	sc.Parameters_Video = vi
	sc.Commands["video"] = generateVideoCommand(&sc)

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

func sizeFromDemands(demands map[string]string) string {
	for _, val := range demands {
		if strings.HasPrefix(val, "HD") {
			return "HD"
		}
	}
	return "UNKNOWN"
}

func calculateTargetDuration(initialDuration, fps float64) float64 {
	dur := edur.FromFloat64((initialDuration / fps) * 25.0)
	return dur.SecondsFl64()
}
