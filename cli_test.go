package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/prantlf/go-cargs"
)

type Opts struct {
	Config string `json:"-"`
	Answer int    `json:"answer"`
}

const outdir = "testout"

func TestInitialize(t *testing.T) {
	cfg := &Cli{
		Input:  cargsInput([]string{}),
		Usage:  "-c|--config <name> file name or path of the config file",
		CfgOpt: "c",
	}
	opts, args, err := Initialize[Opts](cfg)
	if err != nil {
		t.Fatal(err)
	}
	if opts == nil {
		t.Fatal("expected options")
	}
	if len(args) != 0 {
		t.Errorf("expected no arguments, got %v", args)
	}
}

func TestInitializeConfigPath(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.json")
	if err := os.WriteFile(file, []byte(`{"answer":42}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &Cli{
		Input:  cargsInput([]string{"-c", file}),
		Usage:  "-c|--config <name> file name or path of the config file",
		CfgOpt: "c",
	}
	opts, _, err := Initialize[Opts](cfg)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Answer != 42 {
		t.Errorf("expected 42, got %d", opts.Answer)
	}
}

func TestInitializeEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".env", []byte("GO_CLI_TEST_VAR=local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GO_CLI_TEST_VAR", "original")
	cfg := &Cli{
		Input: cargsInput([]string{}),
		Env:   EnvLocal,
	}
	if _, _, err := Initialize[Opts](cfg); err != nil {
		t.Fatal(err)
	}
	if val := os.Getenv("GO_CLI_TEST_VAR"); val != "local" {
		t.Errorf(`expected "local", got "%s"`, val)
	}
}

func TestInitializeMissingEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := &Cli{
		Input: cargsInput([]string{}),
		Env:   EnvLocal,
	}
	if _, _, err := Initialize[Opts](cfg); err != nil {
		t.Fatal(err)
	}
}

func TestRun(t *testing.T) {
	cfg := &Cli{
		Input: cargsInput([]string{}),
	}
	called := false
	Run(cfg, func(opts *Opts, args []string) error {
		if len(args) != 0 {
			t.Errorf("expected no arguments, got %v", args)
		}
		called = true
		return nil
	})
	if !called {
		t.Error("body was not called")
	}
}

func TestInitializeWithOpts(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.json")
	if err := os.WriteFile(file, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &Cli{
		Input:  cargsInput([]string{"-c", file}),
		Usage:  "-c|--config <name> file name or path of the config file",
		CfgOpt: "c",
	}
	opts := &Opts{Answer: 42}
	args, err := InitializeWithOpts(cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Answer != 42 {
		t.Errorf("expected 42, got %d", opts.Answer)
	}
	if opts.Config != file {
		t.Errorf(`expected "%s", got "%s"`, file, opts.Config)
	}
	if len(args) != 0 {
		t.Errorf("expected no arguments, got %v", args)
	}
}

func TestRunWithOpts(t *testing.T) {
	cfg := &Cli{
		Input: cargsInput([]string{}),
	}
	initial := &Opts{Answer: 42}
	called := false
	RunWithOpts(cfg, initial, func(opts *Opts, args []string) error {
		if opts != initial {
			t.Error("expected the pre-initialised options")
		}
		if opts.Answer != 42 {
			t.Errorf("expected 42, got %d", opts.Answer)
		}
		called = true
		return nil
	})
	if !called {
		t.Error("body was not called")
	}
}

func TestWriteArg(t *testing.T) {
	testWrite(t, "TestWriteArg", "config-arg.ini", func(file string) *Cli {
		return &Cli{
			Input:     cargsInput([]string{"init"}),
			CfgGenArg: "init",
			CfgFile:   file,
		}
	})
}

func TestWriteFlag(t *testing.T) {
	testWrite(t, "TestWriteFlag", "config-flag.json", func(file string) *Cli {
		return &Cli{
			Input:     cargsInput([]string{"-i"}),
			Usage:     "-i|--init",
			CfgGenOpt: "init",
			CfgFile:   file,
		}
	})
}

func TestWriteFlagExt(t *testing.T) {
	testWrite(t, "TestWriteFlagExt", "config-ext.json", func(file string) *Cli {
		return &Cli{
			Input:     cargsInput([]string{"-i"}),
			Usage:     "-i|--init",
			CfgGenOpt: "init",
			CfgGenExt: ".json",
			CfgFile:   file[:len(file)-len(".json")],
		}
	})
}

func TestWriteVal(t *testing.T) {
	testWrite(t, "TestWriteVal", "config-val.json", func(file string) *Cli {
		return &Cli{
			Input:     cargsInput([]string{"-i", file}),
			Usage:     "-i|--init <file>",
			CfgGenOpt: "init",
		}
	})
}

func cargsInput(args []string) cargs.Input {
	return cargs.Input{Args: args, OptionsAnywhere: true}
}

// testWrite runs the test in a child process, because writing the config
// file exits the process.
func testWrite(t *testing.T, name string, base string, cfg func(file string) *Cli) {
	t.Helper()
	file := filepath.Join(outdir, base)
	if os.Getenv("CLI_TEST_EXIT") == "1" {
		_, _, _ = Initialize[Opts](cfg(file))
		t.Fatal("expected the process to exit")
	}
	if err := os.MkdirAll(outdir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(file)
	cmd := exec.Command(os.Args[0], "-test.run=^"+name+"$")
	cmd.Env = append(os.Environ(), "CLI_TEST_EXIT=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("expected exit code 0, got %v", err)
	}
	if expected := "configuration written to \"" + file + "\"\n"; string(out) != expected {
		t.Errorf(`expected "%s", got "%s"`, expected, out)
	}
	if _, err := os.Stat(file); err != nil {
		t.Error(err)
	}
}
