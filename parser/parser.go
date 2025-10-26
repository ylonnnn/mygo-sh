package parser

import (
	"errors"
	"fmt"
	"unicode"
)

type Parser struct {
	Source string
	Pos    int
}

func NewParser(source string) Parser {
	return Parser{
		Source: source,
		Pos:    0,
	}
}

func (self *Parser) Eof() bool {
	return self.Pos >= len(self.Source)
}

func (self *Parser) Current() (byte, error) {
	if self.Pos == 0 || self.Eof() {
		return 0, errors.New("cannot access bytes outside of source")
	}

	return self.Source[self.Pos-1], nil
}

func (self *Parser) Peek() (byte, error) {
	if self.Eof() {
		return 0, errors.New("already reached EOF")
	}

	return self.Source[self.Pos], nil
}

func (self *Parser) Peekn(offset int) (byte, error) {
	newPos := self.Pos + offset
	if newPos >= len(self.Source) {
		return 0, errors.New("cannot access bytes outside of source")
	}

	return self.Source[newPos], nil
}

func (self *Parser) Next() (byte, error) {
	if self.Eof() {
		return 0, errors.New("already reached EOF")
	}

	char := self.Source[self.Pos]
	self.Pos += 1

	return char, nil
}

func (self *Parser) Consume() {
	self.Pos += 1
}

func (self *Parser) Match(expected byte) bool {
	char, err := self.Peek()
	if err != nil {
		return false
	}

	if expected != char {
		return false
	}

	self.Consume()
	return true
}

func (self *Parser) repetitiveConsumption(predicate func(parser *Parser, char byte) bool) {
	for char, err := self.Peek(); err == nil && predicate(self, char); char, err = self.Peek() {
		self.Consume()
	}
}

func (self *Parser) IgnoreWhitespaces() {
	self.repetitiveConsumption(func(parser *Parser, char byte) bool {
		return unicode.IsSpace(rune(char))
	})
}

func (self *Parser) ReadCommand() {
	self.repetitiveConsumption(func(parser *Parser, char byte) bool {
		return !unicode.IsSpace(rune(char))
	})
}

func (self *Parser) readCharSequence(term byte) bool {
	self.repetitiveConsumption(func(parser *Parser, char byte) bool {
		if char == '\\' {
			self.Consume()
			return true
		}

		return char != term
	})

	char, err := self.Peek()
	if err != nil {
		return false
	}

	return char == term
}

func (self *Parser) ReadString() bool {
	self.Consume()
	res := self.readCharSequence('"')
	self.Consume()

	return res
}

func isDigit(base int, char byte) bool {
	switch base {
	case 2:
		return char == '0' || char == '1'
	case 8:
		return char >= '0' && char <= '7'
	case 10:
		return unicode.IsDigit(rune(char))
	case 16:
		return unicode.IsDigit(rune(char)) || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')
	}

	return false
}

func (self *Parser) readInt(base int) {
	self.repetitiveConsumption(func(parser *Parser, char byte) bool {
		return isDigit(base, char)
	})
}

var numericPrefixes = map[byte]int{
	'b': 2,
	'o': 8,
	'x': 16,
}

func (self *Parser) ReadNumeric(arguments *[]Argument) error {
	pos := self.Pos

	char, err := self.Peek()
	if err != nil {
		return err
	}

	base := 10

	// Prefixed Number (0b, 0o, 0x)
	if char == '0' {
		self.Consume()

		pref, err := self.Peek()
		if err != nil {
			return err
		}

		if !unicode.IsDigit(rune(pref)) {
			if b, ok := numericPrefixes[pref]; ok {
				self.Consume()

				base = b
			} else {
				return fmt.Errorf("invalid numeric prefix: '%c'", pref)
			}
		}
	}

	self.readInt(base)

	char, err = self.Peek()
	if char == '.' || err == nil {
		self.Consume()

		self.readInt(base)
		*arguments = append(*arguments, NewArgument(self, pos, ARG_FLOAT))

		return nil
	}

	*arguments = append(*arguments, NewArgument(self, pos, ARG_INT))
	return nil
}

func (self *Parser) Parse() ([]Argument, error) {
	arguments := make([]Argument, 0, 8)

	for !self.Eof() {
		char, err := self.Peek()
		if err != nil {
			break
		}

		pos := self.Pos

		if unicode.IsSpace(rune(char)) {
			self.IgnoreWhitespaces()
			continue
		}

		if unicode.IsLetter(rune(char)) {
			self.ReadCommand()
			arguments = append(arguments, NewArgument(self, pos, ARG_COMMAND))

			continue
		}

		if unicode.IsDigit(rune(char)) {
			if err := self.ReadNumeric(&arguments); err != nil {
				return arguments, err
			}

			continue
		}

		switch char {
		case '"':
			if !self.ReadString() {
				return arguments, errors.New("unterminated string")
			}

			arguments = append(arguments, NewArgument(self, pos, ARG_STR))

			continue

		// Flags
		case '-':
			char, err := self.Peekn(1)
			if err != nil {
				break
			}

			// Negative Numeric
			if unicode.IsDigit(rune(char)) {
				self.Consume()
				if err := self.ReadNumeric(&arguments); err != nil {
					return arguments, err
				}

				continue
			}

			// --
			if self.Match('-') {
				self.Consume()
			}

			// -f | --flag
			self.ReadCommand()
			arguments = append(arguments, NewArgument(self, pos, ARG_FLAG))

			continue
		}
	}

	return arguments, nil
}
