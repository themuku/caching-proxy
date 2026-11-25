package interfaces

type CacheInterface[T any] interface {
	Set(key string, data T) error
	Get(key string) (T, error)
}
