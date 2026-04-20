package parser

import (
"fmt"
"strconv"

"ccawk/internal/ast"
"ccawk/internal/lexer"
)

type Parser struct {
l   *lexer.Lexer
cur lexer.Token
}

func New(src string) (*Parser, error) {
p := &Parser{l: lexer.New(src)}
if err := p.advance(); err != nil {
return nil, err
}
return p, nil
}

func (p *Parser) advance() error {
t, err := p.l.Next()
if err != nil {
return err
}
p.cur = t
return nil
}

func (p *Parser) expect(k lexer.TokenKind) error {
if p.cur.Kind != k {
return fmt.Errorf("expected %s, got %s (%q)", k, p.cur.Kind, p.cur.Value)
}
return p.advance()
}

// program := rule* EOF
func (p *Parser) Parse() (*ast.Program, error) {
prog := &ast.Program{}
for p.cur.Kind != lexer.TEOF {
r, err := p.parseRule()
if err != nil {
return nil, err
}
prog.Rules = append(prog.Rules, r)
}
return prog, nil
}

// rule := '{' stmt_list '}'
func (p *Parser) parseRule() (*ast.Rule, error) {
if err := p.expect(lexer.TLBrace); err != nil {
return nil, err
}
block, err := p.parseStmtList(lexer.TRBrace)
if err != nil {
return nil, err
}
if err := p.expect(lexer.TRBrace); err != nil {
return nil, err
}
return &ast.Rule{Action: block}, nil
}

func (p *Parser) parseStmtList(terminator lexer.TokenKind) (*ast.Block, error) {
b := &ast.Block{}
for p.cur.Kind == lexer.TSemi {
if err := p.advance(); err != nil {
return nil, err
}
}
for p.cur.Kind != terminator && p.cur.Kind != lexer.TEOF {
s, err := p.parseStmt()
if err != nil {
return nil, err
}
b.Stmts = append(b.Stmts, s)
for p.cur.Kind == lexer.TSemi {
if err := p.advance(); err != nil {
return nil, err
}
}
}
return b, nil
}

func (p *Parser) parseStmt() (ast.Stmt, error) {
if p.cur.Kind == lexer.TPrint {
return p.parsePrint()
}
return nil, fmt.Errorf("unexpected token %s (%q)", p.cur.Kind, p.cur.Value)
}

// print_stmt := 'print' [ expr ( ',' expr )* ]
func (p *Parser) parsePrint() (*ast.PrintStmt, error) {
if err := p.expect(lexer.TPrint); err != nil {
return nil, err
}
ps := &ast.PrintStmt{}
if p.cur.Kind == lexer.TRBrace || p.cur.Kind == lexer.TSemi || p.cur.Kind == lexer.TEOF {
return ps, nil
}
e, err := p.parseExpr()
if err != nil {
return nil, err
}
ps.Args = append(ps.Args, e)
for p.cur.Kind == lexer.TComma {
if err := p.advance(); err != nil {
return nil, err
}
e, err := p.parseExpr()
if err != nil {
return nil, err
}
ps.Args = append(ps.Args, e)
}
return ps, nil
}

// expr := '$' primary | primary
func (p *Parser) parseExpr() (ast.Expr, error) {
if p.cur.Kind == lexer.TDollar {
if err := p.advance(); err != nil {
return nil, err
}
idx, err := p.parsePrimary()
if err != nil {
return nil, err
}
return &ast.FieldExpr{Index: idx}, nil
}
return p.parsePrimary()
}

func (p *Parser) parsePrimary() (ast.Expr, error) {
switch p.cur.Kind {
case lexer.TNumber:
v, err := strconv.ParseFloat(p.cur.Value, 64)
if err != nil {
return nil, err
}
if err := p.advance(); err != nil {
return nil, err
}
return &ast.NumLit{Val: v}, nil
case lexer.TString:
s := p.cur.Value
if err := p.advance(); err != nil {
return nil, err
}
return &ast.StrLit{Val: s}, nil
case lexer.TIdent:
name := p.cur.Value
if err := p.advance(); err != nil {
return nil, err
}
return &ast.VarExpr{Name: name}, nil
}
return nil, fmt.Errorf("expected expression, got %s (%q)", p.cur.Kind, p.cur.Value)
}
