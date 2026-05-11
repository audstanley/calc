package lexer

import (
	"math"
	"strconv"
	"testing"
)

func TestParser_PowerBigInt(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"2^10", "1024"},
		{"2^64", "18446744073709551616"},
		{"2^128", "340282366920938463463374607431768211456"},
		{"3^20", "3486784401"},
		{"10^10", "10000000000"},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		parser := NewParser(tokens)
		node, err := parser.Parse()
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.input, err)
			continue
		}
		result, ok := node.(BigIntEvaluator)
		if !ok {
			t.Errorf("Parse(%q) did not return BigIntEvaluator", tt.input)
			continue
		}
		bigIntResult := result.BigIntResult()
		if bigIntResult == nil {
			t.Errorf("Parse(%q) returned nil BigIntResult", tt.input)
			continue
		}
		if bigIntResult.String() != tt.expected {
			t.Errorf("Parse(%q).BigIntResult() = %s, want %s", tt.input, bigIntResult.String(), tt.expected)
		}
	}
}

func TestParser_ComplexExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"(2 + 3) * (4 + 5)", 45},
		{"2 * 3 + 4 * 5", 26},
		{"10 + 20 - 5 * 2", 20},
		{"(10 + 20) / 3 + 5", 15},
		{"2^3 + 4^2", 24},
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

func TestParser_FunctionErrors(t *testing.T) {
	tests := []struct {
		input string
		name  string
	}{
		{"sin()", "sin requires 1 argument"},
		{"cos(1, 2)", "cos requires 1 argument"},
		{"log(-1)", "log argument must be positive"},
		{"ln(0)", "ln argument must be positive"},
		{"logn(10, 0)", "logn base must be positive and not 1"},
		{"logn(0, 10)", "logn argument must be positive"},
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
			t.Errorf("Expected error for %s, got nil", tt.name)
		} else if err.Error() != tt.name {
			t.Errorf("Expected error %q, got %q", tt.name, err.Error())
		}
	}
}

func TestParser_NestedParentheses(t *testing.T) {
	tokens := Lex("((2 + 3) * (4 + 5))")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Logf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if result != 45 {
		t.Errorf("Result = %v, want 45", result)
	}
}

func TestParser_ChainedOperations(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"1 + 2 + 3 + 4", 10},
		{"100 - 10 - 10 - 10", 70},
		{"2 * 3 * 4 * 5", 120},
		{"1000 / 10 / 5 / 2", 10},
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

func TestParser_FloatDivision(t *testing.T) {
	tokens := Lex("7 / 2")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Logf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	expected := 3.5
	if math.Abs(result-expected) > 0.0001 {
		t.Errorf("Result = %v, want %v", result, expected)
	}
}

func TestParser_MixedIntegerFloat(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"2 + 3.5", 5.5},
		{"10.5 * 2", 21},
		{"20 / 4.0", 5},
		{"3^2.5", 15.588457268119896},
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

func TestParser_VariableWithExpression(t *testing.T) {
	vars := map[string]float64{
		"x": 10,
		"y": 3,
	}
	tokens := Lex("x * y + 5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Logf("Parse error: %v", err)
	}
	result, err := node.Eval(vars)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if result != 35 {
		t.Errorf("Result = %v, want 35", result)
	}
}

func TestParser_PowerFloat(t *testing.T) {
	tokens := Lex("4.0^2.0")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Logf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if result != 16 {
		t.Errorf("Result = %v, want 16", result)
	}
}

func TestParser_LeadingZeros(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"007", "7"},
		{"00.5", "0.5"},
		{"0123", "123"},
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
		expectedFloat, _ := strconv.ParseFloat(tt.expected, 64)
		if result != expectedFloat {
			t.Errorf("Parse(%q).Eval() = %v, want %v", tt.input, result, expectedFloat)
		}
	}
}

func TestParser_EmptyParentheses(t *testing.T) {
	tokens := Lex("()")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err == nil {
		// Empty parentheses should fail during eval
		_, err = node.Eval(nil)
		if err == nil {
			t.Error("Expected error for empty parentheses")
		}
	}
}

func TestParser_Expect(t *testing.T) {
	// Test expect function with correct token
	tokens := []Token{{Type: PLUS}}
	parser := NewParser(tokens)
	err := parser.expect(PLUS)
	if err != nil {
		t.Errorf("expect(PLUS) error: %v", err)
	}

	// Test expect function with wrong token
	tokens = []Token{{Type: MINUS}}
	parser = NewParser(tokens)
	err = parser.expect(PLUS)
	if err == nil {
		t.Error("expect(PLUS) should error when token is MINUS")
	}
}

func TestParser_Current(t *testing.T) {
	tokens := []Token{{Type: NUMBER, Value: "123"}}
	parser := NewParser(tokens)
	tok := parser.current()
	if tok.Type != NUMBER {
		t.Errorf("current() = %v, want NUMBER", tok.Type)
	}
}

func TestParser_Next(t *testing.T) {
	tokens := []Token{{Type: NUMBER, Value: "123"}, {Type: PLUS}}
	parser := NewParser(tokens)
	tok := parser.next()
	if tok.Type != NUMBER {
		t.Errorf("next() = %v, want NUMBER", tok.Type)
	}
}

func TestParser_ParseIncomplete(t *testing.T) {
	tokens := []Token{{Type: NUMBER, Value: "123"}, {Type: EOF}}
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if result != 123 {
		t.Errorf("Result = %v, want 123", result)
	}
}

