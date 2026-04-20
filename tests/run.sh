#!/usr/bin/env bash
set -u
cd "$(dirname "$0")/.."
go build -o bin/ccawk ./cmd/ccawk || exit 1

pass=0; fail=0

check() {
    local desc="$1"; shift
    local ours ref
    ours=$(./bin/ccawk "$@" 2>&1); ours_rc=$?
    ref=$(awk            "$@" 2>&1); ref_rc=$?
    if [[ "$ours" == "$ref" && "$ours_rc" == "$ref_rc" ]]; then
        printf "  OK   %s\n" "$desc"; pass=$((pass+1))
    else
        printf "  FAIL %s\n" "$desc"; fail=$((fail+1))
        diff <(printf '%s\n' "$ref") <(printf '%s\n' "$ours") | sed 's/^/       /'
    fi
}

check_stdin() {
    local desc="$1"; local input="$2"; shift 2
    local ours ref
    ours=$(printf '%b' "$input" | ./bin/ccawk "$@" 2>&1)
    ref=$(printf  '%b' "$input" | awk            "$@" 2>&1)
    if [[ "$ours" == "$ref" ]]; then
        printf "  OK   %s\n" "$desc"; pass=$((pass+1))
    else
        printf "  FAIL %s\n" "$desc"; fail=$((fail+1))
        diff <(printf '%s\n' "$ref") <(printf '%s\n' "$ours") | sed 's/^/       /'
    fi
}

echo "== Step 1 =="
check "bare print"           '{ print }'        tests/test.txt
check "print \$0"            '{ print $0 }'     tests/test.txt
check "print \$1"            '{ print $1 }'     tests/test.txt
check "print \$1, \$3"       '{ print $1, $3 }' tests/test.txt
check_stdin "stdin"  'hello\nworld\n'  '{ print $0 }'

echo
echo "== Step 2 =="
check "-F: names"            -F:  '{ print $1 }'   tests/test2.txt
check "NR, \$1"              '{ print NR, $1 }'    tests/test.txt
check "NF"                   '{ print NF }'        tests/test.txt

echo
echo "Passed: $pass   Failed: $fail"
[[ $fail -eq 0 ]]
