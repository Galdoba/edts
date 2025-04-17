package product

type Film struct {
	OutBase     string
	Destination string
	Video       Video
	Audio       []Audio
	Subtitles   Subtitle
}

func NewFilm(options ...ProductOption) (Film, error) {
	f := Film{}
	for _, set := range options {
		set(&f)
	}
	f.Video.Proxy = true
	for i := range f.Audio {
		f.Audio[i].Proxy = true
	}
	return f, nil
}

func (f Film) ToFilterComplex() *filterComplex {
	fcSlice := []*filterComplex{f.Video.ToFilterComplex()}
	for _, aud := range f.Audio {
		fcSlice = append(fcSlice, aud.ToFilterComplex())
	}
	return merge(fcSlice...)
}

type ProductOption func(*Film)

func WithVideo(video Video) ProductOption {
	return func(f *Film) {
		f.Video = video
	}
}

func WithAudio(audio ...Audio) ProductOption {
	return func(f *Film) {
		f.Audio = audio
	}
}

func WithSubtitles(subtitles Subtitle) ProductOption {
	return func(f *Film) {
		f.Subtitles = subtitles
	}
}

func WithHardsubs(hardsubs ...Hardsub) ProductOption {
	return func(f *Film) {
		f.Video.Hardsubs = append(f.Video.Hardsubs, hardsubs...)
	}
}
