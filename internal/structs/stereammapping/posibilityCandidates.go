package stereammapping

type InOutBridge struct {
	Ins         []InputStream
	Out         OutputStream
	ProcessTags []string
}

func candidatesVideo(inputs []InputStream, tags ...string) []OutputStream {
	//	streamsTotal := len(inputs)
	inputList := ListInputMaps(inputs...)
	output := []OutputStream{}
	asmap := inputSliceToMap(inputs)
	for _, stream := range inputs {
		if stream.StreamType == "v" && wideMatch(inputList, []string{stream.String()}) {
			output = append(output, OutputStream{
				inputs:     []InputStream{asmap[stream.String()]},
				StreamType: ST_VIDEO,
				Index:      stream.StreamPosition,
				Layout:     "",
				WithProxy:  wideMatch(tags, []string{"proxy"}),
				WithHS:     false,
			})
		}
	}
	return output
}

var merge_2m = []string{"[0:a:0]", "[0:a:1]"}
var merge_2112 = []string{"[0:a:0]", "[0:a:1]", "[0:a:2]", "[0:a:3]"}
var merge_6ms = []string{"[0:a:0]", "[0:a:1]", "[0:a:2]", "[0:a:3]", "[0:a:4]", "[0:a:5]"}
var merge_6me = []string{"[0:a:2]", "[0:a:3]", "[0:a:4]", "[0:a:5]", "[0:a:6]", "[0:a:7]"}
var merge_6m1 = []string{"[0:a:0]", "[1:a:0]", "[2:a:0]", "[3:a:0]", "[4:a:0]", "[5:a:0]"}
var merge_6m2 = []string{"[1:a:0]", "[2:a:0]", "[3:a:0]", "[4:a:0]", "[5:a:0]", "[6:a:0]"}

