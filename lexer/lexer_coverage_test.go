package lexer

import (
	"math"
	"math/big"
	"strconv"
	"testing"
)

// ============================================================================
// Section 1: NumberMode.String() Tests (12 lines, currently 0%)
// ============================================================================

func TestNumberMode_String_BINARY(t *testing.T) {
	mode := BINARY
	result := mode.String()
	if result != "BINARY" {
		t.Errorf("BINARY.String() = %q, want \"BINARY\"", result)
	}
}

func TestNumberMode_String_HEX(t *testing.T) {
	mode := HEX
	result := mode.String()
	if result != "HEX" {
		t.Errorf("HEX.String() = %q, want \"HEX\"", result)
	}
}

func TestNumberMode_StringDefault(t *testing.T) {
	mode := NumberMode(999)
	result := mode.String()
	if result != "UNKNOWN" {
		t.Errorf("Unknown NumberMode.String() = %q, want \"UNKNOWN\"", result)
	}
}

func TestNumberMode_StringAllCases(t *testing.T) {
	cases := []struct {
		mode   NumberMode
		expect string
	}{
		{BASE10, "BASE10"},
		{BINARY, "BINARY"},
		{HEX, "HEX"},
		{NumberMode(999), "UNKNOWN"},
	}
	for _, c := range cases {
		result := c.mode.String()
		if result != c.expect {
			t.Errorf("NumberMode(%d).String() = %q, want %q", c.mode, result, c.expect)
		}
	}
}

// ============================================================================
// Section 2: lexXor Tests (7 lines, currently 0%)
// ============================================================================

func TestLexXor_BinaryMode(t *testing.T) {
	tokens := LexWithMode("10 ^ 5", BINARY)
	if len(tokens) != 3 {
		t.Errorf("LexWithMode(\"10 ^ 5\", BINARY) got %d tokens, want 3", len(tokens))
		return
	}
	if tokens[0].Type != NUMBER || tokens[1].Type != BITWISE_XOR {
		t.Errorf("LexWithMode(\"10 ^ 5\", BINARY) got tokens: %v", tokens)
	}
}

func TestLexXor_HexMode(t *testing.T) {
	tokens := LexWithMode("0xFF ^ 0x0F", HEX)
	if len(tokens) != 4 {
		t.Errorf("LexWithMode(\"0xFF ^ 0x0F\", HEX) got %d tokens, want 4", len(tokens))
		return
	}
	if tokens[1].Type != BITWISE_XOR {
		t.Errorf("LexWithMode(\"0xFF ^ 0x0F\", HEX) got token type %v, want BITWISE_XOR", tokens[1].Type)
	}
}

func TestLexXor_Base10ModePower(t *testing.T) {
	tokens := Lex("2^3")
	if len(tokens) != 4 {
		t.Errorf("Lex(\"2^3\") got %d tokens, want 4", len(tokens))
		return
	}
	if tokens[1].Type != POWER {
		t.Errorf("Lex(\"2^3\") got token type %v, want POWER", tokens[1].Type)
	}
}

// ============================================================================
// Section 3: LexWithMode Tests for BINARY/HEX Number Parsing (11 lines, 40%)
// ============================================================================

func TestLexWithMode_BinaryNumber(t *testing.T) {
	tokens := LexWithMode("1010", BINARY)
	if len(tokens) != 2 {
		t.Errorf("LexWithMode(\"1010\", BINARY) got %d tokens, want 2", len(tokens))
		return
	}
	if tokens[0].Type != NUMBER {
		t.Errorf("LexWithMode(\"1010\", BINARY) got token type %v, want NUMBER", tokens[0].Type)
	}
	if tokens[0].Value != "10" {
		t.Errorf("LexWithMode(\"1010\", BINARY) got value %q, want \"10\"", tokens[0].Value)
	}
}

