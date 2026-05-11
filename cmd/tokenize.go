package cmd

import (
	"fmt"

	"github.com/audstanley/calc/lexer"
	"github.com/spf13/cobra"
)

var tokenizeCmd = &cobra.Command{
	Use:   "tokenize [expression]",
	Short: "Tokenize a math expression",
	Long: `Display the tokens produced by the lexer for a given expression.

This shows how the lexer breaks down the expression into individual tokens
(NUMBER, OPERATORS, PARENTHESES, IDENTIFIERS, etc.).

Examples:
  calc tokenize "2 + 3 * 4"
  calc tokenize "sin(pi/2) + cos(pi)"
  calc tokenize "x + y * 2"
  calc tokenize --bin "1010 ^ 100"
  calc tokenize --hex "FF ^ 0F"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		expression := args[0]

		binMode, _ := cmd.Flags().GetBool("bin")
		hexMode, _ := cmd.Flags().GetBool("hex")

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

		lexerInstance := lexer.NewLexerWithMode(expression, mode)
		tokens := lexerInstance.Run()

		if len(tokens) == 0 {
			fmt.Println("No tokens produced")
			return nil
		}

		fmt.Printf("Expression: %s\n\n", expression)
		fmt.Println("Tokens:")
		fmt.Println("------------------------------------------------------------")
		fmt.Printf("%-8s %-15s %-8s %-8s\n", "TYPE", "VALUE", "LINE", "COL")
		fmt.Println("------------------------------------------------------------")

		for _, tok := range tokens {
			fmt.Printf("%-8s %-15s %-8d %-8d\n",
				tok.Type.String(),
				tok.Value,
				tok.Line,
				tok.Col)
		}
		fmt.Println("------------------------------------------------------------")

		return nil
	},
}

func init() {
	tokenizeCmd.Flags().Bool("bin", false, "Use binary mode for number parsing")
	tokenizeCmd.Flags().Bool("hex", false, "Use hex mode for number parsing")
}
