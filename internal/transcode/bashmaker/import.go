package bashmaker

type Import interface {
	OutPrefixBase() string
	OutDestination() string
}
