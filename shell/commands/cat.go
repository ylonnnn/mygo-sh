package shell

import (
	"fmt"
	"mygo-sh/command"
	"mygo-sh/parser"
	"os"
)

func Command_cat() {
	command.CreateCommand("cat").Overload([]command.CommandParameter{
		{
			Validator: func(argument *parser.Argument) bool {
				return len(argument.Value) > 0
			},
		},
	}, func(command *command.Command, arguments []parser.Argument) error {
		path := arguments[0].Value

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		fmt.Printf("%s\n", string(content))

		return nil
	})
}