func candidatesAudio(inputs []InputStream, tags ...string) []OutputStream {
	//	streamsTotal := len(inputs)
	inputList := ListInputMaps(inputs...)
	asMap := inputSliceToMap(inputs)
	output := []OutputStream{}

	//merge_2112
	if allTrue(
		wideMatch(inputList, merge_2112),
		asMap["[0:a:0]"].ChannelLayout == "stereo",
		asMap["[0:a:1]"].ChannelLayout == "mono",
		asMap["[0:a:2]"].ChannelLayout == "mono",
		asMap["[0:a:3]"].ChannelLayout == "stereo",
	) {
		output = append(output, OutputStream{
			inputs:     []InputStream{asMap["[0:a:0]"], asMap["[0:a:1]"], asMap["[0:a:2]"], asMap["[0:a:3]"]},
			StreamType: ST_AUDIO,
			Index:      len(output),
			Layout:     LAYOUT_51,
			WithProxy:  wideMatch(tags, []string{"proxy"}),
			WithHS:     false,
			Tags:       []string{"amerge_2112"},
		})
	}
	//merge_6me
	if allTrue(
		wideMatch(inputList, merge_6ms),
		asMap["[0:a:2]"].ChannelLayout == "mono",
		asMap["[0:a:3]"].ChannelLayout == "mono",
		asMap["[0:a:4]"].ChannelLayout == "mono",
		asMap["[0:a:5]"].ChannelLayout == "mono",
		asMap["[0:a:6]"].ChannelLayout == "mono",
		asMap["[0:a:7]"].ChannelLayout == "mono",
	) {
		output = append(output, OutputStream{
			inputs:     []InputStream{asMap["[0:a:2]"], asMap["[0:a:3]"], asMap["[0:a:4]"], asMap["[0:a:5]"], asMap["[0:a:6]"], asMap["[0:a:7]"]},
			StreamType: ST_AUDIO,
			Index:      len(output),
			Layout:     LAYOUT_51,
			WithProxy:  wideMatch(tags, []string{"proxy"}),
			WithHS:     false,
			Tags:       []string{"amerge_6"},
		})
	}

	//merge_6ms
	if allTrue(
		wideMatch(inputList, merge_6ms),
		len(output) == 0,
		asMap["[0:a:0]"].ChannelLayout == "mono",
		asMap["[0:a:1]"].ChannelLayout == "mono",
		asMap["[0:a:2]"].ChannelLayout == "mono",
		asMap["[0:a:3]"].ChannelLayout == "mono",
		asMap["[0:a:4]"].ChannelLayout == "mono",
		asMap["[0:a:5]"].ChannelLayout == "mono",
	) {
		output = append(output, OutputStream{
			inputs:     []InputStream{asMap["[0:a:0]"], asMap["[0:a:1]"], asMap["[0:a:2]"], asMap["[0:a:3]"], asMap["[0:a:4]"], asMap["[0:a:5]"]},
			StreamType: ST_AUDIO,
			Index:      len(output),
			Layout:     LAYOUT_51,
			WithProxy:  wideMatch(tags, []string{"proxy"}),
			WithHS:     false,
			Tags:       []string{"amerge_6"},
		})
	}

	//merge_6m1
	if allTrue(
		wideMatch(inputList, merge_6m1),
		len(output) == 0,
		asMap["[0:a:0]"].ChannelLayout == "mono",
		asMap["[1:a:0]"].ChannelLayout == "mono",
		asMap["[2:a:0]"].ChannelLayout == "mono",
		asMap["[3:a:0]"].ChannelLayout == "mono",
		asMap["[4:a:0]"].ChannelLayout == "mono",
		asMap["[5:a:0]"].ChannelLayout == "mono",
	) {
		output = append(output, OutputStream{
			inputs:     []InputStream{asMap["[0:a:0]"], asMap["[1:a:0]"], asMap["[2:a:0]"], asMap["[3:a:0]"], asMap["[4:a:0]"], asMap["[5:a:0]"]},
			StreamType: ST_AUDIO,
			Index:      len(output),
			Layout:     LAYOUT_51,
			WithProxy:  wideMatch(tags, []string{"proxy"}),
			WithHS:     false,
			Tags:       []string{"amerge_6"},
		})
	}
	//merge_6m1
	if allTrue(
		wideMatch(inputList, merge_6m1),
		len(output) <= 1,
		asMap["[1:a:0]"].ChannelLayout == "mono",
		asMap["[2:a:0]"].ChannelLayout == "mono",
		asMap["[3:a:0]"].ChannelLayout == "mono",
		asMap["[4:a:0]"].ChannelLayout == "mono",
		asMap["[5:a:0]"].ChannelLayout == "mono",
		asMap["[6:a:0]"].ChannelLayout == "mono",
	) {
		output = append(output, OutputStream{
			inputs:     []InputStream{asMap["[1:a:0]"], asMap["[2:a:0]"], asMap["[3:a:0]"], asMap["[4:a:0]"], asMap["[5:a:0]"], asMap["[6:a:0]"]},
			StreamType: ST_AUDIO,
			Index:      len(output),
			Layout:     LAYOUT_51,
			WithProxy:  wideMatch(tags, []string{"proxy"}),
			WithHS:     false,
			Tags:       []string{"amerge_6"},
		})
	}
	//merge_2m
	if allTrue(
		wideMatch(inputList, merge_2m),
		len(output) == 0,
		asMap["[0:a:0]"].ChannelLayout == "mono",
		asMap["[0:a:1]"].ChannelLayout == "mono",
	) {
		output = append(output, OutputStream{
			inputs:     []InputStream{asMap["[0:a:0]"], asMap["[0:a:1]"]},
			StreamType: ST_AUDIO,
			Index:      len(output),
			Layout:     LAYOUT_STEREO,
			WithProxy:  wideMatch(tags, []string{"proxy"}),
			WithHS:     false,
			Tags:       []string{"amerge_stereo"},
		})
	}
	if len(output) == 0 {
		for _, stream := range inputs {
			switch stream.ChannelLayout {
			case LAYOUT_51, LAYOUT_STEREO:
				output = append(output, OutputStream{
					inputs:     []InputStream{asMap[stream.String()]},
					StreamType: ST_AUDIO,
					Index:      len(output),
					Layout:     stream.ChannelLayout,
					WithProxy:  wideMatch(tags, []string{"proxy"}),
					WithHS:     false,
				})
			}
		}
	}

	return output
}

func ListInputMaps(streams ...InputStream) []string {
	sl := []string{}
	for _, stream := range streams {
		sl = append(sl, stream.String())
	}
	return sl
}

func wideMatch(wide []string, narrow []string) bool {
	if len(narrow) > len(wide) {
		return false
	}
	for i, e := range narrow {
		if !foundInSlice(wide[i:], e) {
			return false
		}
	}
	return true
}

func foundInSlice(sl []string, elem string) bool {
	for _, s := range sl {
		if s == elem {
			return true
		}
	}
	return false
}

func inputSliceToMap(inputs []InputStream) map[string]InputStream {
	asmap := make(map[string]InputStream)
	for _, stream := range inputs {
		asmap[stream.String()] = stream
	}
	return asmap
}

func allTrue(bools ...bool) bool {
	for _, b := range bools {
		if !b {
			return false
		}
	}
	return true
}
