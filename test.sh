#!/bin/bash

go build -o gojp main.go || exit 1

assert() {
    expected="$1"
    input="$2"

    actual=$(./gojp "$input" 2>&1)

    if [ "$actual" = "$expected" ]; then
        echo "$input => $actual"
    else
        echo "$input => expected $expected, but got $actual"
        exit 1
    fi
}

assert 'OK' '123'
assert 'OK' '-123'
assert 'OK' '0'
assert 'OK' '-0'
assert 'OK' '{'
assert 'OK' '{ 123'

assert 'leading zero at position 0' '012'
assert 'leading zero at position 1' '-01'
assert 'expected digit at position 1' '-'

echo OK
