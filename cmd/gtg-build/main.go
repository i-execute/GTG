package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const garbleVersion = "v0.18.0"

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gtg-build: "+format+"\n", args...)
	os.Exit(1)
}

func ensureGarble() string {
	if path, err := exec.LookPath("garble"); err == nil {
		return path
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = os.TempDir()
	}
	binDir := filepath.Join(cacheDir, "gtg-build", "bin")
	bin := filepath.Join(binDir, "garble")
	if _, err := os.Stat(bin); err == nil {
		return bin
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		fatalf("create %s: %v", binDir, err)
	}
	fmt.Fprintf(os.Stderr, "gtg-build: installing mvdan.cc/garble@%s\n", garbleVersion)
	install := exec.Command("go", "install", "mvdan.cc/garble@"+garbleVersion)
	install.Env = append(os.Environ(), "GOBIN="+binDir, "GOTOOLCHAIN=local")
	install.Stdout = os.Stdout
	install.Stderr = os.Stderr
	if err := install.Run(); err != nil {
		fatalf("install garble: %v", err)
	}
	return bin
}

func localToolchainOK() {
	out, err := exec.Command("go", "version").CombinedOutput()
	if err != nil {
		fatalf("go version: %v", err)
	}
	fields := strings.Fields(string(out))
	if len(fields) < 3 {
		fatalf("unexpected go version output: %s", out)
	}
	localVersion := strings.TrimPrefix(fields[2], "go")
	list := exec.Command("go", "list", "-m", "-f", "{{.GoVersion}}")
	modBytes, err := list.Output()
	if err == nil {
		required := strings.TrimSpace(string(modBytes))
		if required != "" && compareVersions(localVersion, required) < 0 {
			fatalf("local toolchain go%s is older than go.mod requires (go%s); install a matching SDK and re-run", localVersion, required)
		}
	}
}

func compareVersions(a, b string) int {
	parse := func(v string) []int {
		v = strings.TrimSuffix(v, "rc1")
		parts := strings.Split(v, ".")
		out := make([]int, 0, 3)
		for _, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil {
				break
			}
			out = append(out, n)
		}
		return out
	}
	av, bv := parse(a), parse(b)
	for i := 0; i < 3; i++ {
		x, y := 0, 0
		if i < len(av) {
			x = av[i]
		}
		if i < len(bv) {
			y = bv[i]
		}
		if x != y {
			return x - y
		}
	}
	return 0
}

func runBuild(args []string) {
	out := ""
	osTarget := ""
	garbleSeed := ""
	tiny := false
	noVerify := false
	var pkgs []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-o" && i+1 < len(args):
			out = args[i+1]
			i++
		case args[i] == "-os" && i+1 < len(args):
			osTarget = args[i+1]
			i++
		case strings.HasPrefix(args[i], "-seed="):
			garbleSeed = strings.TrimPrefix(args[i], "-seed=")
		case args[i] == "-tiny":
			tiny = true
		case args[i] == "-no-verify":
			noVerify = true
		case args[i] == "-verify":
			noVerify = false
		case strings.HasPrefix(args[i], "-"):
			fatalf("unknown flag %s", args[i])
		default:
			pkgs = append(pkgs, args[i])
		}
	}
	if len(pkgs) == 0 {
		pkgs = []string{"."}
	}
	if out == "" {
		base := strings.ReplaceAll(filepath.Base(pkgs[0]), string(filepath.Separator), "-")
		if base == "." || base == "" {
			base = "app"
		}
		out = base + ".hardened"
	}
	localToolchainOK()
	garble := ensureGarble()
	seed := "random"
	if garbleSeed != "" {
		seed = garbleSeed
	}
	command := []string{"-literals", "-seed=" + seed, "build", "-trimpath", "-ldflags=-s -w"}
	if tiny {
		command = append(command, "-tiny")
	}
	command = append(command, "-o", out)
	command = append(command, pkgs...)
	build := exec.Command(garble, command...)
	build.Env = append(os.Environ(), "GOTOOLCHAIN=local", defaultEnv("CGO_ENABLED", "0"))
	if osTarget != "" {
		build.Env = append(build.Env, "GOOS="+osTarget)
	}
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fatalf("garble build: %v", err)
	}
	if !noVerify {
		if code := runVerify(out, true); code != 0 {
			os.Exit(code)
		}
	}
}

func defaultEnv(key, value string) string {
	if current := os.Getenv(key); current != "" {
		return key + "=" + current
	}
	return key + "=" + value
}

func runMatrix(args []string) {
	if len(args) < 1 {
		fatalf("usage: gtg-build matrix <pkg>")
	}
	pkg := args[0]
	base := filepath.Base(pkg)
	if base == "." || base == "" {
		base = "gtg-live"
	}
	outDir := filepath.Join("dist-matrix", base)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatalf("mkdir: %v", err)
	}
	profiles := []struct {
		name string
		args []string
	}{
		{"plain", []string{"build", "-o", filepath.Join(outDir, base+".plain"), pkg}},
		{"stripped", []string{"build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(outDir, base+".stripped"), pkg}},
		{"garble", []string{"-literals", "-seed=random", "build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(outDir, base+".garble"), pkg}},
		{"tiny", []string{"-literals", "-seed=random", "-tiny", "build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(outDir, base+".tiny"), pkg}},
	}
	garble := ensureGarble()
	for _, profile := range profiles {
		fmt.Printf("matrix build: %s\n", profile.name)
		var command *exec.Cmd
		if profile.name == "plain" || profile.name == "stripped" {
			command = exec.Command("go", profile.args...)
			command.Env = append(os.Environ(), "GOTOOLCHAIN=local")
		} else {
			command = exec.Command(garble, profile.args...)
			command.Env = append(os.Environ(), "GOTOOLCHAIN=local")
		}
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			fatalf("matrix %s: %v", profile.name, err)
		}
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		fatalf("read %s: %v", outDir, err)
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		fmt.Printf("matrix size: %s %d bytes\n", entry.Name(), info.Size())
	}
}

func main() {
	args := os.Args[1:]
	mode := "build"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "build", "verify", "matrix":
			mode = args[0]
			args = args[1:]
		}
	}
	switch mode {
	case "verify":
		if len(args) < 1 {
			fatalf("usage: gtg-build verify <binary>")
		}
		hardened := false
		path := args[0]
		if path == "-hardened" && len(args) > 1 {
			hardened = true
			path = args[1]
		}
		os.Exit(runVerify(path, hardened))
	case "matrix":
		runMatrix(args)
	default:
		runBuild(args)
	}
}
