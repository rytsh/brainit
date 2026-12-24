package brainit

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// reference runs the code one by one without any optimization.
// It returns false if the code needs too many steps.
func reference(code string) ([]rune, bool) {
	var output []rune
	var stack []int

	begins, ends := map[int]int{}, map[int]int{}
	parent := make([]int, len(code))

	for pc, c := range code {
		if c == '[' {
			stack = append(stack, pc)
			ends[pc] = len(code)
		}

		parent[pc] = -1
		if len(stack) > 0 {
			parent[pc] = stack[len(stack)-1]
		}

		if c == ']' && len(stack) > 0 {
			begin := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			begins[pc], ends[begin] = begin, pc
		}
	}

	cells, position := map[int]rune{}, 0

	pc := 0
	for range 20000 {
		if pc >= len(code) {
			return append(output, cells[position], rune(position)), true
		}

		switch code[pc] {
		case '>':
			position++
		case '<':
			position--
		case '+':
			cells[position]++
		case '-':
			cells[position]--
		case '.':
			output = append(output, cells[position])
		case '!':
			if parent[pc] >= 0 {
				pc = ends[parent[pc]]
			}
		case '[':
			if cells[position] == 0 {
				pc = ends[pc]
			}
		case ']':
			if begin, ok := begins[pc]; ok && cells[position] != 0 {
				pc = begin
			}
		}
		pc++
	}

	return nil, false
}

func TestInterpreter_Random(t *testing.T) {
	parts := []string{
		"+", "+", "-", ">", "<", ">>>", "<<", ".", "[", "]", "!", "?",
		"[-]", "[+]", "[>]", "[<<]", "[->+<]", "[->++>-<<]", "[+>-<]", "[->+<<+>]", "[-", "[>",
	}
	set := Cset{
		Effects: map[rune]Effect{
			'>': {Move: 1}, '<': {Move: -1}, '+': {Add: 1}, '-': {Add: -1},
		},
		ZeroLoops: []LoopKey{{Begin: '[', End: ']'}},
	}

	checked := 0
	for seed := range uint64(50000) {
		r := rand.New(rand.NewPCG(seed, 0))

		var b strings.Builder
		for range r.IntN(30) {
			b.WriteString(parts[r.IntN(len(parts))])
		}
		code := b.String()

		want, ok := reference(code)
		if !ok {
			continue
		}
		checked++

		var got []rune
		i := NewInterpreter()
		i.AddCommandSet(set)
		i.AddCommand('.', func(i *Interpreter) error {
			got = append(got, i.GetValue())
			return nil
		})
		i.AddCommand('!', func(*Interpreter) error { return ErrExit })
		i.AddCommand('?', func(*Interpreter) error { return errors.New("ignored") })

		if err := i.Interpret(strings.NewReader(code)); err != nil {
			t.Fatal(err)
		}

		got = append(got, i.GetValue())
		if !slices.Equal(got, want[:len(want)-1]) {
			t.Fatalf("code %q = %v, want %v", code, got, want[:len(want)-1])
		}
	}

	if checked < 10000 {
		t.Fatalf("only %d programs checked", checked)
	}
	t.Log("checked programs:", checked)
}

func TestInterpreter_Simplify(t *testing.T) {
	i := NewInterpreter()
	i.AddCommandSet(Cset{
		Effects:   map[rune]Effect{'>': {Move: 1}, '<': {Move: -1}, '+': {Add: 1}, '-': {Add: -1}},
		ZeroLoops: []LoopKey{{Begin: '[', End: ']'}},
	})

	var p program
	for _, key := range "[[-][>>][->+<]" {
		switch key {
		case '[':
			p.begin(i.executor[key])
		case ']':
			p.end(i.executor[key])
		default:
			p.add(i.executor[key])
		}
	}

	var kinds []opKind
	for _, o := range p.code {
		kinds = append(kinds, o.kind)
	}

	if want := []opKind{opZeroLoop, opClear, opScan, opMultiply, opClear}; !slices.Equal(kinds, want) {
		t.Errorf("kinds = %v, want %v", kinds, want)
	}
}
