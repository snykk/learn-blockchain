package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Opcode represents a virtual machine instruction
type Opcode int

const (
	// Stack operations
	OpPUSH Opcode = iota
	OpPOP
	OpDUP
	OpSWAP

	// Arithmetic
	OpADD
	OpSUB
	OpMUL
	OpDIV
	OpMOD

	// Comparison
	OpEQ
	OpLT
	OpGT

	// Logic
	OpAND
	OpOR
	OpNOT

	// Memory/Storage
	OpSTORE
	OpLOAD
	OpMSTORE // Memory store
	OpMLOAD  // Memory load

	// Control flow
	OpJUMP
	OpJUMPI // Conditional jump
	OpPC    // Program counter
	OpSTOP
	OpRETURN

	// Environment
	OpCALLER
	OpCALLVALUE
	OpGAS

	// Logging
	OpLOG
)

// opcodeNames maps opcodes to their string names
var opcodeNames = map[Opcode]string{
	OpPUSH: "PUSH", OpPOP: "POP", OpDUP: "DUP", OpSWAP: "SWAP",
	OpADD: "ADD", OpSUB: "SUB", OpMUL: "MUL", OpDIV: "DIV", OpMOD: "MOD",
	OpEQ: "EQ", OpLT: "LT", OpGT: "GT",
	OpAND: "AND", OpOR: "OR", OpNOT: "NOT",
	OpSTORE: "STORE", OpLOAD: "LOAD", OpMSTORE: "MSTORE", OpMLOAD: "MLOAD",
	OpJUMP: "JUMP", OpJUMPI: "JUMPI", OpPC: "PC", OpSTOP: "STOP", OpRETURN: "RETURN",
	OpCALLER: "CALLER", OpCALLVALUE: "CALLVALUE", OpGAS: "GAS",
	OpLOG: "LOG",
}

// Instruction represents a single VM instruction
type Instruction struct {
	Op      Opcode
	Operand int64
	Label   string // For PUSH string values (storage keys)
}

// VMResult holds the result of VM execution
type VMResult struct {
	ReturnValue int64
	GasUsed     int64
	Logs        []string
	Success     bool
	Error       string
}

// VM represents a simple stack-based virtual machine (EVM-like)
type VM struct {
	Stack        []int64
	Memory       map[int64]int64
	Storage      map[string]int64
	Program      []*Instruction
	PC           int // Program counter
	Gas          int64
	GasLimit     int64
	Caller       string
	CallValue    int64
	Logs         []string
	Halted       bool
	ReturnValue  int64
	mu           sync.Mutex
}

// GasCosts defines gas costs for operations
var GasCosts = map[Opcode]int64{
	OpPUSH: 3, OpPOP: 2, OpDUP: 3, OpSWAP: 3,
	OpADD: 3, OpSUB: 3, OpMUL: 5, OpDIV: 5, OpMOD: 5,
	OpEQ: 3, OpLT: 3, OpGT: 3,
	OpAND: 3, OpOR: 3, OpNOT: 3,
	OpSTORE: 20000, OpLOAD: 200, OpMSTORE: 3, OpMLOAD: 3,
	OpJUMP: 8, OpJUMPI: 10, OpPC: 2, OpSTOP: 0, OpRETURN: 0,
	OpCALLER: 2, OpCALLVALUE: 2, OpGAS: 2,
	OpLOG: 375,
}

// NewVM creates a new virtual machine instance
func NewVM(gasLimit int64, caller string, callValue int64) *VM {
	return &VM{
		Stack:     make([]int64, 0, 1024),
		Memory:    make(map[int64]int64),
		Storage:   make(map[string]int64),
		Program:   make([]*Instruction, 0),
		Gas:       gasLimit,
		GasLimit:  gasLimit,
		Caller:    caller,
		CallValue: callValue,
		Logs:      make([]string, 0),
	}
}

// LoadProgram loads bytecode instructions into the VM
func (vm *VM) LoadProgram(instructions []*Instruction) {
	vm.Program = instructions
	vm.PC = 0
	vm.Halted = false
}

// LoadStorage loads pre-existing storage state
func (vm *VM) LoadStorage(storage map[string]int64) {
	for k, v := range storage {
		vm.Storage[k] = v
	}
}

// Execute runs the loaded program
func (vm *VM) Execute() *VMResult {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	maxSteps := 10000 // Prevent infinite loops
	steps := 0

	for vm.PC < len(vm.Program) && !vm.Halted && steps < maxSteps {
		steps++
		inst := vm.Program[vm.PC]

		// Consume gas
		cost := GasCosts[inst.Op]
		if vm.Gas < cost {
			return &VMResult{GasUsed: vm.GasLimit - vm.Gas, Logs: vm.Logs, Success: false, Error: "out of gas"}
		}
		vm.Gas -= cost

		if err := vm.executeInstruction(inst); err != nil {
			return &VMResult{GasUsed: vm.GasLimit - vm.Gas, Logs: vm.Logs, Success: false, Error: err.Error()}
		}

		vm.PC++
	}

	if steps >= maxSteps {
		return &VMResult{GasUsed: vm.GasLimit - vm.Gas, Logs: vm.Logs, Success: false, Error: "execution limit exceeded"}
	}

	return &VMResult{
		ReturnValue: vm.ReturnValue,
		GasUsed:     vm.GasLimit - vm.Gas,
		Logs:        vm.Logs,
		Success:     true,
	}
}

