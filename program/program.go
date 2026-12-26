// Package program describes the program yup-perl, which runs a Perl script.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-perl"
)

const synopsis = `perl [OPTION]... SCRIPT [FILE]...

Run SCRIPT with the FILEs as its standard input, as perl -e does.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "perl",
		Summary:  "perl command wrapper for yupsh",
		Synopsis: synopsis,
		Build:    build,
		Least:    1,
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("loop", "n", "assume loop around SCRIPT", command.PerlLoop),
			cli.Bool("print", "p", "assume loop like -n but print line also", command.PerlPrint),
			cli.Bool("autosplit", "a", "autosplit mode with -n or -p", command.PerlAutoSplit),
		},
	}
}

// build runs the script with the files after it.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	script := command.PerlScript(inv.Operands[0])
	inv.Operands = inv.Operands[1:]
	return inv.Input(), command.Perl(script, inv.Options...), nil
}
