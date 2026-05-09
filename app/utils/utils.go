package utils

func ParseShellArgs(input string) []string {
	var args []string
	var curr []rune

	inSingleQuote := false
	inDoubleQuote := false

	for i := 0; i < len(input); i++ {
		ch := rune(input[i])

		switch ch {

		case '\\':
			// Backslash is literal inside single quotes
			if inSingleQuote {
				curr = append(curr, ch)
				continue
			}

			// Escape next character if present
			if i+1 < len(input) {
				i++
				curr = append(curr, rune(input[i]))
			}

		case '\'':
			if inDoubleQuote {
				curr = append(curr, ch)
			} else {
				inSingleQuote = !inSingleQuote
			}

		case '"':
			if inSingleQuote {
				curr = append(curr, ch)
			} else {
				inDoubleQuote = !inDoubleQuote
			}

		case ' ':
			if inSingleQuote || inDoubleQuote {
				curr = append(curr, ch)
			} else if len(curr) > 0 {
				args = append(args, string(curr))
				curr = curr[:0]
			}

		default:
			curr = append(curr, ch)
		}
	}

	if len(curr) > 0 {
		args = append(args, string(curr))
	}

	return args
}