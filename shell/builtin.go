package shell

import (
	"mygo-sh/shell/commands"
)

func initializeCommands() {
	shell.Command_la()
	shell.Command_cat()
	shell.Command_clear()
	shell.Command_echo()
}
