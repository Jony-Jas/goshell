package utils

func ParseShellArgs(input string) []string {
	args := []string{}

	curr := ""
	inQuote := false

	for _, ch := range input {

		switch ch {

		case '\'':
			inQuote = !inQuote

		case ' ':
			if inQuote {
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