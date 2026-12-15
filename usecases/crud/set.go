package crud

type Repository[T any] interface {
	Paginator[T]
	Finder[T]
	Creator[T]
	Saver[T]
	Deleter[T]
}

// Set wires all five for a domain that has no rules of its own.
type Set[T any] struct {
	List   List[T]
	Find   Find[T]
	Create Create[T]
	Update Update[T]
	Delete Delete[T]
}

func NewSet[T any](repo Repository[T]) Set[T] {
	return Set[T]{
		List:   List[T]{repo},
		Find:   Find[T]{repo},
		Create: Create[T]{repo},
		Update: Update[T]{repo},
		Delete: Delete[T]{repo},
	}
}
