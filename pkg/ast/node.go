package ast

// Number: ค่าคงที่ เช่น 3.14, 0, -2.5 (leaf node — ไม่มี children)
type Number struct {
	Value float64
}

// Variable: ตัวแปร เช่น x, y, theta (leaf node — ค่ามาจาก env ตอน Eval)
type Variable struct {
	Name string
}

// BinaryOp: operation 2 ตัว เช่น x+1, x^2, a*b
//
//	    [Op]
//	   /    \
//	[Left] [Right]
type Binary struct {
	Op    Op
	Left  Expr
	Right Expr
}

// UnaryOp: operation 1 ตัว (ตอนนี้รองรับแค่ negation: -x)
//
//	[neg]
//	  |
//	[Operand]
type UnaryOp struct {
	Op      Op
	Operand Expr
}

// FuncCall: เรียกฟังก์ชัน เช่น sin(x), cos(x^2), ln(x+1)
//
//	[sin]
//	  |
//	[Arg]
type FuncCall struct {
	Name FuncName
	Arg  Expr
}

// compile-time checks: ทุก node type ต้อง implement Expr
var (
	_ Expr = (*Number)(nil)
	_ Expr = (*Variable)(nil)
	_ Expr = (*Binary)(nil)
	_ Expr = (*UnaryOp)(nil)
	_ Expr = (*FuncCall)(nil)
)

// sealed interface markers
func (*Number) exprNode()   {}
func (*Variable) exprNode() {}
func (*Binary) exprNode()   {}
func (*UnaryOp) exprNode()  {}
func (*FuncCall) exprNode() {}
