package rangechain

import (
	"iter"

	"github.com/halprin/rangechain/v2/internal/generator"
	"github.com/halprin/rangechain/v2/keyvalue"
)

// FromSlice starts the chain with the supplied slice. Pass `arr[:]` for an array.
// Chaining and terminating methods can now be called on the result.
func FromSlice[T any](slice []T) *Link[T] {
	return newLink(generator.FromSlice(slice))
}

// FromChannel starts the chain with the supplied channel.
// Chaining and terminating methods can now be called on the result.
func FromChannel[T any](channel <-chan T) *Link[T] {
	return newLink(generator.FromChannel(channel))
}

// FromMap starts the chain with the supplied map. Each chain element is a `keyvalue.KeyValuer[K, V]` from `github.com/halprin/rangechain/v2/keyvalue`.
// Chaining and terminating methods can now be called on the result.
func FromMap[K comparable, V any](aMap map[K]V) *Link[keyvalue.KeyValuer[K, V]] {
	return newLink(generator.FromMap(aMap))
}

// FromIterator starts the chain with the supplied iterator.
// Chaining and terminating methods can now be called on the result.
func FromIterator[T any](anIterator iter.Seq[T]) *Link[T] {
	return newLink(generator.FromIterator(anIterator))
}

// FromSeq2 starts the chain with the supplied iter.Seq2 of key/value pairs.
// Chaining and terminating methods can now be called on the result. The singular value used to represent the key and value pairs is `keyvalue.KeyValuer` of `github.com/halprin/rangechain/v2/keyvalue`.
func FromSeq2[K, V any](seq iter.Seq2[K, V]) *Link[keyvalue.KeyValuer[K, V]] {
	return newLink(generator.FromSeq2(seq))
}
