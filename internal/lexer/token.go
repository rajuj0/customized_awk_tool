package lexer

type TokenKind int

const (
TEOF TokenKind = iota
TLBrace // {
TRBrace // }
TComma  // ,
TSemi   // ;
TDollar // $
TNumber // 123, 1.5
TString // "..."
TIdent  // identifier
TPrint  // keyword: print
)

var tokenNames = [...]string{
"EOF", "{", "}", ",", ";", "$", "NUMBER", "STRING", "IDENT", "print",
}

func (k TokenKind) String() string { return tokenNames[k] }

type Token struct {
Kind  TokenKind
Value string // raw text for ident/number, decoded text for string
Pos   int    // byte offset in source (for error messages)
}
