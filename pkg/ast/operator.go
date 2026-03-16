package ast

// Op แทนประเภทของ operator
// ใช้ typed constant แทน raw string เพื่อ type safety
type Op string

const (
	Add Op = "+"
	Sub Op = "-"
	Mul Op = "*"
	Div Op = "/"
	Pow Op = "^"
	Mod Op = "%"
	Neg Op = "neg"
)

// Precedence คืนค่าลำดับความสำคัญ (สูง = ทำก่อน)
//
//	1: +, -   (ต่ำสุด)
//	2: *, /
//	3: ^      (สูงสุดใน binary)
//	4: neg    (สูงสุด)
//
// ใช้ใน String() (parenthesization) และ Parser (Pratt parsing)
func (op Op) Precedence() int {
	switch op {
	case Add, Sub:
		return 1
	case Mul, Div, Mod:
		return 2
	case Pow:
		return 3
	case Neg:
		return 4
	default:
		return 0
	}
}

// IsRightAssociative — เฉพาะ ^ เท่านั้นที่เป็น right-associative
//
//	2^3^4 = 2^(3^4) <- ไม่ใช่ (2^3)^4
func (op Op) IsRightAssociative() bool {
	return op == Pow
}

func (op Op) String() string {
	if op == Neg {
		return "-"
	}
	return string(op)
}
