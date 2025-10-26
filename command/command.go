package command

import (
	"fmt"
	"math"
	"mygo-sh/parser"
)

type Command struct {
	Name      string
	overloads []CommandOverload
}

type CommandParameterVariadicArgumentValidator func(arguments []parser.Argument) bool
type CommandParameterArgumentValidator func(argument *parser.Argument) bool

type CommandParameter struct {
	VariadicValidator CommandParameterVariadicArgumentValidator
	Validator         CommandParameterArgumentValidator
}

type CommandOverloadHandler func(command *Command, arguments []parser.Argument) error

type CommandOverload struct {
	parameters []CommandParameter
	overload   CommandOverloadHandler
}

var Commands = make(map[string]*Command)

func CreateCommand(name string) *Command {
	Commands[name] = &Command{
		Name:      name,
		overloads: []CommandOverload{},
	}

	return Commands[name]
}

func GetCommand(name string) *Command {
	command := Commands[name]
	if command == nil {
		return nil
	}

	return command
}

func ExecCommand(name string, arguments []parser.Argument) error {
	command := GetCommand(name)
	if command == nil {
		return fmt.Errorf("unknown command: '%s'", name)
	}

	var _overload *CommandOverload = nil
	_match := -1

	for _, overload := range command.overloads {
		matches := overload.Match(arguments)
		if matches < _match {
			continue
		}

		_overload = &overload
		_match = matches
	}

	if _overload == nil {
		return fmt.Errorf("unknown command overload for '%s'", name)
	}

	return _overload.overload(command, arguments)
}

func (self *Command) Overload(parameters []CommandParameter, handler CommandOverloadHandler) *Command {
	self.overloads = append(self.overloads, CommandOverload{
		parameters: parameters,
		overload:   handler,
	})

	return self
}

func (self *CommandOverload) Match(arguments []parser.Argument) int {
	pArgMatches := 0
	argLen := len(arguments)

	if argLen == 0 {
		if len(self.parameters) == argLen {
			return math.MaxInt64
		}
	}

	for i, param := range self.parameters {
		if param.VariadicValidator != nil && param.VariadicValidator(arguments) {
			return math.MaxInt64
		}

		if param.Validator == nil || i >= argLen {
			break
		}

		argument := arguments[i]

		if param.Validator(&argument) {
			pArgMatches += 1
			continue
		}

		break
	}

	return pArgMatches
}
