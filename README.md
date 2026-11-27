# ASCII Art Color

Generate ASCII art from text and color the whole output or selected occurrences of a substring.

The program is written in Go and uses the included `standard.txt` banner font.

## Requirements

- Go 1.26.1 or later

## Usage

Run the program with a color and some text:

```sh
go run . --color=cyan "Hello, world!"
```

To color only matching text, provide a substring before the full text:

```sh
go run . --color=orange Go "Go is great. Go is fun."
```

Substring matching is case-insensitive. If the substring is omitted, every character is colored. Use `\n` in the text argument to start a new line:

```sh
go run . --color=green "Hello\nworld"
```

## Supported colors

`black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, and `orange`.

## Build

```sh
go build -o ascii-art-color .
./ascii-art-color --color=blue "ASCII art"
```

The input supports printable ASCII characters (space through `~`).
