package parser

type ArgumentType int

const (
	ARG_COMMAND ArgumentType = iota
	ARG_FLAG

	ARG_INT
	ARG_FLOAT
	ARG_BOOL
	ARG_STR
)

type Argument struct {
	Parser *Parser
	Value  string
	Pos    int
	Type   ArgumentType
}

func NewArgument(parser *Parser, startingPos int, argType ArgumentType) Argument {
	return Argument{
		Parser: parser,
		Value:  parser.Source[startingPos:parser.Pos],
		Pos:    startingPos,
		Type:   argType,
	}
}