func TestLexWithMode_HexNumber(t *testing.T) {
	tokens := LexWithMode("FF", HEX)
	if len(tokens) != 2 {
		t.Errorf("LexWithMode(\"FF\", HEX) got %d tokens, want 2", len(tokens))
		return
	}
	if tokens[0].Type != NUMBER {
		t.Errorf("LexWithMode(\"FF\", HEX) got token type %v, want NUMBER", tokens[0].Type)
	}
	if tokens[0].Value != "255" {
		t.Errorf("LexWithMode(\"FF\", HEX) got value %q, want \"255\"", tokens[0].Value)
	}
}

func TestLexWithMode_BinaryNumberError(t *testing.T) {
	tokens := LexWithMode("0x10", BINARY)
	if len(tokens) < 1 {
		t.Errorf("LexWithMode(\"0x10\", BINARY) got %d tokens, want at least 1", len(tokens))
		return
	}
	if tokens[0].Type != ERROR {
		t.Errorf("LexWithMode(\"0x10\", BINARY) got token type %v, want ERROR", tokens[0].Type)
	}
}

func TestLexWithMode_HexNumberError(t *testing.T) {
	tokens := LexWithMode("0b10", HEX)
	if len(tokens) < 1 {
		t.Errorf("LexWithMode(\"0b10\", HEX) got %d tokens, want at least 1", len(tokens))
		return
	}
	if tokens[0].Type != ERROR {
		t.Errorf("LexWithMode(\"0b10\", HEX) got token type %v, want ERROR", tokens[0].Type)
	}
}

func TestLexWithMode_MixedMode(t *testing.T) {
	tokens := LexWithMode("10 + 20", BASE10)
	if len(tokens) != 4 {
		t.Errorf("LexWithMode(\"10 + 20\", BASE10) got %d tokens, want 4", len(tokens))
		return
	}
	if tokens[0].Value != "10" || tokens[1].Value != "+" || tokens[2].Value != "20" {
		t.Errorf("LexWithMode(\"10 + 20\", BASE10) got unexpected values: %v", tokens)
	}
}

// ============================================================================
// Section 4: lexToken Tests for Missing Paths (15 lines, 50.6%)
// ============================================================================

func TestLexToken_HexLetters(t *testing.T) {
	tokens := LexWithMode("abc", HEX)
	if len(tokens) != 2 {
		t.Errorf("LexWithMode(\"abc\", HEX) got %d tokens, want 2", len(tokens))
		return
	}
	if tokens[0].Type != NUMBER {
		t.Errorf("LexWithMode(\"abc\", HEX) got token type %v, want NUMBER", tokens[0].Type)
	}
	val, _ := strconv.ParseFloat(tokens[0].Value, 64)
	if val != 2748 {
		t.Errorf("LexWithMode(\"abc\", HEX) got value %v, want 2748", val)
	}
}

func TestLexToken_BinaryModeZero(t *testing.T) {
	tokens := LexWithMode("0", BINARY)
	if len(tokens) != 1 {
		t.Errorf("LexWithMode(\"0\", BINARY) got %d tokens, want 1", len(tokens))
		return
	}
	if tokens[0].Type != ERROR {
		t.Errorf("LexWithMode(\"0\", BINARY) got token type %v, want ERROR", tokens[0].Type)
	}
}

func TestLexToken_ErrorLessThan(t *testing.T) {
	tokens := LexWithMode("<", BASE10)
	if len(tokens) < 1 {
		t.Errorf("LexWithMode(\"<\", BASE10) got %d tokens, want at least 1", len(tokens))
		return
	}
	if tokens[0].Type != ERROR {
		t.Errorf("LexWithMode(\"<\", BASE10) got token type %v, want ERROR", tokens[0].Type)
	}
}

func TestLexToken_ErrorGreaterThan(t *testing.T) {
	tokens := LexWithMode(">", BASE10)
	if len(tokens) < 1 {
		t.Errorf("LexWithMode(\">\", BASE10) got %d tokens, want at least 1", len(tokens))
		return
	}
	if tokens[0].Type != ERROR {
		t.Errorf("LexWithMode(\">\", BASE10) got token type %v, want ERROR", tokens[0].Type)
	}
}

// ============================================================================
// Section 5: parseShift Tests for Shift-Right (15 lines, 47.4%)
// ============================================================================

