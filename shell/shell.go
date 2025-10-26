package shell

import (
	"bufio"
	"fmt"
	"log"
	"mygo-sh/command"
	"mygo-sh/parser"
	"os"
	"strings"
)

func ShellStart() {
	reader := bufio.NewReader(os.Stdin)

	initializeCommands()

	for {
		fmt.Print("mygo-sh ~ ")

		line, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("[mygo-sh] error: %s\n", err)
			continue
		}

		line = strings.TrimRight(line, "\r\n")

		parser := parser.NewParser(line)
		arguments, err := parser.Parse()
		if err != nil {
			log.Printf("Error: %s\n\n", err)
			continue
		}

		cmd := arguments[0].Value
		err = command.ExecCommand(cmd, arguments[1:])

		if err != nil {
			log.Printf("%s: Error: %s\n\n", cmd, err)
			continue
		}
	}
}
