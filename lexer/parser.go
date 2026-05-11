package lexer

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
)

type ExpressionNode interface {
	Eval(vars map[string]float64) (float64, error)
}

type BigIntEvaluator interface {
	BigIntResult() *big.Int
}

type NumberMode int

const (
	BASE10 NumberMode = iota
	BINARY
	HEX
)

type TrigMode int

const (
	TRIG_RADIANS TrigMode = iota
	TRIG_DEGREES
)

type NumberNode struct {
	Value float64
}

func (n *NumberNode) Eval(vars map[string]float64) (float64, error) {
	return n.Value, nil
}

type OperatorNode struct {
	Op                    string
	Left                  ExpressionNode
	Right                 ExpressionNode
	IsBigInt              bool
	BigIntBase            *big.Int
	BigIntExp             *big.Int
	EvaluatedBigIntResult *big.Int
}

func (n *OperatorNode) Eval(vars map[string]float64) (float64, error) {
	left, err := n.Left.Eval(vars)
	if err != nil {
		return 0, err
	}

	right, err := n.Right.Eval(vars)
	if err != nil {
		return 0, err
	}

	switch n.Op {
	case "+":
		return left + right, nil
	case "-":
		return left - right, nil
	case "*":
		return left * right, nil
	case "/":
		if right == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return left / right, nil
	case "^":
		if n.IsBigInt && n.BigIntBase != nil {
			n.EvaluatedBigIntResult = n.BigIntBase
		}
		return math.Pow(left, right), nil
	case "%":
		if right == 0 {
			return 0, fmt.Errorf("modulo by zero")
		}
		return math.Mod(left, right), nil
	case "&":
		leftInt := int64(math.Round(left))
		rightInt := int64(math.Round(right))
		result := leftInt & rightInt
		n.EvaluatedBigIntResult = big.NewInt(result)
		return float64(result), nil
	case "|":
		leftInt := int64(math.Round(left))
		rightInt := int64(math.Round(right))
		result := leftInt | rightInt
		n.EvaluatedBigIntResult = big.NewInt(result)
		return float64(result), nil
	case "bxor":
		leftInt := int64(math.Round(left))
		rightInt := int64(math.Round(right))
		result := leftInt ^ rightInt
		n.EvaluatedBigIntResult = big.NewInt(result)
		return float64(result), nil
	case ">>":
		leftInt := int64(math.Round(left))
		rightInt := int64(math.Round(right))
		result := leftInt >> uint(rightInt)
		n.EvaluatedBigIntResult = big.NewInt(result)
		return float64(result), nil
	case "<<":
		leftInt := int64(math.Round(left))
		rightInt := int64(math.Round(right))
		result := leftInt << uint(rightInt)
		n.EvaluatedBigIntResult = big.NewInt(result)
		return float64(result), nil
	}

	return 0, fmt.Errorf("unknown operator: %s", n.Op)
}

func (n *OperatorNode) BigIntResult() *big.Int {
	if n.EvaluatedBigIntResult != nil {
		return n.EvaluatedBigIntResult
	}
	if n.BigIntBase != nil {
		return n.BigIntBase
	}
	if n.BigIntExp != nil {
		return n.BigIntExp
	}
	if left, ok := n.Left.(BigIntEvaluator); ok {
		if result := left.BigIntResult(); result != nil {
			return result
		}
	}
	if right, ok := n.Right.(BigIntEvaluator); ok {
		if result := right.BigIntResult(); result != nil {
			return result
		}
	}
	return nil
}

type UnaryOperatorNode struct {
	Op   string
	Expr ExpressionNode
}

func (n *UnaryOperatorNode) Eval(vars map[string]float64) (float64, error) {
	val, err := n.Expr.Eval(vars)
	if err != nil {
		return 0, err
	}

	switch n.Op {
	case "-":
		return -val, nil
	case "+":
		return val, nil
	}

	return 0, fmt.Errorf("unknown unary operator: %s", n.Op)
}

