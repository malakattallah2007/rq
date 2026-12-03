package parser

func Free(n Node) {
	switch node := n.(type) {

	case And:
		Free(node.L)
		Free(node.R)

	case Or:
		Free(node.L)
		Free(node.R)

	case Not:
		Free(node.X)

	case Compare:
		// no children to free
	}
}
