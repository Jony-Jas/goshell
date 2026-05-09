package utils

func ParseShellArgs(input string) []string {
	args := []string{}

	curr := ""
	inSingleQuote := false
	inDoubleQuote := false

	for _, ch := range input {

		switch ch {

		case '"':
			if inSingleQuote {
				curr += string(ch)
			} else {
				inDoubleQuote = !inDoubleQuote
			}

		case '\'':
			if !inDoubleQuote {
				inSingleQuote = !inSingleQuote
			} else {
				curr += string(ch)
			}

		case ' ':
			if inDoubleQuote || inSingleQuote {
				curr += string(ch)
			} else if curr != "" {
				args = append(args, curr)
				curr = ""
			}

		default:
			curr += string(ch)
		}
	}

	if curr != "" {
		args = append(args, curr)
	}

	return args
}