type FunctionNode struct {
	Name     string
	Args     []ExpressionNode
	trigMode TrigMode
}

func (n *FunctionNode) Eval(vars map[string]float64) (float64, error) {
	args := make([]float64, len(n.Args))

	for i, arg := range n.Args {
		val, err := arg.Eval(vars)
		if err != nil {
			return 0, err
		}
		args[i] = val
	}

	switch n.Name {
	case "sin":
		if len(args) != 1 {
			return 0, fmt.Errorf("sin requires 1 argument")
		}
		if n.trigMode == TRIG_DEGREES {
			return math.Sin(args[0] * math.Pi / 180), nil
		}
		return math.Sin(args[0]), nil
	case "cos":
		if len(args) != 1 {
			return 0, fmt.Errorf("cos requires 1 argument")
		}
		if n.trigMode == TRIG_DEGREES {
			return math.Cos(args[0] * math.Pi / 180), nil
		}
		return math.Cos(args[0]), nil
	case "tan":
		if len(args) != 1 {
			return 0, fmt.Errorf("tan requires 1 argument")
		}
		if n.trigMode == TRIG_DEGREES {
			return math.Tan(args[0] * math.Pi / 180), nil
		}
		return math.Tan(args[0]), nil
	case "asin":
		if len(args) != 1 {
			return 0, fmt.Errorf("asin requires 1 argument")
		}
		result := math.Asin(args[0])
		if n.trigMode == TRIG_DEGREES {
			return result * 180 / math.Pi, nil
		}
		return result, nil
	case "acos":
		if len(args) != 1 {
			return 0, fmt.Errorf("acos requires 1 argument")
		}
		result := math.Acos(args[0])
		if n.trigMode == TRIG_DEGREES {
			return result * 180 / math.Pi, nil
		}
		return result, nil
	case "atan":
		if len(args) != 1 {
			return 0, fmt.Errorf("atan requires 1 argument")
		}
		result := math.Atan(args[0])
		if n.trigMode == TRIG_DEGREES {
			return result * 180 / math.Pi, nil
		}
		return result, nil
	case "log":
		if len(args) != 1 {
			return 0, fmt.Errorf("log requires 1 argument")
		}
		if args[0] <= 0 {
			return 0, fmt.Errorf("log argument must be positive")
		}
		return math.Log10(args[0]), nil
	case "ln":
		if len(args) != 1 {
			return 0, fmt.Errorf("ln requires 1 argument")
		}
		if args[0] <= 0 {
			return 0, fmt.Errorf("ln argument must be positive")
		}
		return math.Log(args[0]), nil
	case "logn":
		if len(args) != 2 {
			return 0, fmt.Errorf("logn requires 2 arguments")
		}
		if args[1] <= 0 || args[1] == 1 {
			return 0, fmt.Errorf("logn base must be positive and not 1")
		}
		if args[0] <= 0 {
			return 0, fmt.Errorf("logn argument must be positive")
		}
		return math.Log(args[0]) / math.Log(args[1]), nil
	case "sqrt":
		if len(args) != 1 {
			return 0, fmt.Errorf("sqrt requires 1 argument")
		}
		if args[0] < 0 {
			return 0, fmt.Errorf("sqrt of negative number")
		}
		return math.Sqrt(args[0]), nil
	case "abs":
		if len(args) != 1 {
			return 0, fmt.Errorf("abs requires 1 argument")
		}
		return math.Abs(args[0]), nil
	case "pow":
		if len(args) != 2 {
			return 0, fmt.Errorf("pow requires 2 arguments")
		}
		return math.Pow(args[0], args[1]), nil
	case "ceil":
		if len(args) != 1 {
			return 0, fmt.Errorf("ceil requires 1 argument")
		}
		return math.Ceil(args[0]), nil
	case "floor":
		if len(args) != 1 {
			return 0, fmt.Errorf("floor requires 1 argument")
		}
		return math.Floor(args[0]), nil
	case "round":
		if len(args) != 1 {
			return 0, fmt.Errorf("round requires 1 argument")
		}
		return math.Round(args[0]), nil
	case "min":
		if len(args) == 0 {
			return 0, fmt.Errorf("min requires at least 1 argument")
		}
		minVal := args[0]
		for _, v := range args[1:] {
			if v < minVal {
				minVal = v
			}
		}
		return minVal, nil
	case "max":
		if len(args) == 0 {
			return 0, fmt.Errorf("max requires at least 1 argument")
		}
		maxVal := args[0]
		for _, v := range args[1:] {
			if v > maxVal {
				maxVal = v
			}
		}
		return maxVal, nil
	case "pi":
		return math.Pi, nil
	case "e":
		return math.E, nil
	case "deg2rad":
		if len(args) != 1 {
			return 0, fmt.Errorf("deg2rad requires 1 argument")
		}
		return args[0] * math.Pi / 180, nil
	case "rad2deg":
		if len(args) != 1 {
			return 0, fmt.Errorf("rad2deg requires 1 argument")
		}
		return args[0] * 180 / math.Pi, nil
	default:
		val, ok := vars[n.Name]
		if !ok {
			return 0, fmt.Errorf("undefined variable or function: %s", n.Name)
		}
		return val, nil
	}
}

