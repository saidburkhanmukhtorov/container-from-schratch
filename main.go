package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	runCmd := flag.NewFlagSet("run", flag.ExitOnError)

	switch os.Args[1] {
	case "run":
		runCmd.Parse(os.Args[2:])

		args := runCmd.Args()
		run(args)

	case "build":
		buildCmd := flag.NewFlagSet("build", flag.ExitOnError)

		path := buildCmd.String("path", "", "Path to the ContainerFile")
		tag := buildCmd.String("tag", "", "Name of the Container image")

		buildCmd.Parse(os.Args[2:])
		build(*tag, *path)
	case "child":
		runCmd.Parse(os.Args[2:])

		args := runCmd.Args()

		child(args)
	default:
		fmt.Printf("invalid subcommand %s\n", os.Args[1])
	}

}

func build(tag, path string) {
	fmt.Printf("Running with build tag: %s and %s\n", tag, path)
}

func run(args []string) {
	fmt.Printf("Running container with agrs: %v\n", args)

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS,
	}

	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}

func child(args []string) {
	fmt.Printf("Running from proc: %v\n", args)

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.set

	err := cmd.Run()
	if err != nil {
		panic(err)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
