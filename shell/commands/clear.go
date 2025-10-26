package shell

import (
	"fmt"
	"mygo-sh/command"
	"mygo-sh/parser"
)

func Command_clear() {
	command.CreateCommand("clear").Overload([]command.CommandParameter{}, func(command *command.Command, arguments []parser.Argument) error {
		fmt.Print("\033[H\033[2J")

		return nil
	})
}