// executeInstruction executes a single instruction
func (vm *VM) executeInstruction(inst *Instruction) error {
	switch inst.Op {
	case OpPUSH:
		vm.Stack = append(vm.Stack, inst.Operand)

	case OpPOP:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("stack underflow on POP")
		}
		vm.Stack = vm.Stack[:len(vm.Stack)-1]

	case OpDUP:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("stack underflow on DUP")
		}
		vm.Stack = append(vm.Stack, vm.Stack[len(vm.Stack)-1])

	case OpSWAP:
		if len(vm.Stack) < 2 {
			return fmt.Errorf("stack underflow on SWAP")
		}
		n := len(vm.Stack)
		vm.Stack[n-1], vm.Stack[n-2] = vm.Stack[n-2], vm.Stack[n-1]

	case OpADD:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		vm.Stack = append(vm.Stack, a+b)

	case OpSUB:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		vm.Stack = append(vm.Stack, a-b)

	case OpMUL:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		vm.Stack = append(vm.Stack, a*b)

	case OpDIV:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		if b == 0 {
			return fmt.Errorf("division by zero")
		}
		vm.Stack = append(vm.Stack, a/b)

	case OpMOD:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		if b == 0 {
			return fmt.Errorf("modulo by zero")
		}
		vm.Stack = append(vm.Stack, a%b)

	case OpEQ:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		if a == b {
			vm.Stack = append(vm.Stack, 1)
		} else {
			vm.Stack = append(vm.Stack, 0)
		}

	case OpLT:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		if a < b {
			vm.Stack = append(vm.Stack, 1)
		} else {
			vm.Stack = append(vm.Stack, 0)
		}

	case OpGT:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		if a > b {
			vm.Stack = append(vm.Stack, 1)
		} else {
			vm.Stack = append(vm.Stack, 0)
		}

	case OpAND:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		vm.Stack = append(vm.Stack, a&b)

	case OpOR:
		a, b, err := vm.popTwo()
		if err != nil {
			return err
		}
		vm.Stack = append(vm.Stack, a|b)

	case OpNOT:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("stack underflow on NOT")
		}
		val := vm.Stack[len(vm.Stack)-1]
		vm.Stack[len(vm.Stack)-1] = ^val

	case OpSTORE:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("stack underflow on STORE")
		}
		val := vm.Stack[len(vm.Stack)-1]
		vm.Stack = vm.Stack[:len(vm.Stack)-1]
		vm.Storage[inst.Label] = val

	case OpLOAD:
		val, exists := vm.Storage[inst.Label]
		if !exists {
			val = 0
		}
		vm.Stack = append(vm.Stack, val)

	case OpMSTORE:
		if len(vm.Stack) < 2 {
			return fmt.Errorf("stack underflow on MSTORE")
		}
		addr := vm.Stack[len(vm.Stack)-2]
		val := vm.Stack[len(vm.Stack)-1]
		vm.Stack = vm.Stack[:len(vm.Stack)-2]
		vm.Memory[addr] = val

	case OpMLOAD:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("stack underflow on MLOAD")
		}
		addr := vm.Stack[len(vm.Stack)-1]
		vm.Stack[len(vm.Stack)-1] = vm.Memory[addr]

	case OpJUMP:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("stack underflow on JUMP")
		}
		dest := vm.Stack[len(vm.Stack)-1]
		vm.Stack = vm.Stack[:len(vm.Stack)-1]
		vm.PC = int(dest) - 1 // -1 because PC increments after

	case OpJUMPI:
		if len(vm.Stack) < 2 {
			return fmt.Errorf("stack underflow on JUMPI")
		}
		dest := vm.Stack[len(vm.Stack)-2]
		cond := vm.Stack[len(vm.Stack)-1]
		vm.Stack = vm.Stack[:len(vm.Stack)-2]
		if cond != 0 {
			vm.PC = int(dest) - 1
		}

	case OpPC:
		vm.Stack = append(vm.Stack, int64(vm.PC))

	case OpSTOP:
		vm.Halted = true

	case OpRETURN:
		if len(vm.Stack) > 0 {
			vm.ReturnValue = vm.Stack[len(vm.Stack)-1]
		}
		vm.Halted = true

	case OpCALLER:
		// Push caller address hash as int64
		hash := int64(0)
		for _, c := range vm.Caller {
			hash = hash*31 + int64(c)
		}
		vm.Stack = append(vm.Stack, hash)

	case OpCALLVALUE:
		vm.Stack = append(vm.Stack, vm.CallValue)

	case OpGAS:
		vm.Stack = append(vm.Stack, vm.Gas)

	case OpLOG:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("stack underflow on LOG")
		}
		val := vm.Stack[len(vm.Stack)-1]
		vm.Stack = vm.Stack[:len(vm.Stack)-1]
		vm.Logs = append(vm.Logs, fmt.Sprintf("LOG: %d", val))

	default:
		return fmt.Errorf("unknown opcode: %d", inst.Op)
	}

	return nil
}

