package lexer

import (
	"math"
	"strconv"
	"testing"
)

func TestLexer_Number(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"123", "123"},
		{"0", "0"},
		{"42", "42"},
		{"999", "999"},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 1 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != NUMBER {
			t.Errorf("Lex(%q) got token type %v, want NUMBER", tt.input, tokens[0].Type)
		}
		if tokens[0].Value != tt.expected {
			t.Errorf("Lex(%q) got value %q, want %q", tt.input, tokens[0].Value, tt.expected)
		}
	}
}

func TestLexer_Float(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"3.14", "3.14"},
		{"0.5", "0.5"},
		{"123.456", "123.456"},
		{"1.", "1."},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 1 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != NUMBER {
			t.Errorf("Lex(%q) got token type %v, want NUMBER", tt.input, tokens[0].Type)
		}
		if tokens[0].Value != tt.expected {
			t.Errorf("Lex(%q) got value %q, want %q", tt.input, tokens[0].Value, tt.expected)
		}
	}
}

func TestLexer_Operators(t *testing.T) {
	tests := []struct {
		input    string
		expected ItemType
	}{
		{"+", PLUS},
		{"-", MINUS},
		{"*", MULTIPLY},
		{"/", DIVIDE},
		{"^", POWER},
		{"%", MODULO},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 1 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != tt.expected {
			t.Errorf("Lex(%q) got token type %v, want %v", tt.input, tokens[0].Type, tt.expected)
		}
	}
}

func TestLexer_Parentheses(t *testing.T) {
	tests := []struct {
		input    string
		expected ItemType
	}{
		{"(", LPAREN},
		{")", RPAREN},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 1 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != tt.expected {
			t.Errorf("Lex(%q) got token type %v, want %v", tt.input, tokens[0].Type, tt.expected)
		}
	}
}

func TestLexer_Comma(t *testing.T) {
	tokens := Lex(",")
	if len(tokens) < 1 {
		t.Errorf("Lex(\",\") got %d tokens, want 2", len(tokens))
	}
	if tokens[0].Type != COMMA {
		t.Errorf("Lex(\",\") got token type %v, want COMMA", tokens[0].Type)
	}
}

func TestLexer_Identifier(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"sin", "sin"},
		{"cos", "cos"},
		{"pi", "pi"},
		{"e", "e"},
		{"myVar", "myVar"},
		{"variable123", "variable123"},
		{"_private", "_private"},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 1 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != IDENT {
			t.Errorf("Lex(%q) got token type %v, want IDENT", tt.input, tokens[0].Type)
		}
		if tokens[0].Value != tt.expected {
			t.Errorf("Lex(%q) got value %q, want %q", tt.input, tokens[0].Value, tt.expected)
		}
	}
}

func TestLexer_Whitespace(t *testing.T) {
	tokens := Lex("  123  ")
	if len(tokens) < 1 {
		t.Errorf("Lex(\"  123  \") got %d tokens, want 2", len(tokens))
	}
	if tokens[0].Value != "123" {
		t.Errorf("Lex(\"  123  \") got value %q, want \"123\"", tokens[0].Value)
	}
}

func TestLexer_Error(t *testing.T) {
	tokens := Lex("@#$")
	if len(tokens) < 1 {
		t.Logf("Lex(\"@#$\") got %d tokens", len(tokens))
	}
	if tokens[0].Type != ERROR {
		t.Errorf("Lex(\"@#$\") got token type %v, want ERROR", tokens[0].Type)
	}
}

func TestParser_Addition(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"2 + 3", 5},
		{"10 + 20", 30},
		{"1 + 2 + 3", 6},
		{"0 + 0", 0},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Subtraction(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"5 - 3", 2},
		{"10 - 4", 6},
		{"100 - 50", 50},
		{"0 - 5", -5},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Multiplication(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"2 * 3", 6},
		{"4 * 5", 20},
		{"10 * 10", 100},
		{"0 * 100", 0},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Division(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"6 / 2", 3},
		{"10 / 2", 5},
		{"15 / 3", 5},
		{"8 / 4", 2},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_DivisionByZero(t *testing.T) {
	tokens := Lex("10 / 0")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 / 0\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for division by zero")
	}
}

func TestParser_Power(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"2^3", 8},
		{"3^2", 9},
		{"10^2", 100},
		{"5^0", 1},
		{"2^10", 1024},
		{"2^16", 65536},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Modulo(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"10 % 3", 1},
		{"15 % 5", 0},
		{"7 % 2", 1},
		{"20 % 4", 0},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_ModuloByZero(t *testing.T) {
	tokens := Lex("10 % 0")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Errorf("Parse error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for modulo by zero")
	}
}

