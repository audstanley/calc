package lexer

import (
	"fmt"
	"strconv"
)

type ItemType int

const (
	EOF ItemType = iota
	NUMBER
	PLUS
	MINUS
	MULTIPLY
	DIVIDE
	POWER
	MODULO
	LPAREN
	RPAREN
	COMMA
	IDENT
	ERROR
	BITWISE_AND
	BITWISE_OR
	BITWISE_XOR
	SHIFT_LEFT
	SHIFT_RIGHT
)

func (t ItemType) String() string {
	switch t {
	case EOF:
		return "EOF"
	case NUMBER:
		return "NUMBER"
	case PLUS:
		return "PLUS"
	case MINUS:
		return "MINUS"
	case MULTIPLY:
		return "MULTIPLY"
	case DIVIDE:
		return "DIVIDE"
	case POWER:
		return "POWER"
	case MODULO:
		return "MODULO"
	case LPAREN:
		return "LPAREN"
	case RPAREN:
		return "RPAREN"
	case COMMA:
		return "COMMA"
	case IDENT:
		return "IDENT"
	case ERROR:
		return "ERROR"
	case BITWISE_AND:
		return "BITWISE_AND"
	case BITWISE_OR:
		return "BITWISE_OR"
	case BITWISE_XOR:
		return "BITWISE_XOR"
	case SHIFT_LEFT:
		return "SHIFT_LEFT"
	case SHIFT_RIGHT:
		return "SHIFT_RIGHT"
	default:
		return "UNKNOWN"
	}
}

func (m NumberMode) String() string {
	switch m {
	case BASE10:
		return "BASE10"
	case BINARY:
		return "BINARY"
	case HEX:
		return "HEX"
	default:
		return "UNKNOWN"
	}
}

type Token struct {
	Type  ItemType
	Value string
	Line  int
	Col   int
}

type stateFn func(*Lexer) stateFn

type Lexer struct {
	input              string
	pos                int
	start              int
	width              int
	line               int
	col                int
	tokens             []Token
	mode               NumberMode
	whitespaceConsumed bool
}

func NewLexer(input string) *Lexer {
	return NewLexerWithMode(input, BASE10)
}

func NewLexerWithMode(input string, mode NumberMode) *Lexer {
	return &Lexer{
		input:  input,
		mode:   mode,
		tokens: make([]Token, 0),
		line:   1,
		col:    1,
	}
}

func (l *Lexer) next() rune {
	if l.pos >= len(l.input) {
		l.width = 0
		return -1
	}

	r := rune(l.input[l.pos])
	l.width = 1
	l.pos++

	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}

	return r
}

func (l *Lexer) backup() {
	l.pos -= l.width
	if l.pos > 0 && l.input[l.pos-1] == '\n' {
		l.line--
	}
}

func (l *Lexer) peek() rune {
	r := l.next()
	l.backup()
	return r
}

func (l *Lexer) ignore() {
	l.start = l.pos
}

func (l *Lexer) emit(t ItemType) {
	l.tokens = append(l.tokens, Token{
		Type:  t,
		Value: l.input[l.start:l.pos],
		Line:  l.line,
		Col:   l.col,
	})
	l.start = l.pos
}

func (l *Lexer) errorf(format string, args ...interface{}) stateFn {
	l.tokens = append(l.tokens, Token{
		Type:  ERROR,
		Value: fmt.Sprintf(format, args...),
		Line:  l.line,
		Col:   l.col,
	})
	return nil
}

func (l *Lexer) Run() []Token {
	for fun := lexWhitespace; fun != nil; {
		fun = fun(l)
	}

	return l.tokens
}

func Lex(input string) []Token {
	lexer := NewLexer(input)
	return lexer.Run()
}

func LexWithMode(input string, mode NumberMode) []Token {
	lexer := NewLexerWithMode(input, mode)
	return lexer.Run()
}

func lexWhitespace(l *Lexer) stateFn {
	// Reset flag
	l.whitespaceConsumed = false

	// Skip whitespace
	for {
		r := l.peek()

		if r == ' ' || r == '\t' || r == '\r' {
			l.next()
			l.whitespaceConsumed = true
		} else if r == '\n' {
			l.next()
			l.whitespaceConsumed = true
		} else {
			break
		}
	}

	l.start = l.pos
	return lexToken
}

