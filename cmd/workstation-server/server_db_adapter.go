package main

type sqlScanner interface {
	Scan(dest ...any) error
}
