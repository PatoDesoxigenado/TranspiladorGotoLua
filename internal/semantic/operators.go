package semantic

import (
	"fmt"
	"math"
	"math/big"
	"strings"

	"TranspiladorGotoLua/internal/ast"
	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/token"
)

const ErrDivisionByZero = "DIVISION_BY_ZERO"

func isNumeric(typ valueType) bool { return typ == intType || typ == floatType }

func (v operand) rat() *big.Rat {
	if v.integer != nil {
		return new(big.Rat).SetInt(v.integer)
	}
	return v.decimal
}

// convertOperand converte uma constante sem tipo ao tipo do outro operando.
// Operações entre duas constantes sem tipo promovem int para decimal sem arredondar.
func (c *checker) convertOperand(e ast.Expr, v operand, target valueType, typed bool) operand {
	if !typed {
		if target == floatType && v.typ == intType {
			return operand{typ: floatType, constant: true, decimal: v.rat()}
		}
		return v
	}
	switch c.convert(e, v, target, ErrInvalidOperands) {
	case intType:
		return operand{typ: intType, typed: true, constant: true, integer: big.NewInt(c.result.Integers[e])}
	case floatType:
		return operand{typ: floatType, typed: true, constant: true,
			decimal: new(big.Rat).SetFloat64(c.result.Floats[e])}
	default:
		return operand{}
	}
}

func (c *checker) unary(n *ast.UnaryExpr) operand {
	v := c.expr(n.Value)
	if v.typ == invalidType {
		return operand{}
	}
	if (n.Op == token.NOT && v.typ != boolType) || (n.Op != token.NOT && !isNumeric(v.typ)) {
		c.error(ErrInvalidOperands, n.OpPos, fmt.Sprintf("operador %s inválido para %s", n.Op, v.typ))
		return operand{}
	}
	if !v.constant {
		return v
	}
	if n.Op == token.NOT {
		v.boolean = !v.boolean
	} else if n.Op == token.MINUS {
		if v.typ == intType {
			v.integer = new(big.Int).Neg(v.integer)
		} else {
			v.decimal = new(big.Rat).Neg(v.decimal)
		}
		return c.checkNumeric(n, n.OpPos, v)
	}
	return v
}