type Parser struct {
	tokens   []Token
	pos      int
	mode     NumberMode
	trigMode TrigMode
}

func NewParser(tokens []Token) *Parser {
	return NewParserWithMode(tokens, BASE10)
}

func NewParserWithMode(tokens []Token, mode NumberMode) *Parser {
	return NewParserWithModeAndTrig(tokens, mode, TRIG_RADIANS)
}

func NewParserWithModeAndTrig(tokens []Token, mode NumberMode, trigMode TrigMode) *Parser {
	return &Parser{
		tokens:   tokens,
		pos:      0,
		mode:     mode,
		trigMode: trigMode,
	}
}

func (p *Parser) current() Token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return Token{Type: EOF}
}

func (p *Parser) next() Token {
	tok := p.current()
	p.pos++
	return tok
}

func (p *Parser) expect(typ ItemType) error {
	if p.current().Type != typ {
		return fmt.Errorf("expected %s, got %s", typ, p.current().Type)
	}
	p.next()
	return nil
}

func (p *Parser) Parse() (ExpressionNode, error) {
	return p.parseBitwiseAnd()
}

func (p *Parser) parseAddSub() (ExpressionNode, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()

		if tok.Type == PLUS {
			p.next()
			right, err := p.parseMulDiv()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "+", Left: left, Right: right}
		} else if tok.Type == MINUS {
			p.next()
			right, err := p.parseMulDiv()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "-", Left: left, Right: right}
		} else {
			break
		}
	}

	return left, nil
}

func (p *Parser) parseShift() (ExpressionNode, error) {
	left, err := p.parseAddSub()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()

		if tok.Type == SHIFT_LEFT {
			p.next()
			right, err := p.parseAddSub()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "<<", Left: left, Right: right}
		} else if tok.Type == SHIFT_RIGHT {
			p.next()
			right, err := p.parseAddSub()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: ">>", Left: left, Right: right}
		} else {
			break
		}
	}

	return left, nil
}

func (p *Parser) parseBitwiseXor() (ExpressionNode, error) {
	left, err := p.parseShift()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()

		if tok.Type == BITWISE_XOR {
			p.next()
			right, err := p.parseShift()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "bxor", Left: left, Right: right}
		} else {
			break
		}
	}

	return left, nil
}

func (p *Parser) parseMulDiv() (ExpressionNode, error) {
	left, err := p.parsePower()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()

		if tok.Type == MULTIPLY {
			p.next()
			right, err := p.parsePower()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "*", Left: left, Right: right}
		} else if tok.Type == DIVIDE {
			p.next()
			right, err := p.parsePower()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "/", Left: left, Right: right}
		} else if tok.Type == MODULO {
			p.next()
			right, err := p.parsePower()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "%", Left: left, Right: right}
		} else {
			break
		}
	}

	return left, nil
}

