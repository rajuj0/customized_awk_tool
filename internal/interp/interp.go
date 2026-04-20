package interp

import (
"bufio"
"fmt"
"io"
"strconv"
"strings"

"ccawk/internal/ast"
)

type Interpreter struct {
prog *ast.Program
out  io.Writer

// per-record state
fields []string // fields[0] is $0; fields[1..NF] are $1..$NF
nf     int
nr     int // current record number (Step 2)

// Step 1: hard-coded defaults; Step 2 makes FS configurable, Step 9 OFS/ORS.
ofs string
ors string
fs  string
}

func New(prog *ast.Program, out io.Writer) *Interpreter {
return &Interpreter{prog: prog, out: out, ofs: " ", ors: "\n", fs: " "}
}

// SetFS overrides the field separator (Step 2: -F flag).
func (in *Interpreter) SetFS(s string) { in.fs = s }

// Run reads records from r and applies every rule to every record.
func (in *Interpreter) Run(r io.Reader) error {
sc := bufio.NewScanner(r)
sc.Buffer(make([]byte, 64*1024), 1024*1024)
for sc.Scan() {
in.nr++
in.setRecord(sc.Text())
for _, rule := range in.prog.Rules {
if err := in.execBlock(rule.Action); err != nil {
return err
}
}
}
return sc.Err()
}

func (in *Interpreter) setRecord(line string) {
// awk-default FS " " means: trim leading/trailing whitespace, split on runs
// of whitespace. strings.Fields does exactly that.
var parts []string
if in.fs == " " {
parts = strings.Fields(line)
} else {
parts = strings.Split(line, in.fs)
}
in.fields = append(in.fields[:0], line)
in.fields = append(in.fields, parts...)
in.nf = len(parts)
}

func (in *Interpreter) execBlock(b *ast.Block) error {
for _, s := range b.Stmts {
if err := in.execStmt(s); err != nil {
return err
}
}
return nil
}

func (in *Interpreter) execStmt(s ast.Stmt) error {
switch v := s.(type) {
case *ast.PrintStmt:
return in.execPrint(v)
}
return fmt.Errorf("unhandled statement %T", s)
}

func (in *Interpreter) execPrint(p *ast.PrintStmt) error {
if len(p.Args) == 0 {
_, err := io.WriteString(in.out, in.getField(0)+in.ors)
return err
}
parts := make([]string, len(p.Args))
for i, a := range p.Args {
v, err := in.evalExpr(a)
if err != nil {
return err
}
parts[i] = toString(v)
}
_, err := io.WriteString(in.out, strings.Join(parts, in.ofs)+in.ors)
return err
}

// Step 1 uses plain interface{} for values. Step 4 will introduce a proper
// Value type that captures awk's num/string/numeric-string distinction.
func (in *Interpreter) evalExpr(e ast.Expr) (any, error) {
switch v := e.(type) {
case *ast.NumLit:
return v.Val, nil
case *ast.StrLit:
return v.Val, nil
case *ast.FieldExpr:
iv, err := in.evalExpr(v.Index)
if err != nil {
return nil, err
}
return in.getField(toInt(iv)), nil
case *ast.VarExpr:
switch v.Name {
case "NR":
return float64(in.nr), nil
case "NF":
return float64(in.nf), nil
case "FS":
return in.fs, nil
}
// Unknown variable: awk treats it as "" / 0 silently.
return "", nil
}
return nil, fmt.Errorf("unhandled expression %T", e)
}

func (in *Interpreter) getField(i int) string {
if i < 0 || i >= len(in.fields) {
return ""
}
return in.fields[i]
}

func toString(v any) string {
switch x := v.(type) {
case string:
return x
case float64:
// awk prints integer-valued numbers without decimals; otherwise uses OFMT
// (default %.6g). We'll honour OFMT in Step 9.
if x == float64(int64(x)) {
return strconv.FormatInt(int64(x), 10)
}
return strconv.FormatFloat(x, 'g', 6, 64)
}
return fmt.Sprint(v)
}

func toInt(v any) int {
switch x := v.(type) {
case float64:
return int(x)
case string:
f, _ := strconv.ParseFloat(x, 64)
return int(f)
}
return 0
}
