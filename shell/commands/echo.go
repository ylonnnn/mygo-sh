package shell

import (
	"fmt"
	"mygo-sh/command"
	"mygo-sh/parser"
	"strings"
)

func Command_echo() {
	command.CreateCommand("echo").Overload([]command.CommandParameter{{
		VariadicValidator: func(arguments []parser.Argument) bool {
			return len(arguments) >= 0
		},
	}}, func(command *command.Command, arguments []parser.Argument) error {
		argLen := len(arguments)
		if argLen == 0 {
			return nil
		}

		source := strings.Trim(arguments[0].Parser.Source[len(command.Name):], "\r\n ")
		fmt.Println(source)

		return nil
	})
}