func (p *Parser) parsePower() (ExpressionNode, error) {
	base, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	tok := p.current()
	if tok.Type == POWER {
		p.next()
		exponent, err := p.parsePower()
		if err != nil {
			return nil, err
		}
		if numNode, ok := base.(*NumberNode); ok {
			if expNode, ok := exponent.(*NumberNode); ok {
				if numNode.Value == float64(int(numNode.Value)) && expNode.Value == float64(int(expNode.Value)) {
					if expNode.Value >= 0 && expNode.Value <= 1000 {
						baseInt := new(big.Int).SetInt64(int64(numNode.Value))
						expInt := new(big.Int).SetInt64(int64(expNode.Value))
						result := new(big.Int).Exp(baseInt, expInt, nil)
						return &OperatorNode{Op: "^", Left: base, Right: exponent, IsBigInt: true, BigIntBase: result}, nil
					}
				}
			}
		}
		return &OperatorNode{Op: "^", Left: base, Right: exponent, IsBigInt: false}, nil
	}

	return base, nil
}

func (p *Parser) parseBitwiseAnd() (ExpressionNode, error) {
	left, err := p.parseBitwiseOr()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()

		if tok.Type == BITWISE_AND {
			p.next()
			right, err := p.parseBitwiseOr()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "&", Left: left, Right: right}
		} else {
			break
		}
	}

	return left, nil
}

func (p *Parser) parseBitwiseOr() (ExpressionNode, error) {
	left, err := p.parseBitwiseXor()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()

		if tok.Type == BITWISE_OR {
			p.next()
			right, err := p.parseBitwiseXor()
			if err != nil {
				return nil, err
			}
			left = &OperatorNode{Op: "|", Left: left, Right: right}
		} else {
			break
		}
	}

	return left, nil
}

func (p *Parser) parsePrimary() (ExpressionNode, error) {
	tok := p.current()

	if tok.Type == EOF {
		return nil, fmt.Errorf("unexpected end of expression")
	}

	if tok.Type == NUMBER {
		p.next()
		val, err := strconv.ParseFloat(tok.Value, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number: %s", tok.Value)
		}
		return &NumberNode{Value: val}, nil
	}

	if tok.Type == IDENT {
		p.next()

		if p.current().Type == LPAREN {
			return p.parseFunction(tok.Value)
		}

		val, err := strconv.ParseFloat(tok.Value, 64)
		if err == nil {
			return &NumberNode{Value: val}, nil
		}

		fn := &FunctionNode{Name: tok.Value}
		fn.trigMode = p.trigMode
		return fn, nil
	}

	if tok.Type == LPAREN {
		p.next()
		expr, err := p.parseAddSub()
		if err != nil {
			return nil, err
		}

		if err := p.expect(RPAREN); err != nil {
			return nil, err
		}

		return expr, nil
	}

	if tok.Type == PLUS {
		p.next()
		expr, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		return &UnaryOperatorNode{Op: "+", Expr: expr}, nil
	}

	if tok.Type == MINUS {
		p.next()
		expr, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		return &UnaryOperatorNode{Op: "-", Expr: expr}, nil
	}

	return nil, fmt.Errorf("unexpected token: %s", tok.Type)
}

func (p *Parser) parseFunction(name string) (ExpressionNode, error) {
	if err := p.expect(LPAREN); err != nil {
		return nil, err
	}

	var args []ExpressionNode

	if p.current().Type != RPAREN {
		expr, err := p.parseAddSub()
		if err != nil {
			return nil, err
		}
		args = append(args, expr)

		for p.current().Type == COMMA {
			p.next()
			expr, err := p.parseAddSub()
			if err != nil {
				return nil, err
			}
			args = append(args, expr)
		}
	}

	if err := p.expect(RPAREN); err != nil {
		return nil, err
	}

	fn := &FunctionNode{Name: name, Args: args}
	fn.trigMode = p.trigMode
	return fn, nil
}
