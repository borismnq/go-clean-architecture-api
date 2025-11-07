package bp

type UseCase[Params, Response any] interface {
	Run(*Params) (*Response, error)
}