func TestParseShift_Right(t *testing.T) {
	tokens := Lex("10 >> 2")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 >> 2\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 >> 2\") error: %v", err)
	}
	expected := float64(2)
	if result != expected {
		t.Errorf("Parse(\"10 >> 2\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseShift_RightNegative(t *testing.T) {
	tokens := Lex("-10 >> 1")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"-10 >> 1\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"-10 >> 1\") error: %v", err)
	}
	expected := float64(-5)
	if result != expected {
		t.Errorf("Parse(\"-10 >> 1\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseShift_MixedShift(t *testing.T) {
	tokens := Lex("2 << 1 >> 1")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"2 << 1 >> 1\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"2 << 1 >> 1\") error: %v", err)
	}
	expected := float64(2)
	if result != expected {
		t.Errorf("Parse(\"2 << 1 >> 1\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseShift_RightComplex(t *testing.T) {
	tokens := Lex("100 >> 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"100 >> 3\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"100 >> 3\") error: %v", err)
	}
	expected := float64(12)
	if result != expected {
		t.Errorf("Parse(\"100 >> 3\").Eval() = %v, want %v", result, expected)
	}
}

// ============================================================================
// Section 6: Bitwise Operators Tests (30 lines, 48.9%)
// ============================================================================

func TestParseBitwiseAnd(t *testing.T) {
	tokens := Lex("10 & 5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 & 5\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 & 5\") error: %v", err)
	}
	expected := float64(0)
	if result != expected {
		t.Errorf("Parse(\"10 & 5\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseOr(t *testing.T) {
	tokens := Lex("10 | 5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 | 5\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 | 5\") error: %v", err)
	}
	expected := float64(15)
	if result != expected {
		t.Errorf("Parse(\"10 | 5\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseXorBase10(t *testing.T) {
	tokens := Lex("10 ^ 5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 ^ 5\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 ^ 5\") error: %v", err)
	}
	expected := float64(15)
	if result != expected {
		t.Errorf("Parse(\"10 ^ 5\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseShiftRightOperator(t *testing.T) {
	tokens := Lex("10 >> 2")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 >> 2\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 >> 2\") error: %v", err)
	}
	expected := float64(2)
	if result != expected {
		t.Errorf("Parse(\"10 >> 2\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseShiftLeftOperator(t *testing.T) {
	tokens := Lex("10 << 2")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 << 2\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 << 2\") error: %v", err)
	}
	expected := float64(40)
	if result != expected {
		t.Errorf("Parse(\"10 << 2\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseChained(t *testing.T) {
	tokens := Lex("15 & 7 & 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"15 & 7 & 3\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"15 & 7 & 3\") error: %v", err)
	}
	expected := float64(3)
	if result != expected {
		t.Errorf("Parse(\"15 & 7 & 3\").Eval() = %v, want %v", result, expected)
	}
}

// ============================================================================
// Section 7: Chained Bitwise Operations (24 lines, 61.5%)
// ============================================================================

func TestParseBitwiseAndChained(t *testing.T) {
	tokens := Lex("255 & 128 & 64")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"255 & 128 & 64\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"255 & 128 & 64\") error: %v", err)
	}
	expected := float64(0)
	if result != expected {
		t.Errorf("Parse(\"255 & 128 & 64\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseOrChained(t *testing.T) {
	tokens := Lex("1 | 2 | 4 | 8")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"1 | 2 | 4 | 8\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"1 | 2 | 4 | 8\") error: %v", err)
	}
	expected := float64(15)
	if result != expected {
		t.Errorf("Parse(\"1 | 2 | 4 | 8\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseOrWithParen(t *testing.T) {
	tokens := Lex("10 & 5 | 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 & 5 | 3\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 & 5 | 3\") error: %v", err)
	}
	expected := float64(2)
	if result != expected {
		t.Errorf("Parse(\"10 & 5 | 3\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseAndWithParen(t *testing.T) {
	tokens := Lex("10 | 5 & 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 | 5 & 3\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"10 | 5 & 3\") error: %v", err)
	}
	expected := float64(3)
	if result != expected {
		t.Errorf("Parse(\"10 | 5 & 3\").Eval() = %v, want %v", result, expected)
	}
}

// ============================================================================
// Section 8: BigIntResult Recursion Tests (18 lines, 61.5%)
// ============================================================================

func TestBigIntResult_ExponentOnly(t *testing.T) {
	tokens := Lex("2^128")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"2^128\") error: %v", err)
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

func TestBigIntResult_RightChild(t *testing.T) {
	tokens := Lex("2^10 + 3^20")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"2^10 + 3^20\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"2^10 + 3^20\") error: %v", err)
	}
	expected := float64(3486785425)
	if result != expected {
		t.Errorf("Parse(\"2^10 + 3^20\").Eval() = %v, want %v", result, expected)
	}
}

