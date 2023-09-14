package utils

type Transformer[T, V any] interface {
	Apply(value T) V
}

type genericTransformer[T, V any] struct {
	tx func(t T) V
}

func (g *genericTransformer[T, V]) Apply(value T) V {
	return g.tx(value)
}

func NewTransformer[T, V any](tx func(t T) V) Transformer[T, V] {
	return &genericTransformer[T, V]{
		tx: tx,
	}
}

func Map[T, V any](stream []T, tr Transformer[T, V]) []V {
	var conv = make([]V, len(stream))
	for i, v := range stream {
		conv[i] = tr.Apply(v)
	}
	return conv
}
