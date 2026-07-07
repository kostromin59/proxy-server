package event

//go:generate go tool mockgen -destination ./mocks/async_dispatcher.go -package eventmock . AsyncDispatcher
type AsyncDispatcher interface {
	AsyncDispatch(v any)
}

//go:generate go tool mockgen -destination ./mocks/sync_dispatcher.go -package eventmock . SyncDispatcher
type SyncDispatcher interface {
	Dispatch(v any)
}