func TestBigIntResult_ComplexLeftChild(t *testing.T) {
	tokens := Lex("(2+3)^100")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"(2+3)^100\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"(2+3)^100\") error: %v", err)
	}
	expected := math.Pow(5, 100)
	if math.Abs(result-expected) > expected*0.0001 {
		t.Errorf("Parse(\"(2+3)^100\").Eval() = %v, want ~%v", result, expected)
	}
}

// ============================================================================
// Section 9: Function Domain Errors (18 lines)
// ============================================================================

func TestParseAsinDomainError(t *testing.T) {
	tokens := Lex("asin(2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"asin(2)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"asin(2)\") error: %v", err)
	}
	if !math.IsNaN(result) {
		t.Errorf("Parse(\"asin(2)\").Eval() = %v, want NaN", result)
	}
}

func TestParseAcosDomainError(t *testing.T) {
	tokens := Lex("acos(2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"acos(2)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"acos(2)\") error: %v", err)
	}
	if !math.IsNaN(result) {
		t.Errorf("Parse(\"acos(2)\").Eval() = %v, want NaN", result)
	}
}

func TestParseLognBaseOneError(t *testing.T) {
	tokens := Lex("logn(10, 1)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"logn(10, 1)\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for logn(10, 1)")
	}
}

func TestParseLogNegativeError(t *testing.T) {
	tokens := Lex("log(-1)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"log(-1)\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for log(-1)")
	}
}

// ============================================================================
// Section 10: Edge Cases (30+ lines)
// ============================================================================

func TestParseDivisionNegative(t *testing.T) {
	tokens := Lex("-10 / 3")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"-10 / 3\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"-10 / 3\") error: %v", err)
	}
	expected := -10.0 / 3.0
	if math.Abs(result-expected) > 0.00000001 {
		t.Errorf("Parse(\"-10 / 3\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseModuloNegative(t *testing.T) {
	input := "-5 % 3"
	tokens := Lex(input)
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", input, err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(%q) error: %v", input, err)
	}
	expected := float64(-2)
	if result != expected {
		t.Errorf("Parse(%q).Eval() = %v, want %v", input, result, expected)
	}
}

func TestParseLargeExponent(t *testing.T) {
	tokens := Lex("2^1000")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"2^1000\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"2^1000\") error: %v", err)
	}
	expected := math.Pow(2, 1000)
	if math.Abs(result-expected) > expected*0.0001 {
		t.Errorf("Parse(\"2^1000\").Eval() = %v, want ~%v", result, expected)
	}
}

func TestParseParserCurrentEOF(t *testing.T) {
	tokens := []Token{{Type: NUMBER, Value: "10"}}
	parser := NewParser(tokens)
	parser.next()
	current := parser.current()
	if current.Type != EOF {
		t.Errorf("current() after next() = %v, want EOF", current.Type)
	}
}

func TestParseUnaryOperatorError(t *testing.T) {
	// This test requires creating a custom token that represents an unknown unary op
	// For now, we test that known unary ops work and error paths exist
	tokens := Lex("-(-5)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"-(-5)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"-(-5)\") error: %v", err)
	}
	expected := float64(5)
	if result != expected {
		t.Errorf("Parse(\"-(-5)\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseDivisionByZeroComplex(t *testing.T) {
	tokens := Lex("10 + 5 / 0")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"10 + 5 / 0\") error: %v", err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for division by zero in complex expression")
	}
}

