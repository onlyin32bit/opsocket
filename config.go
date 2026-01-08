package opsocket

type ExecutionStrategy uint8

const (
	Sequential ExecutionStrategy = 0
	Concurrent ExecutionStrategy = 1
)