// popTwo pops two values from the stack
func (vm *VM) popTwo() (int64, int64, error) {
	if len(vm.Stack) < 2 {
		return 0, 0, fmt.Errorf("stack underflow: need 2 values")
	}
	b := vm.Stack[len(vm.Stack)-1]
	a := vm.Stack[len(vm.Stack)-2]
	vm.Stack = vm.Stack[:len(vm.Stack)-2]
	return a, b, nil
}

// GetStackTop returns the top value of the stack
func (vm *VM) GetStackTop() (int64, error) {
	if len(vm.Stack) == 0 {
		return 0, fmt.Errorf("stack is empty")
	}
	return vm.Stack[len(vm.Stack)-1], nil
}

// GetStorage returns a storage value
func (vm *VM) GetStorage(key string) int64 {
	return vm.Storage[key]
}

// CompileSimple compiles a simple high-level expression to VM instructions
func CompileSimple(code string) ([]*Instruction, error) {
	instructions := make([]*Instruction, 0)
	lines := strings.Split(strings.TrimSpace(code), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		op := strings.ToUpper(parts[0])

		switch op {
		case "PUSH":
			if len(parts) < 2 {
				return nil, fmt.Errorf("PUSH requires operand")
			}
			val, err := strconv.ParseInt(parts[1], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid PUSH operand: %s", parts[1])
			}
			instructions = append(instructions, &Instruction{Op: OpPUSH, Operand: val})

		case "POP":
			instructions = append(instructions, &Instruction{Op: OpPOP})
		case "DUP":
			instructions = append(instructions, &Instruction{Op: OpDUP})
		case "SWAP":
			instructions = append(instructions, &Instruction{Op: OpSWAP})
		case "ADD":
			instructions = append(instructions, &Instruction{Op: OpADD})
		case "SUB":
			instructions = append(instructions, &Instruction{Op: OpSUB})
		case "MUL":
			instructions = append(instructions, &Instruction{Op: OpMUL})
		case "DIV":
			instructions = append(instructions, &Instruction{Op: OpDIV})
		case "MOD":
			instructions = append(instructions, &Instruction{Op: OpMOD})
		case "EQ":
			instructions = append(instructions, &Instruction{Op: OpEQ})
		case "LT":
			instructions = append(instructions, &Instruction{Op: OpLT})
		case "GT":
			instructions = append(instructions, &Instruction{Op: OpGT})
		case "AND":
			instructions = append(instructions, &Instruction{Op: OpAND})
		case "OR":
			instructions = append(instructions, &Instruction{Op: OpOR})
		case "NOT":
			instructions = append(instructions, &Instruction{Op: OpNOT})

		case "STORE":
			if len(parts) < 2 {
				return nil, fmt.Errorf("STORE requires key")
			}
			instructions = append(instructions, &Instruction{Op: OpSTORE, Label: parts[1]})

		case "LOAD":
			if len(parts) < 2 {
				return nil, fmt.Errorf("LOAD requires key")
			}
			instructions = append(instructions, &Instruction{Op: OpLOAD, Label: parts[1]})

		case "MSTORE":
			instructions = append(instructions, &Instruction{Op: OpMSTORE})
		case "MLOAD":
			instructions = append(instructions, &Instruction{Op: OpMLOAD})

		case "JUMP":
			instructions = append(instructions, &Instruction{Op: OpJUMP})
		case "JUMPI":
			instructions = append(instructions, &Instruction{Op: OpJUMPI})
		case "PC":
			instructions = append(instructions, &Instruction{Op: OpPC})
		case "STOP":
			instructions = append(instructions, &Instruction{Op: OpSTOP})
		case "RETURN":
			instructions = append(instructions, &Instruction{Op: OpRETURN})
		case "CALLER":
			instructions = append(instructions, &Instruction{Op: OpCALLER})
		case "CALLVALUE":
			instructions = append(instructions, &Instruction{Op: OpCALLVALUE})
		case "GAS":
			instructions = append(instructions, &Instruction{Op: OpGAS})
		case "LOG":
			instructions = append(instructions, &Instruction{Op: OpLOG})

		default:
			return nil, fmt.Errorf("unknown instruction: %s", op)
		}
	}

	return instructions, nil
}

// DisassembleProgram returns a human-readable representation of instructions
func DisassembleProgram(instructions []*Instruction) string {
	var sb strings.Builder
	for i, inst := range instructions {
		name := opcodeNames[inst.Op]
		if name == "" {
			name = fmt.Sprintf("UNKNOWN(%d)", inst.Op)
		}
		switch inst.Op {
		case OpPUSH:
			sb.WriteString(fmt.Sprintf("%04d: %s %d\n", i, name, inst.Operand))
		case OpSTORE, OpLOAD:
			sb.WriteString(fmt.Sprintf("%04d: %s %s\n", i, name, inst.Label))
		default:
			sb.WriteString(fmt.Sprintf("%04d: %s\n", i, name))
		}
	}
	return sb.String()
}
