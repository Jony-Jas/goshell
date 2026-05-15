package parser

type Node any

type CommandNode struct {
	Args []string
}

type RedirectNode struct {
	Command  Node
	Operator string
	File     string
}

type PipelineNode struct {
	Node []Node
}
