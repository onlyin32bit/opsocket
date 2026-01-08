package opsocket

type Socket struct {
}

type Config struct {
	ExecutionStrategy ExecutionStrategy
}

func New() *Socket {
	s := &Socket{}
	return s
}