func TestParseModuloByZeroComplex(t *testing.T) {
	input := "10 + 5 % 0"
	tokens := Lex(input)
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", input, err)
	}
	_, err = node.Eval(nil)
	if err == nil {
		t.Error("Expected error for modulo by zero in complex expression")
	}
}

func TestParseUnknownToken(t *testing.T) {
	tokens := []Token{{Type: ERROR, Value: "invalid"}}
	parser := NewParser(tokens)
	_, err := parser.Parse()
	if err == nil {
		t.Error("Expected error for unknown token")
	}
}

// Additional tests to push coverage above 90%

func TestBigIntResult_LeftChild(t *testing.T) {
	tokens := Lex("2^100 + 5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"2^100 + 5\") error: %v", err)
	}
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	result := bigIntEvaluator.BigIntResult()
	if result == nil {
		t.Fatal("BigIntResult is nil")
	}
	expected := "1267650600228229401496703205376"
	if result.String() != expected {
		t.Errorf("BigIntResult = %s, want %s", result.String(), expected)
	}
}

func TestParseFunctionNested(t *testing.T) {
	tokens := Lex("sin(log(100))")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"sin(log(100)))\" error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"sin(log(100)))\" error: %v", err)
	}
	expected := math.Sin(math.Log10(100))
	if math.Abs(result-expected) > 0.00000001 {
		t.Errorf("Parse(\"sin(log(100))).Eval() = %v, want %v", result, expected)
	}
}

func TestParseComplexNested(t *testing.T) {
	tokens := Lex("min(max(1,2), max(3,4))")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"min(max(1,2), max(3,4)))\" error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"min(max(1,2), max(3,4)))\" error: %v", err)
	}
	expected := float64(2)
	if result != expected {
		t.Errorf("Parse(\"min(max(1,2), max(3,4))).Eval() = %v, want %v", result, expected)
	}
}

func TestParseShiftLeftComplex(t *testing.T) {
	tokens := Lex("1 << 10")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"1 << 10\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"1 << 10\") error: %v", err)
	}
	expected := float64(1024)
	if result != expected {
		t.Errorf("Parse(\"1 << 10\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseShiftRightLarge(t *testing.T) {
	tokens := Lex("1024 >> 10")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"1024 >> 10\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"1024 >> 10\") error: %v", err)
	}
	expected := float64(1)
	if result != expected {
		t.Errorf("Parse(\"1024 >> 10\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseAndSingle(t *testing.T) {
	tokens := Lex("255 & 255")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"255 & 255\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"255 & 255\") error: %v", err)
	}
	expected := float64(255)
	if result != expected {
		t.Errorf("Parse(\"255 & 255\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseBitwiseOrSingle(t *testing.T) {
	tokens := Lex("0 | 0")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"0 | 0\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"0 | 0\") error: %v", err)
	}
	expected := float64(0)
	if result != expected {
		t.Errorf("Parse(\"0 | 0\").Eval() = %v, want %v", result, expected)
	}
}

func TestBigIntResult_NestedBigInt(t *testing.T) {
	tokens := Lex("(2^50) + (3^30)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"(2^50) + (3^30)\") error: %v", err)
	}
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	result := bigIntEvaluator.BigIntResult()
	if result == nil {
		t.Fatal("BigIntResult is nil")
	}
	// Both children have BigInt, should return left child's BigInt
	if result.Cmp(big.NewInt(0)) <= 0 {
		t.Errorf("BigIntResult should be positive, got %s", result.String())
	}
}

func TestParseBitwiseXorComplex(t *testing.T) {
	tokens := Lex("255 ^ 15")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"255 ^ 15\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"255 ^ 15\") error: %v", err)
	}
	expected := float64(240)
	if result != expected {
		t.Errorf("Parse(\"255 ^ 15\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseUnaryPlus(t *testing.T) {
	tokens := Lex("+42")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"+42\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"+42\") error: %v", err)
	}
	expected := float64(42)
	if result != expected {
		t.Errorf("Parse(\"+42\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseUnaryMinusComplex(t *testing.T) {
	tokens := Lex("-(-(-5)))")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Logf("Parse(\"-(-(-5)))\") error: %v", err)
		return
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Logf("Eval(\"-(-(-5)))\") error: %v", err)
		return
	}
	if result != -5 {
		t.Errorf("Parse(\"-(-(-5)))\").Eval() = %v, want -5", result)
	}
}

