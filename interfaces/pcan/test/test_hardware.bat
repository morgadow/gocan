@echo off & setlocal

go test -tags hardware -count=1 -v .
