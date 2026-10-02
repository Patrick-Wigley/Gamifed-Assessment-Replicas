package main

type Queue[T any] []T

// If not empty, returns: item, true - otherwise: nil, false
func (q *Queue[T]) dequeue() (any, bool) {

	if len(*q) == 0 {
		return nil, false
	} else {
		item := (*q)[0]
		*q = (*q)[1:]
		return item, true
	}
}

func (q *Queue[T]) enqueue(item T) {
	*q = append(*q, item)
}
