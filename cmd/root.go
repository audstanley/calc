package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "calc",
	Short: "A math expression calculator with lexer/tokenizer",
	Long: `calc is a command-line tool for evaluating mathematical expressions.
It demonstrates Go lexer/tokenizer concepts by building a custom parser from scratch.

Supported features:
  - Basic arithmetic: +, -, *, /, ^, %
  - Trigonometric functions: sin, cos, tan, asin, acos, atan (radians or degrees with --dec)
  - Logarithmic functions: log (base-10), ln (natural), logn(x,y)
  - Utility functions: sqrt, abs, pow, ceil, floor, round, min, max
  - Constants: pi, e
  - Conversion functions: deg2rad, rad2deg
  - User-defined variables

Examples:
  calc eval "2 + 3 * 4"
  calc eval "sin(pi/2) + cos(pi)"
  calc eval --dec "sin(90)"
  calc eval "deg2rad(90)"
  calc tokenize "x + y * 2"
  calc vars`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(evaluateCmd)
	rootCmd.AddCommand(tokenizeCmd)
	rootCmd.AddCommand(varsCmd)
}
