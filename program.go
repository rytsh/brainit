package brainit

type opKind uint8

const (
	opStep     opKind = iota // only effect
	opExec                   // run a function
	opZeroLoop               // begin of a zero loop
	opZeroEnd                // end of a zero loop
	opScan                   // move with stride until value is zero
	opMultiply               // add value * factor to the value at offset
	opClear                  // set value to zero
)

// command is a registered command.
type command struct {
	kind   opKind
	effect Effect
	exec   Exec
}

// op is a compiled command of a loop, positions are indexes in the code.
type op struct {
	kind   opKind
	factor rune
	effect Effect // applied before the op
	offset int    // stride of scan or offset of multiply
	next   int    // position to continue
	loop   int    // begin position of the loop which this command belongs
	exit   int    // position after the loop, only valid for begin commands
	exec   Exec
}

// program is the code of the current outermost loop.
type program struct {
	code    []op
	loops   []int  // begin positions of open loops
	pending Effect // merged effects which are not in the code yet
}

// emit appends op to the code with pending effect.
func (p *program) emit(o op) {
	o.effect = p.pending
	p.pending = Effect{}
	p.code = append(p.code, o)
}

func (p *program) flush() {
	if p.pending != (Effect{}) {
		p.emit(op{kind: opStep, next: len(p.code) + 1})
	}
}

func (p *program) add(c command) {
	if c.kind != opStep {
		p.emit(op{kind: c.kind, exec: c.exec, next: len(p.code) + 1, loop: p.loops[len(p.loops)-1]})

		return
	}

	// effect moves first, cannot merge a move after an add
	if c.effect.Move != 0 && p.pending.Add != 0 {
		p.flush()
	}

	p.pending.Move += c.effect.Move
	p.pending.Add += c.effect.Add
}

func (p *program) begin(c command) {
	position := len(p.code)
	p.loops = append(p.loops, position)
	p.emit(op{kind: c.kind, exec: c.exec, next: position + 1, loop: position})
}

func (p *program) end(c command) {
	begin := p.loops[len(p.loops)-1]
	p.loops = p.loops[:len(p.loops)-1]

	if c.kind == opZeroLoop {
		if p.code[begin].kind == opZeroLoop && p.simplify(begin) {
			return
		}

		c.kind = opZeroEnd
	}

	p.emit(op{kind: c.kind, exec: c.exec, next: begin + 1, loop: begin})
	p.code[begin].exit = len(p.code)
}

// closeAll ends the code while loops are still open.
func (p *program) closeAll() {
	p.flush()

	for _, begin := range p.loops {
		p.code[begin].exit = len(p.code)
	}
}

// simplify replaces the last zero loop with ops which don't need a loop, if possible.
func (p *program) simplify(begin int) bool {
	body := p.code[begin+1:]

	// [>>>]
	if len(body) == 0 && p.pending.Add == 0 && p.pending.Move != 0 {
		stride := p.pending.Move
		p.pending = p.code[begin].effect
		p.code = p.code[:begin]
		p.emit(op{kind: opScan, offset: stride, next: begin + 1})

		return true
	}

	// [-] or [->++>+<<], should come back to same place and change the counter by one
	var targets []Effect
	var counter rune
	position := 0

	visit := func(e Effect) {
		position += e.Move
		if position == 0 {
			counter += e.Add
		} else if e.Add != 0 {
			targets = append(targets, Effect{Move: position, Add: e.Add})
		}
	}

	for _, o := range body {
		if o.kind != opStep {
			return false
		}

		visit(o.effect)
	}

	visit(p.pending)

	if position != 0 || (counter != 1 && counter != -1) {
		return false
	}

	p.pending = p.code[begin].effect
	p.code = p.code[:begin]

	for _, target := range targets {
		p.emit(op{kind: opMultiply, offset: target.Move, factor: -counter * target.Add, next: len(p.code) + 1})
	}

	p.emit(op{kind: opClear, next: len(p.code) + 1})

	return true
}

func (i *Interpreter) apply(e Effect) {
	if e.Move != 0 {
		i.memory.Move(e.Move)
	}

	if e.Add != 0 {
		i.memory.SetValue(i.memory.GetValue() + e.Add)
	}
}

// run executes compiled code.
func (i *Interpreter) run(code []op) {
	memory := i.memory

	for pc := 0; pc < len(code); {
		position := pc
		current := &code[position]
		pc = current.next

		if current.effect.Move != 0 {
			memory.Move(current.effect.Move)
		}

		if current.effect.Add != 0 {
			memory.SetValue(memory.GetValue() + current.effect.Add)
		}

		switch current.kind {
		case opZeroLoop:
			if memory.GetValue() == 0 {
				pc = current.exit
			}
		case opZeroEnd:
			if memory.GetValue() == 0 {
				pc = code[current.loop].exit
			}
		case opScan:
			for memory.GetValue() != 0 {
				memory.Move(current.offset)
			}
		case opMultiply:
			if value := memory.GetValue(); value != 0 {
				*memory.At(current.offset) += value * current.factor
			}
		case opClear:
			memory.SetValue(0)
		case opExec:
			switch current.exec(i) {
			case nil:
			case ErrExit:
				pc = code[current.loop].exit
			default:
				pc = position + 1
			}
		}
	}
}
