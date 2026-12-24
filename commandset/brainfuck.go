// Package commandset is include predefined interpreter commands.
package commandset

import (
	"bufio"
	"fmt"
	"os"

	"github.com/rytsh/brainit"
)

// Brainfuck is totaly brainfuck command set for brainit.
var Brainfuck = brainit.Cset{
	ZeroLoops: []brainit.LoopKey{
		{
			Begin: '[',
			End:   ']',
		},
	},
	Effects: map[rune]brainit.Effect{
		'>': {Move: 1},
		'<': {Move: -1},
		'+': {Add: 1},
		'-': {Add: -1},
	},
	Commands: map[rune]brainit.Exec{
		'.': func(i *brainit.Interpreter) error {
			fmt.Printf("%c", i.GetValue())
			return nil
		},
		',': func(i *brainit.Interpreter) error {
			in := bufio.NewReader(os.Stdin)
			r, _, _ := in.ReadRune()
			i.SetValue(r)
			return nil
		},
	},
}
