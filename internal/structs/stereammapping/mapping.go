package stereammapping

type Mapping struct {
	sourceFiles   []string
	sourceToIndex map[string]int
}

type streamMapper struct {
	inputFiles       []string
	requestedOutputs []string
	breakIfUndecided bool
}

func newStreamMapper(options ...MapperOption) *streamMapper {
	sm := streamMapper{}
	for _, modify := range options {
		modify(&sm)
	}
	return &sm
}

type MapperOption func(*streamMapper)

func InputFiles(paths ...string) MapperOption {
	return func(sm *streamMapper) {
		sm.inputFiles = paths
	}
}

func SafeMode() MapperOption {
	return func(sm *streamMapper) {
		sm.breakIfUndecided = true
	}
}

func RequestOutput(outputs ...string) MapperOption {
	return func(sm *streamMapper) {
		sm.requestedOutputs = outputs
	}
}

/*
распределить индексы для файлов
собрать карту входящих стримов
собрать перечень карт возможных комбинаций выхода
выбрать комбинацию выхода
собрать карту трансляции вход-->выход

распределение индексов:
сортировка по алфавиту
первая очередь: файлы имеющие видео
вторая очередь: аудио файлы
третья очередь: srt

*/
