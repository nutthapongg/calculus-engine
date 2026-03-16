package ast

import "math"

// ชื่อฟังก์ชันทางคณิตศาสตร์
type FuncName string

const (
	Sin    FuncName = "sin"
	Cos    FuncName = "cos"
	Tan    FuncName = "tan"
	Exp    FuncName = "exp"
	Ln     FuncName = "ln"
	Log    FuncName = "log"
	Sqrt   FuncName = "sqrt"
	Abs    FuncName = "abs"
	ArcSin FuncName = "arcsin"
	ArcCos FuncName = "arccos"
	ArcTan FuncName = "arctan"
)

// builtinFuncs: mapping ชื่อ -> Go function
// ใช้ map เพื่อให้เพิ่มฟังก์ชันใหม่ได้ง่าย (Open/Closed Principle)
var builtinFuncs = map[FuncName]func(float64) float64{
	Sin:    func(x float64) float64 { return math.Sin(x) },
	Cos:    func(x float64) float64 { return math.Cos(x) },
	Tan:    func(x float64) float64 { return math.Tan(x) },
	Exp:    func(x float64) float64 { return math.Exp(x) },
	Ln:     func(x float64) float64 { return math.Log(x) },
	Log:    func(x float64) float64 { return math.Log10(x) },
	Sqrt:   func(x float64) float64 { return math.Sqrt(x) },
	Abs:    func(x float64) float64 { return math.Abs(x) },
	ArcSin: func(x float64) float64 { return math.Asin(x) },
	ArcCos: func(x float64) float64 { return math.Acos(x) },
	ArcTan: func(x float64) float64 { return math.Atan(x) },
}
