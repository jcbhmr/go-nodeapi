package xsync

import "sync"

type MutexValue[T any] struct {
	mu sync.Mutex
	value T
}

func NewMutexValue[T any](value T) *MutexValue[T] {
	return &MutexValue[T]{
		value: value,
	}
}

func (m *MutexValue[T]) Lock() MutexValueGuard[T] {
	m.mu.Lock()
	return MutexValueGuard[T]{mu: m}
}

type MutexValueGuard[T any] struct {
	mu *MutexValue[T]
}

func (g MutexValueGuard[T]) Value() *T {
	return &g.mu.value
}

func (g MutexValueGuard[T]) Unlock() {
	g.mu.mu.Unlock()
	g.mu = nil
}