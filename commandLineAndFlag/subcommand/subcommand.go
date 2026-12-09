package subcommand

import (
	"fmt"
	"flag"
	"os"
)

func GoSubcommand(){
	fmt.Println("Go sub command is running..")
}

func SubcommandCaller(){
	fooCmd := flag.NewFlagSet("foo", flag.ExitOnError)
	fooEnable := fooCmd.Bool("enable", false, "It is boolean")
	fooName := fooCmd.String("name", "", "It is string")

    barCmd := flag.NewFlagSet("bar", flag.ExitOnError)
    barLevel := barCmd.Int("level", 0, "level")

	if len(os.Args) < 2{
		fmt.Println("Expected foo or bar")
		os.Exit(1)
	}

	switch os.Args[1]{
	case "foo":
		fooCmd.Parse(os.Args[2:])
		fmt.Println("Enable", *fooEnable)
		fmt.Println("Name", *fooName)
		fmt.Println("Args", flag.Args())
	case "bar":
		barCmd.Parse(os.Args[2:])
		fmt.Println("Level", *barLevel)
		fmt.Println("Args", flag.Args())
	default:
		fmt.Println("foo or bar expected")
		os.Exit(1)
	}
}