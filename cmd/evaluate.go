package cmd

import (
	"fmt"
	"math"
	"strconv"

	"github.com/audstanley/calc/lexer"
	"github.com/spf13/cobra"
)

var evaluateCmd = &cobra.Command{
	Use:   "eval [expression]",
	Short: "Evaluate a math expression",
	Long: `Evaluate a mathematical expression and print the result.

Supported operators: +, -, *, /, ^, %
Supported functions: sin, cos, tan, asin, acos, atan, log, ln, logn, sqrt, abs, pow, ceil, floor, round, min, max
Constants: pi, e
Variables: You can define variables using --var flag

Examples:
  calc eval "2 + 3 * 4"
  calc eval "sin(pi/2) + cos(pi)"
  calc eval "sin(90)" --dec
  calc eval "x + y" --var "x=5" --var "y=3"
  calc eval "log(100) + ln(e)"
  calc eval --bin "1010 ^ 100"
  calc eval --hex "FF ^ 0F"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		expression := args[0]

		vars := make(map[string]float64)

		varFlags := cmd.Flags().Lookup("var")
		if varFlags != nil && varFlags.Changed {
			varValues, _ := cmd.Flags().GetStringSlice("var")
			for _, v := range varValues {
				parts := splitVar(v)
				if len(parts) == 2 {
					val, err := strconv.ParseFloat(parts[1], 64)
					if err != nil {
						return fmt.Errorf("invalid variable value: %s", parts[1])
					}
					vars[parts[0]] = val
				}
			}
		}

		binMode, _ := cmd.Flags().GetBool("bin")
		hexMode, _ := cmd.Flags().GetBool("hex")
		decMode, _ := cmd.Flags().GetBool("dec")

		if binMode && hexMode {
			return fmt.Errorf("--bin and --hex are mutually exclusive")
		}

		var mode lexer.NumberMode
		if binMode {
			mode = lexer.BINARY
		} else if hexMode {
			mode = lexer.HEX
		} else {
			mode = lexer.BASE10
		}

		var trigMode lexer.TrigMode
		if decMode {
			trigMode = lexer.TRIG_DEGREES
		} else {
			trigMode = lexer.TRIG_RADIANS
		}

		lexerInstance := lexer.NewLexerWithMode(expression, mode)
		tokens := lexerInstance.Run()

		if len(tokens) == 0 || tokens[0].Type == lexer.ERROR {
			return fmt.Errorf("lexing error: %s", tokens[0].Value)
		}

		for _, tok := range tokens {
			if tok.Type == lexer.ERROR {
				return fmt.Errorf("lexing error at line %d, col %d: %s", tok.Line, tok.Col, tok.Value)
			}
		}

		p := lexer.NewParserWithModeAndTrig(tokens, mode, trigMode)
		ast, err := p.Parse()
		if err != nil {
			return fmt.Errorf("parsing error: %v", err)
		}

		result, err := ast.Eval(vars)
		if err != nil {
			return fmt.Errorf("evaluation error: %v", err)
		}

		var resultStr string
		if bigintEvaluator, ok := ast.(lexer.BigIntEvaluator); ok {
			if bigIntResult := bigintEvaluator.BigIntResult(); bigIntResult != nil {
				resultStr = bigIntResult.String()
			} else {
				rounded := math.Round(result*math.Pow(10, 8)) / math.Pow(10, 8)
				resultStr = formatNumber(rounded)
			}
		} else {
			rounded := math.Round(result*math.Pow(10, 8)) / math.Pow(10, 8)
			resultStr = formatNumber(rounded)
		}
		fmt.Println(resultStr)

		return nil
	},
}

func init() {
	evaluateCmd.Flags().StringSliceVarP(&varSlice, "var", "v", []string{}, "Define a variable (e.g., --var 'x=5')")
	evaluateCmd.Flags().Bool("bin", false, "Use binary mode for number parsing")
	evaluateCmd.Flags().Bool("hex", false, "Use hex mode for number parsing")
	evaluateCmd.Flags().Bool("dec", false, "Use degrees for trigonometric functions")
}

var varSlice []string

func splitVar(s string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return nil
}

func formatNumber(f float64) string {
	str := strconv.FormatFloat(f, 'f', -1, 64)

	if !containsDecimal(str) {
		return str
	}

	parts := splitByDecimal(str)

	decimalPart := parts[1]
	decimalPart = trimTrailingZeros(decimalPart)

	if len(decimalPart) == 0 {
		return parts[0]
	}

	return parts[0] + "." + decimalPart
}

func containsDecimal(s string) bool {
	for _, c := range s {
		if c == '.' {
			return true
		}
	}
	return false
}

func splitByDecimal(s string) []string {
	for i, c := range s {
		if c == '.' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s, ""}
}

func trimTrailingZeros(s string) string {
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	return s
}
