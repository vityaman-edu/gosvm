#!/usr/bin/env bash
set -euo pipefail

build_directory=$(mktemp -d)
trap 'rm -rf "$build_directory" internal/examples/*/test_functions_gosvm_test.go' EXIT

go build -o "$build_directory/gosvm" ./cmd/gosvm

run() {
  local dir="$1"
  local names
  names="$(paste -sd '|' - | tr -d '[:space:]')"

  "$build_directory/gosvm" \
    -function-re "^(${names})\$" \
    -ut-path auto \
    "$dir/test_functions.go"

  go test -count=1 -coverprofile="$build_directory/coverage.out" "./$dir/"
  go tool cover -func="$build_directory/coverage.out"
}

run internal/examples/hw1 << 'EOF'
  simpleIf
  ifElse
  nestedIf
  simpleLoop
  whileLoop
  nestedLoops
  switchExample
  multipleReturns
  withPanic
  factorial
  withGoto
  withDefer
  complexConditions
EOF

run internal/examples/hw2 << 'EOF'
  add
  max
  calculate
  isValid
  classify
  sum
  complexCondition
  polynomial
  modOperations
  compareAll
  divide
  bitwiseOps
  unaryOps
  ternary
  abs
  signFunction
  inRange
EOF

run internal/examples/hw3 << 'EOF'
  test1
  test2
  testArithmetic
  testUnary
  testComparisons
  testLogicalOps
  testWhileLoop
  testForLoop
  testInfiniteLoopBreak
  testLoopWithConcreteBoundAndSymbolicBranching
  testLoopWithSymbolicBoundAndSymbolicBranching
  testComplexConditions
  testNestedIf
  testBitwise
  testCombined
  testEdgeCases
  testMultipleReturns
  testSimpleSum
EOF

run internal/examples/hw3e << 'EOF'
  f
  g
  h
  k
EOF

run internal/examples/hw4e << 'EOF'
  testLocalVal
  testLocalPtr
  testLocalEsc
  testSomeoneInitValNil
  testSomeoneInitValImm
  testSomeoneInitPtrImm
  testNilDereference
  testPreserveMemoryOnReturn
  testAliasingInt
  testAliasingIntNew
  testAliasingIntNewC
  testAliasingList
  testAliasingListVal
  testAliasingListCycle
  testAliasingListShared
  testAliasingListInternal
  testAliasingListStored
  testAliasingParamInternal
EOF

run internal/examples/regression << 'EOF'
  testPhi
EOF
