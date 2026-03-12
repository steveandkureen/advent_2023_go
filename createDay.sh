#!/usr/bin/env bash

# Usage: ./newday.sh 1

if [ -z "$1" ]; then
    echo "Usage: $0 <day_number>"
    exit 1
fi

DAY=$1

mkdir -p days
mkdir -p data

GOFILE="days/day${DAY}.go"
EXAMPLE="data/day${DAY}_example.txt"
FINAL="data/day${DAY}_final.txt"

if [ -f "$GOFILE" ]; then
    echo "$GOFILE already exists"
    exit 1
fi

cat <<EOF > "$GOFILE"
package days

import "fmt"

var results${DAY} []string

func ExecuteDay${DAY}(data string, isTest bool, isStep2 bool) {
    lines := data

    // TODO: implement solution
    fmt.Println("Executing Day ${DAY}", isTest)

    _ = lines
}

func GetResults${DAY}() string {
    // TODO: return final result
    return ""
}
EOF

touch "$EXAMPLE"
touch "$FINAL"

echo "Created:"
echo "  $GOFILE"
echo "  $EXAMPLE"
echo "  $FINAL"