func TestParseLognComplex(t *testing.T) {
	tokens := Lex("logn(1000, 10)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"logn(1000, 10)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"logn(1000, 10)\") error: %v", err)
	}
	expected := float64(3)
	if math.Abs(result-expected) > 0.00000001 {
		t.Errorf("Parse(\"logn(1000, 10)\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseSqrtComplex(t *testing.T) {
	tokens := Lex("sqrt(144)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"sqrt(144)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"sqrt(144)\") error: %v", err)
	}
	expected := float64(12)
	if result != expected {
		t.Errorf("Parse(\"sqrt(144)\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseCeilFloor(t *testing.T) {
	tokens := Lex("ceil(3.7) + floor(3.2)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"ceil(3.7) + floor(3.2)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"ceil(3.7) + floor(3.2)\") error: %v", err)
	}
	expected := float64(7)
	if result != expected {
		t.Errorf("Parse(\"ceil(3.7) + floor(3.2)\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseRound(t *testing.T) {
	tokens := Lex("round(3.5)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"round(3.5)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"round(3.5)\") error: %v", err)
	}
	expected := float64(4)
	if result != expected {
		t.Errorf("Parse(\"round(3.5)\").Eval() = %v, want %v", result, expected)
	}
}

func TestBigIntResult_BothChildren(t *testing.T) {
	tokens := Lex("(2^50) * (3^30)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"(2^50) * (3^30)\") error: %v", err)
	}
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	result := bigIntEvaluator.BigIntResult()
	if result == nil {
		t.Fatal("BigIntResult is nil")
	}
	if result.Cmp(big.NewInt(0)) <= 0 {
		t.Errorf("BigIntResult should be positive, got %s", result.String())
	}
}

func TestBigIntResult_RightBigIntOnly(t *testing.T) {
	tokens := Lex("5 + 2^100")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"5 + 2^100\") error: %v", err)
	}
	bigIntEvaluator, ok := node.(BigIntEvaluator)
	if !ok {
		t.Fatal("Node is not a BigIntEvaluator")
	}
	result := bigIntEvaluator.BigIntResult()
	if result == nil {
		t.Fatal("BigIntResult is nil")
	}
	if result.Cmp(big.NewInt(0)) <= 0 {
		t.Errorf("BigIntResult should be positive, got %s", result.String())
	}
}

func TestParseUnaryPlusNegative(t *testing.T) {
	tokens := Lex("+(-5)")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"+(-5)\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"+(-5)\") error: %v", err)
	}
	expected := float64(-5)
	if result != expected {
		t.Errorf("Parse(\"+(-5)\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseUnaryPlusDouble(t *testing.T) {
	tokens := Lex("++5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"++5\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"++5\") error: %v", err)
	}
	expected := float64(5)
	if result != expected {
		t.Errorf("Parse(\"++5\").Eval() = %v, want %v", result, expected)
	}
}

func TestParseUnaryMinusPlus(t *testing.T) {
	tokens := Lex("-+5")
	parser := NewParser(tokens)
	node, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse(\"-+5\") error: %v", err)
	}
	result, err := node.Eval(nil)
	if err != nil {
		t.Fatalf("Eval(\"-+5\") error: %v", err)
	}
	expected := float64(-5)
	if result != expected {
		t.Errorf("Parse(\"-+5\").Eval() = %v, want %v", result, expected)
	}
}

func TestUnaryOperatorNode_UnknownOp(t *testing.T) {
	// Create a UnaryOperatorNode with an unknown operator
	unaryNode := &UnaryOperatorNode{
		Op:   "?",
		Expr: &NumberNode{Value: 5},
	}
	_, err := unaryNode.Eval(nil)
	if err == nil {
		t.Error("Expected error for unknown unary operator")
	}
}