func lexToken(l *Lexer) stateFn {
	r := l.peek()

	switch {
	case r == -1:
		l.emit(EOF)
		return nil

	case r == '0':
		l.next() // advance past '0'
		next := l.peek()

		// Mode-specific prefix handling
		switch l.mode {
		case BASE10:
			// Standard base10: accept any prefix
			if next == 'b' || next == 'B' {
				return lexBinaryNumber
			}
			if next == 'x' || next == 'X' {
				return lexHexNumber
			}
			l.backup() // backup to '0'
			return lexNumber

		case BINARY:
			// In binary mode: 0b is valid, 0x is error
			if next == 'b' || next == 'B' {
				return lexBinaryNumber
			}
			if next == 'x' || next == 'X' {
				return l.errorf("hex prefix '0x' not valid in binary mode")
			}
			// Just '0' or '0' followed by non-prefix - treat as binary 0
			l.backup() // backup to '0'
			return lexNumber

		case HEX:
			// In hex mode: 0x is valid, 0b is error
			if next == 'x' || next == 'X' {
				return lexHexNumber
			}
			if next == 'b' || next == 'B' {
				return l.errorf("binary prefix '0b' not valid in hex mode")
			}
			// Just '0' or '0' followed by non-prefix - treat as hex 0
			l.backup() // backup to '0'
			return lexNumber

		default:
			// Unknown mode, fallback to base10
			l.backup() // backup to '0'
			return lexNumber
		}

	case isDigit(r):
		return lexNumber

	case l.mode == HEX && (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F'):
		return lexNumber

	case l.mode == BINARY && (r == '0' || r == '1'):
		return lexNumber

	case r == '+':
		l.next()
		l.emit(PLUS)
		return lexWhitespace

	case r == '-':
		l.next()
		l.emit(MINUS)
		return lexWhitespace

	case r == '*':
		l.next()
		l.emit(MULTIPLY)
		return lexWhitespace

	case r == '/':
		l.next()
		l.emit(DIVIDE)
		return lexWhitespace

	case r == '^':
		return lexPowerOrXor(l)

	case r == '%':
		l.next()
		l.emit(MODULO)
		return lexWhitespace

	case r == '(':
		l.next()
		l.emit(LPAREN)
		return lexWhitespace

	case r == ')':
		l.next()
		l.emit(RPAREN)
		return lexWhitespace

	case r == ',':
		l.next()
		l.emit(COMMA)
		return lexWhitespace

	case r == '&':
		l.next()
		l.emit(BITWISE_AND)
		return lexWhitespace

	case r == '|':
		l.next()
		l.emit(BITWISE_OR)
		return lexWhitespace

	case r == '<':
		l.next()
		next := l.peek()
		if next == '<' {
			l.next()
			l.emit(SHIFT_LEFT)
		} else {
			l.backup()
			l.emit(ERROR)
			return nil
		}
		return lexWhitespace

	case r == '>':
		l.next()
		next := l.peek()
		if next == '>' {
			l.next()
			l.emit(SHIFT_RIGHT)
		} else {
			l.backup()
			l.emit(ERROR)
			return nil
		}
		return lexWhitespace

	case isLetter(r) || r == '_':
		return lexIdentifier

	default:
		return l.errorf("unexpected character: %q", r)
	}
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isWhitespaceChar(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

func isValidBinaryDigit(r rune) bool {
	return r == '0' || r == '1'
}

func isValidHexDigit(r rune) bool {
	return isDigit(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func lexPowerOrXor(l *Lexer) stateFn {
	// Mode-specific behavior
	if l.mode == BASE10 {
		return lexPowerOrXorBase10(l)
	}
	// BINARY and HEX modes: always bitwise XOR
	return lexXor(l)
}

func lexXor(l *Lexer) stateFn {
	// We're currently AT the ^ character
	// Just emit BITWISE_XOR, no spacing check needed in bin/hex modes
	l.next() // consume ^
	l.emit(BITWISE_XOR)
	return lexWhitespace
}

func lexPowerOrXorBase10(l *Lexer) stateFn {
	// BASE10 mode: space-sensitive ^ operator
	// We're currently AT the ^ character

	// Use the whitespaceConsumed flag to determine if there was whitespace before ^
	hasSpaceBefore := l.whitespaceConsumed

	// Peek at character after ^ WITHOUT consuming it
	// Save current position
	currentPos := l.pos

	// Advance to peek at next character
	l.next()
	afterR := l.peek() // This peeks but also backs up
	// afterR is now the character after ^

	// Restore position to ^
	l.pos = currentPos

	hasSpaceAfter := isWhitespaceChar(afterR)

	l.start = l.pos - 1 // Token starts at ^

	if hasSpaceBefore && hasSpaceAfter {
		// " ^ " - bitwise XOR
		l.next() // consume ^
		l.tokens = append(l.tokens, Token{
			Type:  BITWISE_XOR,
			Value: "^",
			Line:  l.line,
			Col:   l.col,
		})
		l.start = l.pos
		return lexWhitespace
	} else if !hasSpaceBefore && !hasSpaceAfter {
		// No spaces - power
		l.next() // consume ^
		l.tokens = append(l.tokens, Token{
			Type:  POWER,
			Value: "^",
			Line:  l.line,
			Col:   l.col,
		})
		l.start = l.pos
		return lexWhitespace
	} else {
		// Mixed spacing - ERROR
		l.next() // consume ^
		return l.errorf("unexpected whitespace around '^': use '^' for power or ' ^ ' for bitwise XOR")
	}
}

func lexNumber(l *Lexer) stateFn {
	// Mode-specific number parsing
	switch l.mode {
	case BASE10:
		return lexNumberBase10(l)
	case BINARY:
		return lexNumberBinary(l)
	case HEX:
		return lexNumberHex(l)
	default:
		return lexNumberBase10(l)
	}
}

func lexNumberBase10(l *Lexer) stateFn {
	hasDecimal := false

	for {
		r := l.peek()

		if isDigit(r) {
			l.next()
		} else if r == '.' && !hasDecimal {
			l.next()
			hasDecimal = true
		} else {
			break
		}
	}

	l.emit(NUMBER)
	return lexWhitespace
}

func lexNumberBinary(l *Lexer) stateFn {
	// In binary mode, check for 0b/0B prefix or parse as binary
	if l.peek() == '0' {
		l.next() // consume '0'
		next := l.peek()
		if next == 'b' || next == 'B' {
			// Explicit binary prefix
			return lexBinaryNumber(l)
		} else if next == 'x' || next == 'X' {
			// Hex prefix in binary mode - ERROR
			return l.errorf("hex prefix '0x' not valid in binary mode")
		}
		// Just '0' followed by non-prefix char - treat as binary 0
		l.backup() // backup to '0'
	}

	// Parse binary digits (0 and 1 only)
	start := l.pos
	for {
		r := l.peek()
		if isValidBinaryDigit(r) {
			l.next()
		} else {
			break
		}
	}

	binaryStr := l.input[start:l.pos]
	if len(binaryStr) == 0 {
		return l.errorf("empty binary number")
	}

	value, err := strconv.ParseInt(binaryStr, 2, 64)
	if err != nil {
		return l.errorf("invalid binary number: %s", binaryStr)
	}

	l.tokens = append(l.tokens, Token{
		Type:  NUMBER,
		Value: strconv.FormatInt(value, 10),
		Line:  l.line,
		Col:   l.col,
	})
	l.start = l.pos
	return lexWhitespace
}

func lexNumberHex(l *Lexer) stateFn {
	// In hex mode, check for 0x/0X prefix or parse as hex
	if l.peek() == '0' {
		l.next() // consume '0'
		next := l.peek()
		if next == 'x' || next == 'X' {
			// Explicit hex prefix
			return lexHexNumber(l)
		} else if next == 'b' || next == 'B' {
			// Binary prefix in hex mode - ERROR
			return l.errorf("binary prefix '0b' not valid in hex mode")
		}
		// Just '0' followed by non-prefix char - treat as hex 0
		l.backup() // backup to '0'
	}

	// Parse hex digits
	start := l.pos
	for {
		r := l.peek()
		if isValidHexDigit(r) {
			l.next()
		} else {
			break
		}
	}

	hexStr := l.input[start:l.pos]
	if len(hexStr) == 0 {
		return l.errorf("empty hex number")
	}

	value, err := strconv.ParseInt(hexStr, 16, 64)
	if err != nil {
		return l.errorf("invalid hex number: %s", hexStr)
	}

	l.tokens = append(l.tokens, Token{
		Type:  NUMBER,
		Value: strconv.FormatInt(value, 10),
		Line:  l.line,
		Col:   l.col,
	})
	l.start = l.pos
	return lexWhitespace
}

func lexIdentifier(l *Lexer) stateFn {
	for {
		r := l.peek()

		if isLetter(r) || isDigit(r) || r == '_' {
			l.next()
		} else {
			break
		}
	}

	l.emit(IDENT)
	return lexWhitespace
}

func lexBinaryNumber(l *Lexer) stateFn {
	// '0' is already consumed by lexToken
	// consume 'b' or 'B'
	l.next()

	start := l.pos
	for {
		r := l.peek()
		if r == '0' || r == '1' {
			l.next()
		} else {
			break
		}
	}

	// Extract binary digits and convert to decimal
	binaryStr := l.input[start:l.pos]
	value, err := strconv.ParseInt(binaryStr, 2, 64)
	if err != nil {
		return l.errorf("invalid binary number: %s", binaryStr)
	}

	l.tokens = append(l.tokens, Token{
		Type:  NUMBER,
		Value: strconv.FormatInt(value, 10),
		Line:  l.line,
		Col:   l.col,
	})
	l.start = l.pos
	return lexWhitespace
}

func lexHexNumber(l *Lexer) stateFn {
	// '0' is already consumed by lexToken
	// consume 'x' or 'X'
	l.next()

	start := l.pos
	for {
		r := l.peek()
		if isDigit(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			l.next()
		} else {
			break
		}
	}

	// Extract hex digits and convert to decimal
	hexStr := l.input[start:l.pos]
	value, err := strconv.ParseInt(hexStr, 16, 64)
	if err != nil {
		return l.errorf("invalid hex number: %s", hexStr)
	}

	l.tokens = append(l.tokens, Token{
		Type:  NUMBER,
		Value: strconv.FormatInt(value, 10),
		Line:  l.line,
		Col:   l.col,
	})
	l.start = l.pos
	return lexWhitespace
}
