package brainit

import (
	"strings"
	"testing"
)

var i = NewInterpreter()

func init() {
	i.AddCommand('+', func(i *Interpreter) error {
		i.SetValue(i.GetValue() + 1)
		return nil
	})

	i.AddCommand('>', func(i *Interpreter) error {
		i.Next()
		return nil
	})

	i.AddCommand('<', func(i *Interpreter) error {
		i.Prev()
		return nil
	})

	i.AddLoopCommand('(', ')', func(i *Interpreter) error {
		if i.GetValue() == 0 {
			return ErrExit
		}
		return nil
	})
}

func TestInterpreter_ClearMemory(t *testing.T) {
	test := strings.NewReader("++(>++>)>")
	if err := i.Interpret(test); err != nil {
		t.Error(err)
	}

	i.ClearMemory()
	for offset := -10; offset <= 10; offset++ {
		if *i.memory.At(offset) != 0 {
			t.Error("memory clear failed!")
		}
	}
}

func TestInterpreter_SKIPSTACK(t *testing.T) {
	i.ClearMemory()
	test := strings.NewReader("(>++>)<")
	if err := i.Interpret(test); err != nil {
		t.Error(err)
	}

	if got := i.GetValue(); got != rune(0) {
		t.Error("Mistake in reader!, got: ", got)
	}

	i.ClearMemory()

	test = strings.NewReader("+++[>++>++[<+>-]++[<+>-]<<-]")
	if err := i.Interpret(test); err != nil {
		t.Error(err)
	}
	if got := i.GetValue(); got != rune(3) {
		t.Error("Mistake in reader!, got: ", got)
	}

	i.ClearMemory()
}

func TestInterpreter_NotPossible(t *testing.T) {
	i.ClearMemory()
	test := strings.NewReader("(>++>))<")
	if err := i.Interpret(test); err != nil {
		t.Error(err)
	}

	if got := i.GetValue(); got != rune(0) {
		t.Error("Mistake in reader!, got: ", got)
	}

	i.ClearMemory()
}

func TestInterpreter_UnclosedLoop(t *testing.T) {
	i.ClearMemory()
	if err := i.Interpret(strings.NewReader("+(>+++")); err != nil {
		t.Error(err)
	}
	if got := i.GetValue(); got != rune(3) {
		t.Error("Commands of unclosed loop should run, got: ", got)
	}

	i.ClearMemory()
	if err := i.Interpret(strings.NewReader("(+++(+)+")); err != nil {
		t.Error(err)
	}
	if got := i.GetValue(); got != rune(0) {
		t.Error("Unclosed loop should be skipped, got: ", got)
	}

	i.ClearMemory()
}

func TestInterpreter_ExitFromCommand(t *testing.T) {
	i := NewInterpreter()
	i.AddCommand('+', func(i *Interpreter) error {
		i.SetValue(i.GetValue() + 1)
		return nil
	})
	i.AddCommand('!', func(*Interpreter) error { return ErrExit })
	i.AddLoopCommand('(', ')', func(*Interpreter) error { return nil })

	if err := i.Interpret(strings.NewReader("!+((+!+)+!+)+")); err != nil {
		t.Error(err)
	}
	if got := i.GetValue(); got != rune(4) {
		t.Error("ErrExit should exit only from the inner loop, got: ", got)
	}
}
