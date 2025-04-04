package product

type SourceInfo struct {
	FileName          string            `json:"File"`
	StreamPurpose     string            `json:"Purpose,omitempty"`
	StreamCodec       string            `json:"Codec Type,omitempty"`
	StreamNum         int               `json:"Stream Number,omitempty"`
	Channels          int               `json:"Channel Number,omitempty"`
	Width             int               `json:"Width,omitempty"`
	Height            int               `json:"Height,omitempty"`
	Duration          float64           `json:"Actual Duration,omitempty"`
	TranscodeConserns map[string]string `json:"Transcode Issue/Decidion,omitempty"`
}

func NewSourceInfo() *SourceInfo {
	si := SourceInfo{}
	si.TranscodeConserns = make(map[string]string)
	return &si
}
