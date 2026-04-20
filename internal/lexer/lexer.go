package lexer

import (
"fmt"
"strings"
)

type Lexer struct {
src string
pos int
}

func New(src string) *Lexer { return &Lexer{src: src} }

func (l *Lexer) skipWS() {
for l.pos < len(l.src) {
c := l.src[l.pos]
if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
l.pos++
continue
}
break
}
}

func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isAlpha(c byte) bool  { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isAlnum(c byte) bool  { return isAlpha(c) || isDigit(c) }

// Next returns the next token, or TEOF at end-of-input.
func (l *Lexer) Next() (Token, error) {
l.skipWS()
start := l.pos
if l.pos >= len(l.src) {
return Token{Kind: TEOF, Pos: start}, nil
}
c := l.src[l.pos]
switch c {
case '{':
l.pos++
return Token{Kind: TLBrace, Value: "{", Pos: start}, nil
case '}':
l.pos++
return Token{Kind: TRBrace, Value: "}", Pos: start}, nil
case ',':
l.pos++
return Token{Kind: TComma, Value: ",", Pos: start}, nil
case ';':
l.pos++
return Token{Kind: TSemi, Value: ";", Pos: start}, nil
case '$':
l.pos++
return Token{Kind: TDollar, Value: "$", Pos: start}, nil
case '"':
return l.readString(start)
}
if isDigit(c) {
return l.readNumber(start), nil
}
if isAlpha(c) {
return l.readIdent(start), nil
}
return Token{}, fmt.Errorf("unexpected character %q at pos %d", c, start)
}

func (l *Lexer) readString(start int) (Token, error) {
l.pos++ // consume opening "
var sb strings.Builder
for l.pos < len(l.src) {
c := l.src[l.pos]
if c == '"' {
l.pos++
return Token{Kind: TString, Value: sb.String(), Pos: start}, nil
}
if c == '\\' && l.pos+1 < len(l.src) {
l.pos++
switch l.src[l.pos] {
case 'n':
sb.WriteByte('\n')
case 't':
sb.WriteByte('\t')
case 'r':
sb.WriteByte('\r')
case '\\':
sb.WriteByte('\\')
case '"':
sb.WriteByte('"')
case '/':
sb.WriteByte('/')
default:
sb.WriteByte('\\')
sb.WriteByte(l.src[l.pos])
}
l.pos++
continue
}
sb.WriteByte(c)
l.pos++
}
return Token{}, fmt.Errorf("unterminated string literal at pos %d", start)
}

func (l *Lexer) readNumber(start int) Token {
for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
l.pos++
}
if l.pos < len(l.src) && l.src[l.pos] == '.' {
l.pos++
for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
l.pos++
}
}
return Token{Kind: TNumber, Value: l.src[start:l.pos], Pos: start}
}

func (l *Lexer) readIdent(start int) Token {
for l.pos < len(l.src) && isAlnum(l.src[l.pos]) {
l.pos++
}
word := l.src[start:l.pos]
kind := TIdent
if word == "print" {
kind = TPrint
}
return Token{Kind: kind, Value: word, Pos: start}
}
