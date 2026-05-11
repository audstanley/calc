package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var varsCmd = &cobra.Command{
	Use:   "vars",
	Short: "Show supported variables and functions",
	Long: `Display all supported variables, constants, and functions.

Constants:
  pi      - Pi (3.14159...)
  e       - Euler's number (2.71828...)

Variables:
  You can define custom variables using the --var flag
  Example: calc eval "x + y" --var "x=5" --var "y=3"

Functions:
  Trigonometric (radians):
    sin(x)     - Sine
    cos(x)     - Cosine
    tan(x)     - Tangent
    asin(x)    - Arc sine
    acos(x)    - Arc cosine
    atan(x)    - Arc tangent

  Logarithmic:
    log(x)     - Logarithm base 10
    ln(x)      - Natural logarithm (base e)
    logn(x,y)  - Logarithm base y of x

  Utility:
    sqrt(x)    - Square root
    abs(x)     - Absolute value
    pow(x,y)   - x raised to power y
    ceil(x)    - Ceiling (round up)
    floor(x)   - Floor (round down)
    round(x)   - Round to nearest integer
    min(x,...) - Minimum value
    max(x,...) - Maximum value

Examples:
  calc eval "sin(pi/2)"
  calc eval "log(1000) + ln(e)"
  calc eval "sqrt(16) + abs(-5)"`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(`=== Supported Constants ===
  pi      - Pi (3.1415926535...)
  e       - Euler's number (2.718281828...)

=== Supported Variables ===
  Define using --var flag: calc eval "x + y" --var "x=5" --var "y=3"

=== Supported Functions ===

Trigonometric (all in radians):
  sin(x)     - Sine
  cos(x)     - Cosine
  tan(x)     - Tangent
  asin(x)    - Arc sine
  acos(x)    - Arc cosine
  atan(x)    - Arc tangent

Logarithmic:
  log(x)     - Logarithm base 10
  ln(x)      - Natural logarithm (base e)
  logn(x,y)  - Logarithm base y of x

Utility:
  sqrt(x)    - Square root
  abs(x)     - Absolute value
  pow(x,y)   - x raised to power y
  ceil(x)    - Ceiling (round up)
  floor(x)   - Floor (round down)
  round(x)   - Round to nearest integer
  min(x,...) - Minimum of values
  max(x,...) - Maximum of values

=== Examples ===
  calc eval "sin(pi/2)"
  calc eval "log(1000) + ln(e)"
  calc eval "sqrt(16) + abs(-5)"
calc eval "x + y * 2" --var "x=10" --var "y=5"`)
	},
}
