package ds

type stackOperation int

const (
	pushOp stackOperation = iota + 1
	popOp
	emptyOp
	peekOp
)

type result[T any] struct {
	val   T
	empty bool
	err   error
}

type request[T any] struct {
	op       stackOperation
	val      T
	response chan result[T]
}

// ThreadSafeChannelStack serializes every operation through a single goroutine
// that owns the underlying stack. Call Close to stop that goroutine.
type ThreadSafeChannelStack[T any] struct {
	stack     Stack[T]
	requestCh chan request[T]
}

func NewThreadSafeStack[T any](s Stack[T]) *ThreadSafeChannelStack[T] {
	ts := &ThreadSafeChannelStack[T]{
		stack:     s,
		requestCh: make(chan request[T]),
	}
	go ts.serve()
	return ts
}

func (s *ThreadSafeChannelStack[T]) serve() {
	for req := range s.requestCh {
		switch req.op {
		case pushOp:
			s.stack.Push(req.val)
		case peekOp:
			top, err := s.stack.Peek()
			req.response <- result[T]{val: top, err: err}
		case emptyOp:
			req.response <- result[T]{empty: s.stack.Empty()}
		case popOp:
			top, err := s.stack.Pop()
			req.response <- result[T]{val: top, err: err}
		default:
			panic("unknown operation")
		}
	}
}

func (s *ThreadSafeChannelStack[T]) do(op stackOperation, val T) result[T] {
	response := make(chan result[T])
	s.requestCh <- request[T]{op: op, val: val, response: response}
	return <-response
}

// Push returns once the serving goroutine has received the value, so a later
// Pop from any goroutine observes it.
func (s *ThreadSafeChannelStack[T]) Push(val T) {
	s.requestCh <- request[T]{op: pushOp, val: val}
}

func (s *ThreadSafeChannelStack[T]) Peek() (T, error) {
	var zero T
	res := s.do(peekOp, zero)
	return res.val, res.err
}

func (s *ThreadSafeChannelStack[T]) Pop() (T, error) {
	var zero T
	res := s.do(popOp, zero)
	return res.val, res.err
}

func (s *ThreadSafeChannelStack[T]) Empty() bool {
	var zero T
	return s.do(emptyOp, zero).empty
}

// Close stops the serving goroutine. The stack must not be used afterwards.
func (s *ThreadSafeChannelStack[T]) Close() {
	close(s.requestCh)
}
