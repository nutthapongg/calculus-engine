// Package ast กำหนดโครงสร้างข้อมูล Abstract Syntax Tree (AST)
//
// AST คือ Tree structure ที่แทนนิพจน์คณิตศาสตร์ เช่น "x^2 + 3*x"
// จะถูกแทนเป็น tree ที่มี + เป็น root, x^2 เป็น left child, 3*x เป็น right child
//
// ทุก node ใน tree implement Expr interface ที่มี 4 operations:
// Eval (คำนวณค่า), String (แสดงผล), Diff (หาอนุพันธ์), Simplify (ลดรูป)
package ast

// Expr คือ interface หลักที่แทนนิพจน์ทางคณิตศาสตร์ทุกชนิด
//
// ทุก node ใน AST ต้อง implement 4 methods นี้:
//   - Eval: คำนวณค่าตัวเลข
//   - String: แปลงกลับเป็นสมการ
//   - Diff: หาอนุพันธ์เชิงสัญลักษณ์
//   - Simplify: ลดรูปนิพจน์
//
// exprNode() เป็น "sealed interface" — package อื่น implement Expr ไม่ได้
type Expr interface {
	Eval(env map[string]float64) (float64, error)
	String() string
	Diff(variable string) Expr
	Simplify() Expr
	exprNode() // sealed: ป้องกัน external implementation
}