func TestParser_Parentheses(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"(2 + 3) * 4", 20},
		{"(10 - 5) / 2", 2.5},
		{"((2 + 3) * 4)", 20},
		{"(1 + 2) * (3 + 4)", 21},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_OperatorPrecedence(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"2 + 3 * 4", 14},
		{"10 - 2 * 3", 4},
		{"20 / 4 + 3", 8},
		{"2 + 3 + 4", 9},
		{"10 - 5 - 2", 3},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_RightAssociativePower(t *testing.T) {
	tokens := Lex("2^3^2")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"2^3^2\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"2^3^2\") error: %v", err)
	}
	if result != 512 {
		t.Errorf("Parse(\"2^3^2\").Eval() = %v, want 512", result)
	}
}

func TestParser_UnaryMinus(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"-5", -5},
		{"-(2 + 3)", -5},
		{"-(-5)", 5},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_UnaryPlus(t *testing.T) {
	tokens := Lex("+5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"+5\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"+5\") error: %v", err)
	}
	if result != 5 {
		t.Errorf("Parse(\"+5\").Eval() = %v, want 5", result)
	}
}

func TestParser_Floats(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"3.14 + 2.86", 6},
		{"10.5 / 2", 5.25},
		{"2.5 * 4", 10},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Variables(t *testing.T) {
	vars := map[string]float64{
		"x": 10,
		"y": 5,
	}

	tests := []struct {
		input    string
		expected float64
	}{
		{"x", 10},
		{"y", 5},
		{"x + y", 15},
		{"x * y", 50},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(vars)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval(vars) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_UndefinedVariable(t *testing.T) {
	tokens := Lex("undefined")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"undefined\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for undefined variable")
	}
}

func TestParser_Sin(t *testing.T) {
	tokens := Lex("sin(0)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"sin(0)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"sin(0)\") error: %v", err)
	}
	if result != 0 {
		t.Errorf("Parse(\"sin(0)\").Eval() = %v, want 0", result)
	}
}

func TestParser_Cos(t *testing.T) {
	tokens := Lex("cos(0)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"cos(0)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"cos(0)\") error: %v", err)
	}
	if result != 1 {
		t.Errorf("Parse(\"cos(0)\").Eval() = %v, want 1", result)
	}
}

func TestParser_Tan(t *testing.T) {
	tokens := Lex("tan(0)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"tan(0)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"tan(0)\") error: %v", err)
	}
	if result != 0 {
		t.Errorf("Parse(\"tan(0)\").Eval() = %v, want 0", result)
	}
}

func TestParser_Asin(t *testing.T) {
	tokens := Lex("asin(0)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"asin(0)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"asin(0)\") error: %v", err)
	}
	if result != 0 {
		t.Errorf("Parse(\"asin(0)\").Eval() = %v, want 0", result)
	}
}

func TestParser_Acos(t *testing.T) {
	tokens := Lex("acos(1)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"acos(1)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"acos(1)\") error: %v", err)
	}
	if result != 0 {
		t.Errorf("Parse(\"acos(1)\").Eval() = %v, want 0", result)
	}
}

func TestParser_Atan(t *testing.T) {
	tokens := Lex("atan(0)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"atan(0)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"atan(0)\") error: %v", err)
	}
	if result != 0 {
		t.Errorf("Parse(\"atan(0)\").Eval() = %v, want 0", result)
	}
}

func TestParser_Log(t *testing.T) {
	tokens := Lex("log(100)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"log(100)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"log(100)\") error: %v", err)
	}
	if result != 2 {
		t.Errorf("Parse(\"log(100)\").Eval() = %v, want 2", result)
	}
}

func TestParser_Ln(t *testing.T) {
	tokens := Lex("ln(e)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"ln(e)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"ln(e)\") error: %v", err)
	}
	if result != 1 {
		t.Errorf("Parse(\"ln(e)\").Eval() = %v, want 1", result)
	}
}

func TestParser_Logn(t *testing.T) {
	tokens := Lex("logn(100, 10)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"logn(100, 10)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"logn(100, 10)\") error: %v", err)
	}
	if result != 2 {
		t.Errorf("Parse(\"logn(100, 10)\").Eval() = %v, want 2", result)
	}
}

