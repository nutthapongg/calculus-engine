package ast

import (
	"fmt"
	"math"
)

func (n *Number) Eval(_ map[string]float64) (float64, error) {
	return n.Value, nil
}

func (v *Variable) Eval(env map[string]float64) (float64, error) {
	val, ok := env[v.Name]
	if !ok {
		return 0, fmt.Errorf("undefined variable: %s", v.Name)
	}
	return val, nil
}

func (b *Binary) Eval(env map[string]float64) (float64, error) {
	left, err := b.Left.Eval(env)
	if err != nil {
		return 0, err
	}

	right, err := b.Right.Eval(env)
	if err != nil {
		return 0, err
	}

	switch b.Op {
	case Add:
		return left + right, nil
	case Sub:
		return left - right, nil
	case Mul:
		return left * right, nil
	case Div:
		if right == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return left / right, nil
	case Pow:
		return math.Pow(left, right), nil
	case Mod:
		if right == 0 {
			return 0, fmt.Errorf("modulo by zero")
		}
		return math.Mod(left, right), nil
	default:
		return 0, fmt.Errorf("unknown operator: %s", b.Op)
	}
}

func (u *UnaryOp) Eval(env map[string]float64) (float64, error) {
	operand, err := u.Operand.Eval(env)
	if err != nil {
		return 0, err
	}

	switch u.Op {
	case Add:
		return operand, nil
	case Sub:
		return -operand, nil
	case Neg:
		return -operand, nil
	default:
		return 0, fmt.Errorf("unknown unary operator: %s", u.Op)
	}
}

func (f *FuncCall) Eval(env map[string]float64) (float64, error) {
	arg, err := f.Arg.Eval(env)
	if err != nil {
		return 0, err
	}

	fn, ok := builtinFuncs[f.Name]
	if !ok {
		return 0, fmt.Errorf("unknown function: %s", f.Name)
	}

	result := fn(arg)
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, fmt.Errorf("invalid input for function %s: %f", f.Name, arg)
	}

	return result, nil
}
