package completion

import (
	"fmt"
	"io"
	"strings"
)

var completeRegistry = make(map[string]string)

func HandleComplete(stdout io.Writer, stderr io.Writer, args []string) error {
	pFlag := ""

	for i:=0;i<len(args);i++ {
		if strings.HasPrefix(args[i], "-") {
			switch args[i][1] {
			case 'p':
				pFlag = args[i+1]
				i++
			default:
				return fmt.Errorf(string(args[i][1])," arg not found")
			}
		}
	}

	if value, ok := completeRegistry[pFlag]; ok{
		fmt.Fprintf(stdout, "%s\n", value);
	} else {
		fmt.Fprintf(stdout, "complete: %s: no completion specification\n", pFlag);
	}

	return nil
}