func TestParser_ParseSingleNumber(t *testing.T) {
	tokens := []Token{{Type: NUMBER, Value: "42"}, {Type: EOF}}
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if result != 42 {
		t.Errorf("Result = %v, want 42", result)
	}
}

func TestParser_ParseSingleFloat(t *testing.T) {
	tokens := []Token{{Type: NUMBER, Value: "3.14"}, {Type: EOF}}
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if math.Abs(result-3.14) > 0.0001 {
		t.Errorf("Result = %v, want 3.14", result)
	}
}

func TestParser_ParseUnaryPlus(t *testing.T) {
	tokens := []Token{{Type: PLUS, Value: "+"}, {Type: NUMBER, Value: "5"}, {Type: EOF}}
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if result != 5 {
		t.Errorf("Result = %v, want 5", result)
	}
}

func TestParser_ParseComplexUnary(t *testing.T) {
	tokens := []Token{{Type: MINUS, Value: "-"}, {Type: LPAREN, Value: "("}, {Type: NUMBER, Value: "5"}, {Type: MINUS, Value: "-"}, {Type: NUMBER, Value: "3"}, {Type: RPAREN, Value: ")"}, {Type: EOF}}
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if result != -2 {
		t.Errorf("Result = %v, want -2", result)
	}
}

func TestParser_FunctionNoArgs(t *testing.T) {
	tokens := Lex("sin()")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for sin with no args")
	}
}

func TestParser_FunctionOneExtraArg(t *testing.T) {
	tokens := Lex("sin(1, 2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for sin with 2 args")
	}
}

func TestParser_UnknownBinaryOperator(t *testing.T) {
	tokens := Lex("2 @ 3")
	// The lexer returns an ERROR token for unknown characters
	if len(tokens) < 2 {
		t.Fatal("Expected at least 2 tokens")
	}
	if tokens[1].Type != ERROR {
		t.Errorf("Expected ERROR token at index 1, got %v", tokens[1].Type)
	}
}

func TestParser_UnknownUnaryOperator(t *testing.T) {
	tokens := Lex("@5")
	// The lexer returns an ERROR token for unknown characters
	if len(tokens) < 1 {
		t.Fatal("Expected at least one token")
	}
	if tokens[0].Type != ERROR {
		t.Errorf("Expected ERROR token, got %v", tokens[0].Type)
	}
}

func TestParser_FunctionArgumentErrors(t *testing.T) {
	tests := []struct {
		input     string
		wantError string
	}{
		{"sin()", "sin requires 1 argument"},
		{"log()", "log requires 1 argument"},
		{"ln()", "ln requires 1 argument"},
		{"sqrt()", "sqrt requires 1 argument"},
		{"pow()", "pow requires 2 arguments"},
		{"min()", "min requires at least 1 argument"},
		{"max()", "max requires at least 1 argument"},
		{"sin(1, 2)", "sin requires 1 argument"},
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
			t.Errorf("Parse(%q).Eval() should error", tt.input)
			continue
		}
		if err.Error() != tt.wantError {
			t.Errorf("Parse(%q).Eval() error = %q, want %q", tt.input, err.Error(), tt.wantError)
		}
	}
}

func TestParser_FunctionValueErrors(t *testing.T) {
	tests := []struct {
		input     string
		wantError string
	}{
		{"log(-1)", "log argument must be positive"},
		{"ln(0)", "ln argument must be positive"},
		{"sqrt(-1)", "sqrt of negative number"},
		{"logn(0, 10)", "logn argument must be positive"},
		{"logn(10, 1)", "logn base must be positive and not 1"},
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
			t.Errorf("Parse(%q).Eval() should error", tt.input)
			continue
		}
		if err.Error() != tt.wantError {
			t.Errorf("Parse(%q).Eval() error = %q, want %q", tt.input, err.Error(), tt.wantError)
		}
	}
}

func TestParser_ParseEmpty(t *testing.T) {
	tokens := []Token{{Type: EOF}}
	parser := NewParser(tokens)
	_, err := parser.Parse()
	if err == nil {
		t.Error("Parse empty expression should error")
	}
}

func TestParser_ParseMissingParen(t *testing.T) {
	tokens := Lex("(2 + 3")
	parser := NewParser(tokens)
	_, err := parser.Parse()
	if err == nil {
		t.Error("Parse with missing closing paren should error")
	}
}

func TestParser_ParseUnexpectedEOF(t *testing.T) {
	tokens := Lex("2 +")
	parser := NewParser(tokens)
	_, err := parser.Parse()
	if err == nil {
		t.Error("Parse with unexpected EOF should error")
	}
}

func TestParser_BitwiseXor(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"10 ^ 2", 8},
		{"15 ^ 7", 8},
		{"255 ^ 15", 240},
		{"0 ^ 0", 0},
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

func TestParser_PowerNoSpace(t *testing.T) {
	tokens := Lex("2^3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"2^3\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"2^3\") error: %v", err)
	}
	if result != 8 {
		t.Errorf("Parse(\"2^3\").Eval() = %v, want 8", result)
	}
}

func TestParser_MixedSpacingError(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"2^ 3"},
		{"2 ^3"},
	}

	for _, tt := range tests {
		tokens := Lex(tt.input)
		if len(tokens) < 2 {
			t.Fatalf("Lex(%q) should produce at least 2 tokens", tt.input)
		}
		if tokens[1].Type != ERROR {
			t.Errorf("Lex(%q) should produce ERROR token for mixed spacing", tt.input)
		}
	}
}