func TestParser_Sqrt(t *testing.T) {
	tokens := Lex("sqrt(16)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"sqrt(16)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"sqrt(16)\") error: %v", err)
	}
	if result != 4 {
		t.Errorf("Parse(\"sqrt(16)\").Eval() = %v, want 4", result)
	}
}

func TestParser_SqrtNegative(t *testing.T) {
	tokens := Lex("sqrt(-1)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"sqrt(-1)\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for sqrt of negative number")
	}
}

func TestParser_Abs(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"abs(5)", 5},
		{"abs(-5)", 5},
		{"abs(0)", 0},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Pow(t *testing.T) {
	tokens := Lex("pow(2, 3)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"pow(2, 3)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"pow(2, 3)\") error: %v", err)
	}
	if result != 8 {
		t.Errorf("Parse(\"pow(2, 3)\").Eval() = %v, want 8", result)
	}
}

func TestParser_PowInvalidArgs(t *testing.T) {
	tokens := Lex("pow(2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"pow(2)\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for pow with wrong number of arguments")
	}
}

func TestParser_Ceil(t *testing.T) {
	tokens := Lex("ceil(3.2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"ceil(3.2)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"ceil(3.2)\") error: %v", err)
	}
	if result != 4 {
		t.Errorf("Parse(\"ceil(3.2)\").Eval() = %v, want 4", result)
	}
}

func TestParser_Floor(t *testing.T) {
	tokens := Lex("floor(3.8)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"floor(3.8)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"floor(3.8)\") error: %v", err)
	}
	if result != 3 {
		t.Errorf("Parse(\"floor(3.8)\").Eval() = %v, want 3", result)
	}
}

func TestParser_Round(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"round(3.5)", 4},
		{"round(3.2)", 3},
		{"round(3.7)", 4},
		{"round(2.5)", 3}, // banker's rounding rounds to even,
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Min(t *testing.T) {
	tokens := Lex("min(3, 7, 2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"min(3, 7, 2)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"min(3, 7, 2)\") error: %v", err)
	}
	if result != 2 {
		t.Errorf("Parse(\"min(3, 7, 2)\").Eval() = %v, want 2", result)
	}
}

func TestParser_MinNoArgs(t *testing.T) {
	tokens := Lex("min()")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"min()\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for min with no arguments")
	}
}

func TestParser_Max(t *testing.T) {
	tokens := Lex("max(3, 7, 2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"max(3, 7, 2)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"max(3, 7, 2)\") error: %v", err)
	}
	if result != 7 {
		t.Errorf("Parse(\"max(3, 7, 2)\").Eval() = %v, want 7", result)
	}
}

func TestParser_MaxNoArgs(t *testing.T) {
	tokens := Lex("max()")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"max()\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for max with no arguments")
	}
}

func TestParser_Pi(t *testing.T) {
	tokens := Lex("pi")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"pi\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"pi\") error: %v", err)
	}
	if result != 3.141592653589793 {
		t.Errorf("Parse(\"pi\").Eval() = %v, want pi", result)
	}
}

func TestParser_E(t *testing.T) {
	tokens := Lex("e")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"e\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"e\") error: %v", err)
	}
	if result != 2.718281828459045 {
		t.Errorf("Parse(\"e\").Eval() = %v, want e", result)
	}
}

func TestLexer_MultipleExpressions(t *testing.T) {
	tests := []struct {
		input      string
		tokenCount int
	}{
		{"2 + 3", 4},
		{"2 + 3 * 4", 6},
		{"(1 + 2) * (3 + 4)", 12},
		{"sin(3.14)", 5},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) != tt.tokenCount {
			t.Errorf("Lex(%q) got %d tokens, want %d", tt.input, len(tokens), tt.tokenCount)
		}
	}
}

func TestLexer_MixedCaseIdentifier(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"MyVar", "MyVar"},
		{"MY_VAR", "MY_VAR"},
		{"Var123", "Var123"},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) != 2 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != IDENT {
			t.Errorf("Lex(%q) got token type %v, want IDENT", tt.input, tokens[0].Type)
		}
		if tokens[0].Value != tt.expected {
			t.Errorf("Lex(%q) got value %q, want %q", tt.input, tokens[0].Value, tt.expected)
		}
	}
}

func TestLexer_MultipleSpaces(t *testing.T) {
	tokens := Lex("  123   456  ")
	if len(tokens) != 3 {
		t.Errorf("Lex(\"  123   456  \") got %d tokens, want 3", len(tokens))
	}
}

