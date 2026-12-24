// Package brainit a customizable rune interpreter.
//
// Source code and other details for the project are available at GitHub:
//
//	https://github.com/rytsh/brainit
package brainit

import (
	"bufio"
	"errors"
	"io"

	"github.com/rytsh/casset"
)

// ErrExit should throw for exiting loop.
var ErrExit = errors.New("brainit: exit loop")

// Exec is function signature, usable for add new ones.
type Exec func(*Interpreter) error

// LoopKey to record new new loop runes.
type LoopKey struct {
	Begin rune
	End   rune
}

// Effect describes a simple command, moves in the memory and then adds to the value.
// Consecutive effects are merged and loops which only have effects could run in one step.
type Effect struct {
	Move int
	Add  rune
}

// Cset for commands sets.
type Cset struct {
	LoopCommands map[LoopKey]Exec
	Commands     map[rune]Exec
	// Effects are faster alternative of Commands.
	Effects map[rune]Effect
	// ZeroLoops are faster alternative of LoopCommands, loops run until the current value is zero.
	ZeroLoops []LoopKey
}

// Interpreter is main struct hold all memory and executors.
type Interpreter struct {
	memory   *casset.Tape[rune]
	executor map[rune]command
	loopKeys []LoopKey
}

// Init is initialize a Interpreter.
func (i *Interpreter) Init() *Interpreter {
	i.memory = casset.NewTape[rune]()
	i.executor = make(map[rune]command)

	return i
}

// AddCommand for record new function to specific key.
func (i *Interpreter) AddCommand(key rune, fn Exec) {
	i.executor[key] = command{kind: opExec, exec: fn}
}

// AddLoopCommand for record new function to specific loop keys.
func (i *Interpreter) AddLoopCommand(begin rune, end rune, fn Exec) {
	i.addLoop(begin, end, command{kind: opExec, exec: fn})
}

// AddEffect for record a simple command to specific key.
func (i *Interpreter) AddEffect(key rune, effect Effect) {
	i.executor[key] = command{kind: opStep, effect: effect}
}

// AddZeroLoop for record a loop which runs until the current value is zero.
func (i *Interpreter) AddZeroLoop(begin rune, end rune) {
	i.addLoop(begin, end, command{kind: opZeroLoop})
}

func (i *Interpreter) addLoop(begin rune, end rune, c command) {
	i.executor[begin] = c
	i.executor[end] = c
	i.loopKeys = append(i.loopKeys, LoopKey{
		Begin: begin,
		End:   end,
	})
}

// AddCommandSet for record new command sets.
func (i *Interpreter) AddCommandSet(c Cset) {
	for key, value := range c.Commands {
		i.AddCommand(key, value)
	}

	for key, value := range c.LoopCommands {
		i.AddLoopCommand(key.Begin, key.End, value)
	}

	for key, value := range c.Effects {
		i.AddEffect(key, value)
	}

	for _, key := range c.ZeroLoops {
		i.AddZeroLoop(key.Begin, key.End)
	}
}

// GetValue is return current value in a current memory.
func (i *Interpreter) GetValue() rune {
	return i.memory.GetValue()
}

// SetValue is setting a value in a current memory.
func (i *Interpreter) SetValue(v rune) {
	i.memory.SetValue(v)
}

// Next is move to next memory area.
func (i *Interpreter) Next() {
	i.memory.Move(1)
}

// Prev is move to previous memory area.
func (i *Interpreter) Prev() {
	i.memory.Move(-1)
}

// ClearMemory erase all mem and set zero of current pointer.
func (i *Interpreter) ClearMemory() {
	i.memory.Clear()
}

func (i *Interpreter) checkBegin(key rune) bool {
	for _, v := range i.loopKeys {
		if v.Begin == key {
			return true
		}
	}

	return false
}

func (i *Interpreter) checkEnd(key rune) bool {
	for _, v := range i.loopKeys {
		if v.End == key {
			return true
		}
	}

	return false
}

// Interpret is a runner.
// Commands outside of loops run immediately, a loop runs after its end is read.
// If input ends inside of a loop, commands read so far still run.
// if reader get error other than io.EOF, return it.
func (i *Interpreter) Interpret(r io.Reader) error {
	reader := bufio.NewReader(r)

	var p program

	for {
		// read a rune
		key, _, err := reader.ReadRune()
		if err != nil {
			p.closeAll()
			i.run(p.code)

			if err == io.EOF {
				return nil
			}

			return err
		}

		// check keyword is exist
		c, exist := i.executor[key]
		if !exist {
			continue
		}

		switch {
		case i.checkBegin(key):
			p.begin(c)
		case i.checkEnd(key):
			if len(p.loops) == 0 {
				// end without begin
				continue
			}

			p.end(c)

			if len(p.loops) == 0 {
				i.run(p.code)
				p.code = p.code[:0]
			}
		case len(p.loops) == 0:
			if c.kind == opStep {
				i.apply(c.effect)
			} else {
				_ = c.exec(i)
			}
		default:
			p.add(c)
		}
	}
}

// NewInterpreter is helps to initialize new interpreter and return it.
func NewInterpreter() *Interpreter {
	i := new(Interpreter).Init()
	return i
}
