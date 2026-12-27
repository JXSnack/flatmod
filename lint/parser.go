package lint

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type CommentType int

const (
	CommentSingle = iota
	CommentMulti
)

type JavaParser struct {
	Scanner     *bufio.Scanner
	InComment   bool
	CommentType CommentType

	Package string
	Imports []string

	Err error
}

func NewJavaParser(r io.Reader) *JavaParser {
	return &JavaParser{
		Scanner:     bufio.NewScanner(r),
		InComment:   false,
		CommentType: 0,

		Package: "",
		Imports: make([]string, 0),
	}
}

// Advance advances the lint parser. Returns false if an error happened or the file is done scanning.
func (p *JavaParser) Advance() bool {
	scanOk := p.Scanner.Scan()
	if !scanOk {
		p.Err = p.Scanner.Err()
		return false
	}

	buf := ""

	for _, char := range p.Scanner.Text() {
		buf += string(char)
		if strings.TrimSpace(buf) == "" {
			buf = ""
		}

		fmt.Println(buf)
		// check if in comment
		buf = p.updateCommentStatus(buf)
		if p.InComment {
			continue
		}

		// if we're in a statement
		if strings.HasSuffix(buf, ";") {
			buf = strings.TrimSuffix(buf, ";")

			// if package was identified
			if p.Package == "" {
				p.Package, p.Err = p.parsePackage(buf)
				if p.Err != nil {
					return false
				}
			} else {
				imp, wasAnImport := p.parseImportClass(buf)
				if !wasAnImport {
					return false
				}

				p.Imports = append(p.Imports, imp)
			}
		}
	}

	return true
}

func (p *JavaParser) updateCommentStatus(buf string) string {
	if buf == "" {
		return buf
	}

	if p.InComment {
		switch p.CommentType {
		case CommentSingle:
			p.InComment = strings.Contains(buf, "//")
		case CommentMulti:
			p.InComment = !strings.HasSuffix(buf, "*/")
			if !p.InComment {
				buf = ""
			}
		}
	} else {
		if strings.HasSuffix(buf, "//") {
			p.InComment = true
			p.CommentType = CommentSingle
		} else if strings.HasSuffix(buf, "/*") {
			p.InComment = true
			p.CommentType = CommentMulti
		}
	}

	return buf
}