func (c *checker) binary(n *ast.BinaryExpr) operand {
	l, r := c.expr(n.Left), c.expr(n.Right)
	if l.typ == invalidType || r.typ == invalidType {
		return operand{}
	}
	invalid := func() operand {
		c.error(ErrInvalidOperands, n.OpPos,
			fmt.Sprintf("operador %s inválido para operandos %s e %s", n.Op, l.typ, r.typ))
		return operand{}
	}
	if l.typ != r.typ {
		if !isNumeric(l.typ) || !isNumeric(r.typ) || l.typed && r.typed {
			return invalid()
		}
		switch {
		case l.typed:
			r = c.convertOperand(n.Right, r, l.typ, true)
		case r.typed:
			l = c.convertOperand(n.Left, l, r.typ, true)
		case l.typ == intType:
			l = c.convertOperand(n.Left, l, floatType, false)
		default:
			r = c.convertOperand(n.Right, r, floatType, false)
		}
		if l.typ == invalidType || r.typ == invalidType {
			return operand{}
		}
	}

	typ := l.typ
	comparison := false
	switch n.Op {
	case token.EQ, token.NEQ:
		comparison = true
	case token.LT, token.LTE, token.GT, token.GTE:
		if !isNumeric(typ) && typ != stringType {
			return invalid()
		}
		comparison = true
	case token.AND, token.OR:
		if typ != boolType {
			return invalid()
		}
	case token.PLUS:
		if !isNumeric(typ) && typ != stringType {
			return invalid()
		}
	case token.MINUS, token.ASTERISK, token.SLASH:
		if !isNumeric(typ) {
			return invalid()
		}
	case token.PERCENT:
		if typ != intType {
			return invalid()
		}
	default:
		return invalid()
	}

	bothConstant := l.constant && r.constant
	typed := l.typed || r.typed
	if typed {
		// Mesmo sem promoção entre tipos, uma constante deve caber no
		// tipo do outro operando antes de calcular a operação.
		if l.constant && !l.typed && isNumeric(typ) {
			l = c.convertOperand(n.Left, l, typ, true)
		}
		if r.constant && !r.typed && isNumeric(typ) {
			r = c.convertOperand(n.Right, r, typ, true)
		}
		if l.typ == invalidType || r.typ == invalidType {
			return operand{}
		}
	}
	if n.Op == token.SLASH || n.Op == token.PERCENT {
		if r.constant && (typ == intType || bothConstant) && r.rat().Sign() == 0 {
			c.error(ErrDivisionByZero, n.Right.Pos(), "divisor constante igual a zero")
			return operand{}
		}
		c.result.IntegerDiv[n] = typ == intType
	}
	result := operand{typ: typ, typed: typed, constant: bothConstant}
	if comparison {
		result.typ, result.typed = boolType, false
	}
	if !bothConstant {
		if c.assign(n.Left, l, typ) == invalidType || c.assign(n.Right, r, typ) == invalidType {
			return operand{}
		}
		return result
	}
	if comparison {
		result.boolean = compareConstants(n.Op, l, r)
		return result
	}
	switch typ {
	case boolType:
		if n.Op == token.AND {
			result.boolean = l.boolean && r.boolean
		} else {
			result.boolean = l.boolean || r.boolean
		}
	case stringType:
		result.str = l.str + r.str
	case intType:
		result.integer = integerOp(n.Op, l.integer, r.integer)
		return c.checkNumeric(n, n.OpPos, result)
	case floatType:
		v := new(big.Rat)
		switch n.Op {
		case token.PLUS:
			v.Add(l.rat(), r.rat())
		case token.MINUS:
			v.Sub(l.rat(), r.rat())
		case token.ASTERISK:
			v.Mul(l.rat(), r.rat())
		case token.SLASH:
			v.Quo(l.rat(), r.rat())
		}
		result.decimal = v
		return c.checkNumeric(n, n.OpPos, result)
	}
	return result
}

func integerOp(op token.TokenType, a, b *big.Int) *big.Int {
	v := new(big.Int)
	switch op {
	case token.PLUS:
		return v.Add(a, b)
	case token.MINUS:
		return v.Sub(a, b)
	case token.ASTERISK:
		return v.Mul(a, b)
	case token.SLASH:
		// go/constant também aplica a exceção para este par de valores.
		if a.IsInt64() && a.Int64() == math.MinInt64 && b.IsInt64() && b.Int64() == -1 {
			return v.Set(a)
		}
		return v.Quo(a, b)
	default:
		return v.Rem(a, b)
	}
}

func (c *checker) checkNumeric(e ast.Expr, pos diagnostics.Position, v operand) operand {
	if v.typ == intType && c.intConstant(v.integer, pos).typ == invalidType {
		return operand{}
	}
	if !v.typed {
		return v
	}
	if c.assign(e, v, v.typ) == invalidType {
		return operand{}
	}
	if v.typ == floatType {
		v.decimal = new(big.Rat).SetFloat64(c.result.Floats[e])
	}
	return v
}

func compareConstants(op token.TokenType, l, r operand) bool {
	var cmp int
	switch l.typ {
	case stringType:
		cmp = strings.Compare(l.str, r.str)
	case boolType:
		if l.boolean != r.boolean {
			cmp = 1
		}
	case intType:
		cmp = l.integer.Cmp(r.integer)
	case floatType:
		cmp = l.rat().Cmp(r.rat())
	}
	switch op {
	case token.EQ:
		return cmp == 0
	case token.NEQ:
		return cmp != 0
	case token.LT:
		return cmp < 0
	case token.LTE:
		return cmp <= 0
	case token.GT:
		return cmp > 0
	default:
		return cmp >= 0
	}
}
