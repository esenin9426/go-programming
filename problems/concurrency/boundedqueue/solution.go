// Package boundedqueue — LeetCode 1188. Design Bounded Blocking Queue.
package boundedqueue

// BoundedBlockingQueue — в Go это буквально буферизированный канал:
// отправка блокируется, когда буфер полон, чтение — когда пуст.
type BoundedBlockingQueue struct {
	ch chan int
}

func New(capacity int) *BoundedBlockingQueue {
	return &BoundedBlockingQueue{ch: make(chan int, capacity)}
}

func (q *BoundedBlockingQueue) Enqueue(element int) { q.ch <- element }
func (q *BoundedBlockingQueue) Dequeue() int        { return <-q.ch }
func (q *BoundedBlockingQueue) Size() int           { return len(q.ch) }
