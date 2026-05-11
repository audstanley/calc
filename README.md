# calc

A command-line calculator with custom lexer and parser.

## Install

```bash
go install github.com/audstanley/calc@latest
```

Or use make:
```bash
make install
```

## Usage

```bash
calc eval "2 + 3 * 4"
calc eval "2^128"
calc eval "sin(pi/2) + cos(pi)"
calc eval "x + y" --var "x=10" --var "y=5"
```

## License

MIT License