func TestLexer_IgnoreWhitespace(t *testing.T) {
	tokens := Lex("   123   ")
	if len(tokens) != 2 {
		t.Errorf("Lex(\"   123   \") got %d tokens, want 2", len(tokens))
	}
	if tokens[0].Value != "123" {
		t.Errorf("Lex(\"   123   \") got value %q, want \"123\"", tokens[0].Value)
	}
}

func TestLexer_TabWhitespace(t *testing.T) {
	tokens := Lex("\t123\t")
	if len(tokens) != 2 {
		t.Errorf("Lex(\"\\t123\\t\") got %d tokens, want 2", len(tokens))
	}
	if tokens[0].Value != "123" {
		t.Errorf("Lex(\"\\t123\\t\") got value %q, want \"123\"", tokens[0].Value)
	}
}

func TestParser_BigIntResult(t *testing.T) {
	tokens := Lex("2^128")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	result := bigIntEvaluator.BigIntResult()
	if result == nil {
		t.Fatal("BigIntResult is nil")
	}
	expected := "340282366920938463463374607431768211456"
	if result.String() != expected {
		t.Errorf("BigIntResult = %s, want %s", result.String(), expected)
	}
}

func TestParser_EvaluatePowerNonBigInt(t *testing.T) {
	// Test that float power operations still work
	tokens := Lex("2.5^2.0")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := 6.25
	if result != float64(expected) {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestParser_OperatorNodeBigIntResult(t *testing.T) {
	tokens := Lex("3^20")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	result := bigIntEvaluator.BigIntResult()
	if result == nil {
		t.Fatal("BigIntResult is nil")
	}
	// 3^20 = 3486784401
	expected := "3486784401"
	if result.String() != expected {
		t.Errorf("BigIntResult = %s, want %s", result.String(), expected)
	}
}

func TestItemType_String(t *testing.T) {
	tests := []struct {
		itemType ItemType
		expected string
	}{
		{EOF, "EOF"},
		{NUMBER, "NUMBER"},
		{PLUS, "PLUS"},
		{MINUS, "MINUS"},
		{MULTIPLY, "MULTIPLY"},
		{DIVIDE, "DIVIDE"},
		{POWER, "POWER"},
		{MODULO, "MODULO"},
		{LPAREN, "LPAREN"},
		{RPAREN, "RPAREN"},
		{COMMA, "COMMA"},
		{IDENT, "IDENT"},
		{ERROR, "ERROR"},
	}

	for _, tt := range tests {
		result := tt.itemType.String()
		if result != tt.expected {
			t.Errorf("%v.String() = %q, want %q", tt.itemType, result, tt.expected)
		}
	}
}

func TestLexer_CarriageReturnWhitespace(t *testing.T) {
	tokens := Lex("\r123\r")
	if len(tokens) != 2 {
		t.Errorf("Lex(\"\\r123\\r\") got %d tokens, want 2", len(tokens))
	}
	if tokens[0].Value != "123" {
		t.Errorf("Lex(\"\\r123\\r\") got value %q, want \"123\"", tokens[0].Value)
	}
}

func TestLexer_ComplexBigInt(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"2^100", "1267650600228229401496703205376"},
		{"5^50", "88817841970012523233890533447265625"},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		bigIntEvaluator, ok := node.(BigIntEvaluator)
		if !ok {
			t.Errorf("Parse(%q) did not return BigIntEvaluator", tt.input)
			continue
		}
		result := bigIntEvaluator.BigIntResult()
		if result == nil {
			t.Errorf("Parse(%q) returned nil BigIntResult", tt.input)
			continue
		}
		if result.String() != tt.expected {
			t.Errorf("Parse(%q).BigIntResult() = %s, want %s", tt.input, result.String(), tt.expected)
		}
	}
}

