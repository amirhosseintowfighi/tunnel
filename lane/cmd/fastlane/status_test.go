package main

import "testing"

func TestOneLine(t *testing.T) {
	if got := oneLine("a\nb   c", 10); got != "a b c" {
		t.Error(got)
	}
	if got := oneLine("تست تست تست", 5); got != "تست …" {
		t.Error(got)
	}
}
