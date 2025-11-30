#!/usr/bin/bash

cp -r template "day$1"
cd "day$1" || exit 1
mv day99.go day"$1".go
sed -i "s/day99/day$1/g" "day$1".go
sed -i "s/day99/day$1/g" go.mod

go mod tidy
cd ..

echo "replace github.com/griffdawg123/aoc2023/day$1 => ./day$1" >> go.mod
go mod tidy