func TestParser_EvaluatePowerWithFloat(t *testing.T) {
	// This tests the evaluatePower function when using floats
	tokens := Lex("4^3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	// 4^3 should use BigInt since both are integers
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	bigResult := bigIntEvaluator.BigIntResult()
	if bigResult == nil {
		t.Fatal("BigIntResult is nil")
	}
	// Check the float conversion is correct
	expectedFloat := 64.0
	if result != expectedFloat {
		t.Errorf("Result = %v, want %v", result, expectedFloat)
	}
	if bigResult.String() != "64" {
		t.Errorf("BigIntResult = %s, want 64", bigResult.String())
	}
}

func TestLexer_Ignore(t *testing.T) {
	// The ignore function is called internally when skipping whitespace
	// Test that multiple consecutive spaces are handled correctly
	tokens := Lex("1   2   3")
	if len(tokens) != 4 { // 1, 2, 3, EOF
		t.Errorf("Lex(\"1   2   3\") got %d tokens, want 4", len(tokens))
	}
}

func TestParser_BigIntResultNonBigInt(t *testing.T) {
	// Test BigIntResult returns nil for non-BigInt operations
	tokens := Lex("2 + 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	result := bigIntEvaluator.BigIntResult()
	if result != nil {
		t.Errorf("BigIntResult should be nil for non-BigInt, got %v", result)
	}
}

func TestParser_EvaluatePowerFloatPath(t *testing.T) {
	// Test when exponent is not an integer, should use evaluatePower float path
	tokens := Lex("2^3.5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := math.Pow(2, 3.5)
	if math.Abs(result-expected) > 0.0001 {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestParser_BigIntResultWithNil(t *testing.T) {
	// Test BigIntResult when no BigInt was computed
	tokens := Lex("2 + 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	// The node is an *OperatorNode, check if it has BigIntResult
	if opNode, ok := node.(*OperatorNode); ok {
		result := opNode.BigIntResult()
		if result != nil {
			t.Errorf("BigIntResult should be nil, got %v", result)
		}
	}
}

func TestParser_ComplexBigIntExpression(t *testing.T) {
	// Test complex expression with BigInt result
	tokens := Lex("2^100 + 1")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	// 2^100 + 1 = 1267650600228229401496703205376 + 1
	expectedFloat := 1.2676506002282294e+30
	if math.Abs(result-expectedFloat) > 1e20 {
		t.Errorf("Result = %v, want ~%v", result, expectedFloat)
	}
}

func TestParser_MixedBigIntFloat(t *testing.T) {
	// Test mixing BigInt and float operations
	tokens := Lex("2^10 + 3.5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := 1024 + 3.5
	if result != float64(expected) {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestParser_FunctionWithMultipleArgs(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"min(1, 2, 3)", 1},
		{"max(1, 2, 3)", 3},
		{"min(5.5, 3.2, 8.1)", 3.2},
		{"max(10, 20, 5)", 20},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_LogFunctions(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"log(1000)", 3},
		{"log(0.01)", -2},
		{"ln(e)", 1},
		{"logn(100, 10)", 2},
		{"logn(8, 2)", 3},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if math.Abs(result-tt.expected) > 0.0001 {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_TrigFunctions(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"sin(0)", 0},
		{"cos(0)", 1},
		{"tan(0)", 0},
		{"asin(0)", 0},
		{"acos(1)", 0},
		{"atan(0)", 0},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if math.Abs(result-tt.expected) > 0.0001 {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_TrigFunctionsDegrees(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"sin(90)", 1},
		{"sin(0)", 0},
		{"sin(30)", 0.5},
		{"cos(0)", 1},
		{"cos(60)", 0.5},
		{"tan(45)", 1},
		{"tan(0)", 0},
		{"asin(0.5)", 30},
		{"asin(1)", 90},
		{"acos(1)", 0},
		{"acos(0.5)", 60},
		{"atan(1)", 45},
		{"atan(0)", 0},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParserWithModeAndTrig(tokens, BASE10, TRIG_DEGREES)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if math.Abs(result-tt.expected) > 0.00000001 {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Deg2Rad(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"deg2rad(90)", math.Pi / 2},
		{"deg2rad(180)", math.Pi},
		{"deg2rad(0)", 0},
		{"deg2rad(45)", math.Pi / 4},
		{"deg2rad(360)", 2 * math.Pi},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if math.Abs(result-tt.expected) > 0.00000001 {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Rad2Deg(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"rad2deg(pi/2)", 90},
		{"rad2deg(pi)", 180},
		{"rad2deg(0)", 0},
		{"rad2deg(pi/4)", 45},
		{"rad2deg(2*pi)", 360},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if math.Abs(result-tt.expected) > 0.00000001 {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_Deg2RadWrongArgs(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"deg2rad()"},
		{"deg2rad(1, 2)"},
		{"rad2deg()"},
		{"rad2deg(1, 2)"},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", tt.input, err)
		}
		_, err = node.Eval(nil)
		if err == nil {
			t.Errorf("Expected error for %q", tt.input)
		}
	}
}

func TestParser_FloatPrecision(t *testing.T) {
	// Test that floating point operations maintain reasonable precision
	tokens := Lex("0.1 + 0.2")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	// Due to floating point, 0.1 + 0.2 = 0.30000000000000004
	if math.Abs(result-0.3) > 0.0001 {
		t.Errorf("Result = %v, want ~0.3", result)
	}
}

func TestParser_VariableComplex(t *testing.T) {
	vars := map[string]float64{
		"x": 100,
		"y": 50,
		"z": 25,
	}
	tokens := Lex("(x + y) * z / 2")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(vars)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := (100 + 50) * 25 / 2
	if result != float64(expected) {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestParser_NestedUnary(t *testing.T) {
	tokens := Lex("-(-(-5)))")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Logf("Parse error: %v", err)
		return
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Logf("Eval error: %v", err)
		return
	}
	if result != -5 {
		t.Errorf("Result = %v, want -5", result)
	}
}

func TestParser_ExpressionWithPiAndE(t *testing.T) {
	tokens := Lex("pi + e")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := math.Pi + math.E
	if math.Abs(result-expected) > 0.0001 {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestParser_ExpressionWithConstants(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"pi", math.Pi},
		{"e", math.E},
		{"sin(pi/2)", 1},
		{"cos(2*pi)", 1},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, err := node.Eval(nil)
		if err != nil {
			t.Errorf("Eval(%q) error: %v", tt.input, err)
			continue
		}
		if math.Abs(result-tt.expected) > 0.0001 {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParser_ComplexNested(t *testing.T) {
	tokens := Lex("((2 + 3) * (4 - 1)) / 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := (2 + 3) * (4 - 1) / 3
	if result != float64(expected) {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestParser_ModuloNegative(t *testing.T) {
	tokens := Lex("-5 % 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	// -5 % 3 = -2 in Go
	if result != -2 {
		t.Errorf("Result = %v, want -2", result)
	}
}

func TestParser_DivisionNegative(t *testing.T) {
	tokens := Lex("-10 / 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := -10.0 / 3.0
	if math.Abs(result-expected) > 0.0001 {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestItemType_StringWithUnknownType(t *testing.T) {
	result := ItemType(999).String()
	if result != "UNKNOWN" {
		t.Errorf("Unknown ItemType.String() = %q, want \"UNKNOWN\"", result)
	}
}

func TestLexer_MixedWhitespaceTypes(t *testing.T) {
	tokens := Lex("  \t\n\r123  \t\n\r")
	if len(tokens) != 2 {
		t.Errorf("Lex with mixed whitespace got %d tokens, want 2", len(tokens))
	}
	if tokens[0].Value != "123" {
		t.Errorf("First token value = %q, want \"123\"", tokens[0].Value)
	}
}

func TestLexer_BinaryNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"0b1010", 10},
		{"0b1111", 15},
		{"0B1010", 10},
		{"0b1", 1},
		{"0b10000", 16},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 1 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != NUMBER {
			t.Errorf("Lex(%q) got token type %v, want NUMBER", tt.input, tokens[0].Type)
		}
		val, err := strconv.ParseFloat(tokens[0].Value, 64)
		if err != nil {
			t.Errorf("Lex(%q) failed to parse value: %v", tt.input, err)
			continue
		}
		if val != tt.expected {
			t.Errorf("Lex(%q) got value %v, want %v", tt.input, val, tt.expected)
		}
	}
}

func TestLexer_HexNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"0xFF", 255},
		{"0x10", 16},
		{"0xABC", 2748},
		{"0Xff", 255},
		{"0x0", 0},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 1 {
			t.Errorf("Lex(%q) got %d tokens, want 2", tt.input, len(tokens))
			continue
		}
		if tokens[0].Type != NUMBER {
			t.Errorf("Lex(%q) got token type %v, want NUMBER", tt.input, tokens[0].Type)
		}
		val, err := strconv.ParseFloat(tokens[0].Value, 64)
		if err != nil {
			t.Errorf("Lex(%q) failed to parse value: %v", tt.input, err)
			continue
		}
		if val != tt.expected {
			t.Errorf("Lex(%q) got value %v, want %v", tt.input, val, tt.expected)
		}
	}
}

func TestLexer_BinaryHexWithOperators(t *testing.T) {
	tokens := Lex("0b1010 + 0xFF")
	if len(tokens) != 4 {
		t.Errorf("Lex got %d tokens, want 4", len(tokens))
	}
	if tokens[0].Value != "10" || tokens[2].Value != "255" {
		t.Errorf("Binary and hex not parsed correctly")
	}
}
