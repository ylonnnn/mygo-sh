package shell

import (
	"fmt"
	"mygo-sh/command"
	"mygo-sh/parser"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

func displayEntries(entries []os.DirEntry) error {
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return err
		}

		var owner, group string = "?", "?"
		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			userId := strconv.FormatUint(uint64(stat.Uid), 10)

			if usr, err := user.LookupId(userId); err == nil {
				owner = usr.Username
			} else {
				owner = userId
			}

			groupId := strconv.FormatUint(uint64(stat.Gid), 10)
			if grp, err := user.LookupGroupId(groupId); err == nil {
				group = grp.Name
			} else {
				owner = groupId
			}
		}

		fmt.Printf("%s 1 %s %s %s %s\n", info.Mode(), owner, group, info.ModTime().Local().Format("Jan 2 15:04"), info.Name())

	}

	return nil
}

func displayDir(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	return displayEntries(entries)
}

func Command_la() {
	command.CreateCommand("la").Overload([]command.CommandParameter{}, func(command *command.Command, arguments []parser.Argument) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}

		return displayDir(cwd)
	}).Overload([]command.CommandParameter{
		{
			Validator: func(argument *parser.Argument) bool {
				return len(argument.Value) > 0
			},
		},
	}, func(command *command.Command, arguments []parser.Argument) error {
		return displayDir(arguments[0].Value)
	})
}
