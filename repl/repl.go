package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/ImperishableMe/Moneky/lexer"
	"github.com/ImperishableMe/Moneky/token"
)

const PROMT = ">> "

func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

	for {
		fmt.Fprintf(out, PROMT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}
		input := scanner.Text()
		l := lexer.New(input)

		for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
			fmt.Fprintf(out, "%+v\n", tok)
		}
	}
}
