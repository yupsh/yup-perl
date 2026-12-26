package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
	}, []clitest.Case{
		{Args: []string{"-p", "s/a/X/", "one", "-"}, Stdin: stdin, Stdout: "b 2\nX 10\nX 10\nC 1\nb\nX\n"},
		{Args: []string{"-n", "print if /b/"}, Stdin: stdin, Stdout: "b\n"},
		{Args: []string{"-na", "print $F[0]", "two"}, Stdin: stdin, Stdout: "x\n"},
		{Args: []string{"print 1+1"}, Stdin: stdin, Stdout: "2\n"},
		{Stdin: stdin, Stderr: "missing operand", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
