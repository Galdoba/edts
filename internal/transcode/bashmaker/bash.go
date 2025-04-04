package bashmaker

import (
	"fmt"
	"slices"
	"time"

	"github.com/Galdoba/edts/internal/transcode"
	"github.com/Galdoba/edts/internal/transcode/product"
	"github.com/Galdoba/edts/internal/transcode/schema"
)

func GenerateBashScript(prj *transcode.Project, reqNum int) (string, error) {

	if len(prj.TargetProducts)-1 < reqNum {
		return "", fmt.Errorf("no product request with number %v", reqNum)
	}
	req := prj.TargetProducts[reqNum]
	fmt.Println("request :=", req.Type)
	fmt.Println("sources", len(req.SourceFiles))
	for i, src := range req.SourceFiles {
		fmt.Println(i, src)
	}
	sc := schema.New(req)
	scKeys := []string{}
	for k := range sc.MappedStreamData {
		scKeys = append(scKeys, k)
	}
	slices.Sort(scKeys)
	for i, k := range scKeys {
		fmt.Println(i, k, sc.MappedStreamData[k])
	}
	fmt.Println(sc.StreamCount)
	fmt.Println(sc.ChannelSlice)
	panic("после получения схемы если в ней есть ошибка - просто выходим и принтуем в проект, если ошибки нет собираем скрипт")
	// switch len(req.SourceFiles) {
	// case 1:
	// 	fmt.Println(req.SourceFiles)
	// 	fmt.Println("one good")
	// default:
	// 	fmt.Println(req.SourceFiles)
	// 	fmt.Println("many bad")
	// }

	return "script text", fmt.Errorf("not done")

	// pre := prj.TargetProducts[reqNum]
	// if err := validateSchema(pre.Schema); err != nil {
	// 	return "", err
	// }
	// text := "file name: " + scriptName(prj.ConfirmedBase) + "\n############################"
	// text += fmt.Sprintf("%v\n", "#!/bin/bash")
	// text += fmt.Sprintf("%v\n", "#")
	// text += fmt.Sprintf("%v\n", "set -o nounset    # error when referencing undefined variable")
	// text += fmt.Sprintf("%v\n", "set -o errexit    # exit when command fails")
	// text += fmt.Sprintf("%v\n", "shopt -s extglob")
	// text += fmt.Sprintf("%v\n", "shopt -s nullglob")
	// text += fmt.Sprintf("%v\n", "#")
	// text += fmt.Sprintf("%v\n", "PRIORITY=1")
	// text += fmt.Sprintf("%v\n", "\n#PATH_DECLARATION")
	// text += fmt.Sprintf(`EDIT_DIRECTORY="%v"`+"\n", prj.EditPath)
	// text += fmt.Sprintf(`ARCHIVE_DIRECTORY="%v"`+"\n", prj.ArchivePath)
	// text += fmt.Sprintf("%v\n", "\n\n#SOURCE_FILES_DECLARATION")
	// for i := 0; i < len(pre.SourceFiles); i++ {
	// 	text += fmt.Sprintf("SOURCE%v=\"%v\"", i+1, pre.SourceFiles[i])
	// }
	// text += fmt.Sprintf("%v\n", "\n\n#OUTPUT_TAGS_DECLARATION")
	// fc_video, vTag, err := fc_video(pre)
	// if err != nil {
	// 	panic(err.Error())
	// }
	// text += fmt.Sprintf(`VIDEO="_%v"`, vTag) + "\n"
	// langs := languageTags(pre.Schema)
	// for i := 0; i < len(langs); i++ {
	// 	text += fmt.Sprintf(`AUDIO_OUT%v="%v"`, i+1, langs[i])
	// }
	// text += fmt.Sprintf("%v\n", "\n\n#FILTER_COMPLEX_DECLARATION")

	// fc_audio := fmt.Sprintf("aresample=48000,atempo(%v/%v)", pre.InitialDuration, pre.TargetDuration)

	// fmt.Println("++++++++++++", pre.Schema.Notes)
	// for _, note := range pre.Schema.Notes {
	// 	if note == product.REQUEST_TYPE_11A2 {
	// 		fc_audio = "[0:a:0][0:a:1]amerge=inputs=2,channelmap=channel_layout=stereo," + fc_audio + ",asplit=2[arus][arus_pr]"
	// 	}
	// }
	// text += fmt.Sprintf("%v\n", "FC_VIDEO="+fmt.Sprintf(`"%v"`, fc_video))
	// text += fmt.Sprintf("%v\n", "FC_AUDIO="+fmt.Sprintf(`"%v"`, fc_audio))
	// fmt.Println(text)

	// panic(9)

	// text += "\n------------------------------------"
	// text += "\nProject Data: "
	// text += "\nDesc: " + pre.Desc
	// text += "\nSourceDir: " + pre.SourceDir
	// text += "\nTargetDestination: " + pre.TargetDestination
	// text += "\nTargetName: " + pre.TargetName
	// text += "\nType: " + pre.Type
	// text += "\nSchema: " + pre.Schema.String()
	// for _, v := range pre.Schema.Notes {
	// 	text += "\n  note: " + v

	// }
	// text += "\nSourceFiles: " + fmt.Sprintf("%v", pre.SourceFiles)
	// text += "\nTargetFiles: " + fmt.Sprintf("%v", pre.TargetFiles)
	// text += "\nInitialDuration: " + fmt.Sprintf("%v", pre.InitialDuration)
	// text += "\nTargetDuration: " + fmt.Sprintf("%v", pre.TargetDuration)
	// for k, src := range pre.TargetFileTypeToSources {
	// 	text += "\nsource " + k + " : " + fmt.Sprintf("%v", src)
	// 	for i, srcVal := range src {
	// 		text += "\n " + fmt.Sprintf("%v %v", i, srcVal)

	// 	}

	// }

	// return text, nil
}

