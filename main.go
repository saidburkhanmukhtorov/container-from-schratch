package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/google/uuid"
)

type limits struct {
	Limits []limit
}

type limit struct {
	name  string
	path  string
	param string
	value []byte
}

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

	must(cmd.Run())
}

func child(args []string) {
	fmt.Printf("Running from proc: %v\n", args)

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	must(syscall.Sethostname([]byte(uuid.NewString())))

	must(syscall.Chroot("/home/saidburxon/ubuntufs/"))

	must(syscall.Chdir("/"))

	must(syscall.Mount("proc", "proc", "proc", 0, ""))
	must(syscall.Mount("thing", "mytemp", "tmpfs", 0, ""))

	must(cmd.Run())

	must(syscall.Unmount("proc", 0))
	must(syscall.Unmount("thing", 0))
}

func cg() {
	cgroups := "/sys/fs/cgroup/"
	pids := filepath.Join(cgroups, "pids")
	os.MkdirAll(filepath.Join(pids, "saidburxon"), 0755)
	must(ioutil.WriteFile(filepath.Join(pids, "saidburxon/pids.max"), []byte("20"), 0700))
	must(ioutil.WriteFile(filepath.Join(pids, "saidburxon/notify_on_release"), []byte("1"), 0700))
	must(ioutil.WriteFile(filepath.Join(pids, "saidburxon/cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0700))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
