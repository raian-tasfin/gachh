// General Traversal
package core

type ChildrenFunc[N any, S any] func(N, S) ([]N, error)
type Visitor[N any, S any] func(N, S) error

// General Depth-Fast Search traversal.
// The user is responsible for managing visited state thrugh state, if
// required.
// Arguments:
//   root   current root
//   state  opque variable holding state used by hooks
//   enter  hook run upon entering any node
//   leave  hook run before leaving any node
func DFS[N any, S any](
	root N,
	state *S,
	childrenFn ChildrenFunc[N, *S],
	enter Visitor[N, *S],
	leave Visitor[N, *S],
) error {
	// enter hook
	if enter != nil {
		if err := enter(root, state); err != nil {
			return err
		}
	}
	// fetch children
	children, err := childrenFn(root, state)
	if err != nil {
		return err
	}
	// traverse children
	for _, child := range children {
		if err := DFS(child, state, childrenFn, enter, leave); err != nil {
			return err
		}
	}
	// leave children
	if leave != nil {
		if err := leave(root, state); err != nil {
			return err
		}
	}
	return nil
}