func scriptName(name string) string {
	return `c:\Users\pemaltynov\Programs\galdoba\edts\edts-client\scripts\` + fmt.Sprintf("%v_%v.bash", time.Now().UnixMilli(), name)
}

/*
#!/bin/bash
#
set -o nounset    # error when referencing undefined variable
set -o errexit    # exit when command fails
shopt -s extglob
shopt -s nullglob
#
PRIORITY=5
FILE="Zay_zay_zay_zay--FILM--ZaiZaiZaiZai_HD24_cut_sub_DTS.m2ts"
OUTBASE="Zay_zay_zay_zay"
ROOT="/mnt/pemaltynov"
EDIT="/ROOT/EDIT/25_03_12"
EDIT_PATH="${ROOT}${EDIT}"
ARCHIVE_PATH="/mnt/pemaltynov/ROOT/IN/_VESTA"
FC_AUD="aresample=48000,atempo=25/(24)"
AUDIO_OUT1="AUDIORUS51"
REV="_HD"
mkdir -p ${ARCHIVE_PATH}/_DONE/${OUTBASE}
mkdir -p ${EDIT_PATH}
clear && mv /home/pemaltynov/IN/${FILE} /home/pemaltynov/IN/_IN_PROGRESS/  && fflite -r 25 -i /home/pemaltynov/IN/_IN_PROGRESS/${FILE} \
-filter_complex "[0:v:0]split=2[vidHD][inProxy]; [inProxy]scale=iw/2:ih, setsar=(1/1)*2[vidHD_pr]; [0:a:0]${FC_AUD}[arus_in];  [arus_in]asplit=2[arus][arus_pr]" \
  -map "[vidHD]" -c:v libx264 -preset medium -crf 16 -pix_fmt yuv420p -g 0 -map_metadata -1 -map_chapters -1 ${EDIT_PATH}/${OUTBASE}${REV}.mp4  \
  -map "[vidHD_pr]" -c:v libx264 -x264opts interlaced=1 -preset superfast -pix_fmt yuv420p  -b:v 2000k -maxrate 2000k -map_metadata -1 -map_chapters -1 ${EDIT_PATH}/${OUTBASE}${REV}_proxy.mp4  \
  -map "[arus]" -c:a alac -compression_level 0 -map_metadata -1 -map_chapters -1 ${EDIT_PATH}/${OUTBASE}${REV}_${AUDIO_OUT1}.m4a \
  -map "[arus_pr]" -c:a ac3 -b:a 128k ${EDIT_PATH}/${OUTBASE}${REV}_${AUDIO_OUT1}_proxy.ac3 \
&& touch ${EDIT_PATH}/${OUTBASE}.ready \
&& echo "${EDIT}/${OUTBASE}.ready" > /home/pemaltynov/IN/notifications/${OUTBASE}.done \
&& mv /home/pemaltynov/IN/_IN_PROGRESS/${FILE} /home/pemaltynov/IN/_DONE/  && at now + 10 hours <<< "mv /home/pemaltynov/IN/_DONE/${FILE} ${ARCHIVE_PATH}/_DONE/${OUTBASE}" \
&& clear && mv "$0" /home/pemaltynov/IN/_DONE/bash/
*/

func languageTags(sc product.TargetSchema) []string {
	langs := []string{}
	switch sc.AudioType() {
	case "A11":
		return []string{"_AUDIORUS20"}
	}
	return langs

}

func validateSchema(sc product.TargetSchema) error {
	for _, note := range sc.Notes {
		switch note {
		case product.REQUEST_AUTO:
		case product.REQUEST_TYPE_11A2:
		default:
			return fmt.Errorf("unknown note: %v", note)
		}
	}
	return nil
}

func videoSize(pr product.ProductRequest) (int, int) {
	w, h := 0, 0
	detected := 0
	for _, src := range pr.SourceFiles {
		for _, tgt := range pr.TargetFileTypeToSources[src] {
			if tgt.Width+tgt.Height == 0 {
				continue
			}
			detected++
			w = tgt.Width
			h = tgt.Height

		}
	}
	if detected != 1 {
		return 0, 0
	}
	return w, h
}

func fc_video(pr *product.ProductRequest) (string, string, error) {
	src, err := pr.VideoSource()
	fcVideo := ""
	size := ""
	if err != nil {
		return fcVideo, "", err
	}
	tag := tag(src.Width, src.Height)
	switch tag {
	case "4K", "HD":
		fcVideo = "[0:v:0]setsar=(1/1),split=2[vidHD][inProxy]; [inProxy]scale=iw/2:ih, setsar=(1/1)*2[vidHD_pr]"
		size = tag
	case "SD":
		fcVideo = "[0:v:0]setsar=(64/45),split=2[vidHD][inProxy]; [inProxy]scale=iw/2:ih, setsar=(64/45)*2[vidHD_pr]"
		size = tag
	case "4K/scale":
		fcVideo = "[0:v:0]scale=3840:-2,setsar=1/1,unsharp=3:3:0.3:3:3:0,pad=3840:2160:-1:-1,split=2[vid4K][inProxy]"
		size = "4K"
	case "HD/scale":
		fcVideo = "[0:v:0]scale=1920:-2,setsar=1/1,unsharp=3:3:0.3:3:3:0,pad=1920:1080:-1:-1,split=2[vidHD][inProxy]"
		size = "HD"
	default:
		return "", "", fmt.Errorf("received '%v' tag", tag)
	}
	return fcVideo, size, nil
}

func tag(w, h int) string {
	if w < h {
		return "bad"
	}
	if w < 720 && h < 576 {
		return "bad"
	}

	if w == 720 && h == 576 {
		return "SD"
	}
	if w == 1920 && h == 1080 {
		return "HD"
	}
	if w == 3840 && h == 2160 {
		return "4K"
	}
	if w >= 3840 && h >= 2160 {
		return "4K/scale"
	}
	if w >= 1920 && h >= 798 {
		return "HD/scale"
	}

	if w > 720 || h > 576 {
		return "manual"
	}
	return "bad"
}

/*
I-Media_EXT

*/

/*
сколько исходников в заказе?
1 = работаем

*/
