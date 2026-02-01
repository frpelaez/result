package result

// Core type of the result package
type Result[T any] struct {
	value T
	err   error
}

// Constructor for the Ok case
func Ok[T any](value T) Result[T] {
	return Result[T]{
		value: value,
	}
}

// Constructor for the Error case
func Err[T any](err error) Result[T] {
	return Result[T]{
		err: err,
	}
}

// Constructor for wrapping (value, error) tuples
//
// Useful to call over a function call that returns (value T, err error)
//
// Example:
//
//     res := result.Wrap(os.Open("file.txt"))
func Wrap[T any](value T, err error) Result[T] {
	return Result[T]{
		value: value,
		err:   err,
	}
}

// Checks if a Result T is the Ok variant
func (r Result[T]) IsOk() bool {
	return r.err == nil
}

// Checks if a Result T is the Err variant
func (r Result[T]) IsErr() bool {
	return r.err != nil
}

// Gives acces to the inner error. Might return nil
func (r Result[T]) Error() error {
	return r.err
}

// Returns the value T wrapped in the Ok case. Panics (crashes) in the Err case
func (r Result[T]) Unwrap() T {
	if r.err != nil {
		panic("Cannot unwrap the Err variant of Result[T]")
	}
	return r.value
}

// Same as Unwrap, but allows a message to be passed in case of panicking in the Err case
func (r Result[T]) Expect(msg string) T {
	if r.err != nil {
		panic(msg)
	}
	return r.value
}

// Returns the wrapped value T in the Ok case and the defaultValue passed in in the Err case
func (r Result[T]) UnwrapOr(defaultValue T) T {
	if r.err != nil {
		return defaultValue
	}
	return r.value
}

// Returns the wrapped value T in the Ok case and the default 'zero-value' of type T in the Err case
func (r Result[T]) UnwrapOrDefault() T {
	if r.err != nil {
		return *new(T)
	}
	return r.value
}

// Returns the wrapped value T in the Ok case and the value procuced by the passed function in the Err case
//
// Note that the producer function takes an error that, in practice, is the wrapped error contained in Result[T]
func (r Result[T]) UnwrapOrElse(fn func(err error) T) T {
	if r.err != nil {
		return fn(r.err)
	}
	return r.value
}

// Transforms a Result T into a Result U via the passed function in the Ok case. Propagates the error in the Err case
func Map[T, U any](r Result[T], fn func(T) U) Result[U] {
	if r.err != nil {
		return Err[U](r.err)
	}
	return Ok(fn(r.value))
}

// Transforms the wrapped error via the passed function in the Err case. Returns the result unchanged in the Ok case
func (r Result[T]) MapErr(fn func(error) error) Result[T] {
	if r.err != nil {
		return Err[T](fn(r.err))
	}
	return r
}

// Returns the value producen by the passed function using the wrapped value in the Ok case. Propagates the error in the Err case.
//
// Usefull to chain various operations that might fail
func AndThen[T, U any](r Result[T], fn func(T) Result[U]) Result[U] {
	if r.err != nil {
		return Err[U](r.err)
	}
	return fn(r.value)
}

// Executes onOk in the Ok case and onErr in the Err case
func (r Result[T]) Match(onOk func(T), onErr func(error)) {
	if r.err != nil {
		onErr(r.err)
	}
	onOk(r.value)
}
