// Package cli provides shared code for writing command-line tools.
//
// It combines command-line argument parsing, reading configuration files
// and loading environment variables from .env files in a typical way, how
// command-line tools are initialised.
package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/prantlf/go-cargs"
	"github.com/prantlf/go-config"
	"github.com/prantlf/go-strutil"
)

// Env specifies which .env files should be loaded to environment variables.
type Env int

const (
	// EnvNone loads no .env file.
	EnvNone Env = 0
	// EnvLocal loads .env from the current directory.
	EnvLocal Env = 1
	// EnvUser loads .env from the home directory of the current user.
	EnvUser Env = 2
	// EnvBoth loads .env from the home directory of the current user first
	// and then from the current directory.
	EnvBoth Env = 3
)

// Cli configures initialisation of the command-line tool.
type Cli struct {
	cargs.Input
	// Usage instructions.
	Usage string
	// Short or long option for the configuration file.
	CfgOpt string
	// Short or long option to generate a default configuration file.
	CfgGenOpt string
	// Command argument to generate a default configuration file.
	CfgGenArg string
	// The file extension to generate the configuration file with, if not
	// specified by CfgGenOpt. Defaults to ".ini".
	CfgGenExt string
	// The default name of the configuration file.
	CfgFile string
	// If environment variables should be read from .env files.
	Env Env
}

// Initialize initialises the application and returns a structure initialised
// from the configuration file and command line and the rest of command-line
// arguments.
func Initialize[T any](cfg *Cli) (*T, []string, error) {
	opts := new(T)
	args, err := InitializeWithOpts(cfg, opts)
	if err != nil {
		return nil, nil, err
	}
	return opts, args, nil
}

// InitializeWithOpts initialises the application like Initialize, but updates
// the structure pre-initialised by the caller from the configuration file
// and command line and returns the rest of command-line arguments. Values
// set in opts serve as defaults, which can be overridden by the
// configuration file and command line.
func InitializeWithOpts[T any](cfg *Cli, opts *T) ([]string, error) {
	if cfg.Env&EnvUser != 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		if err := loadEnv(filepath.Join(home, ".env")); err != nil {
			return nil, err
		}
	}
	if cfg.Env&EnvLocal != 0 {
		if err := loadEnv(".env"); err != nil {
			return nil, err
		}
	}
	scanned, err := cargs.Scan(cfg.Usage, &cfg.Input)
	if err != nil {
		return nil, err
	}
	if cfg.CfgOpt != "" {
		configName, err := cargs.GetVal(scanned, cfg.CfgOpt, cfg.CfgFile)
		if err != nil {
			return nil, err
		}
		if strings.ContainsAny(configName, `/\`) {
			if err := config.ReadConfigTo(configName, opts); err != nil {
				return nil, err
			}
		} else {
			if configFile, ok := config.FindUserConfigFileAny(configName); ok {
				if err := config.ReadConfigTo(configFile, opts); err != nil {
					return nil, err
				}
			}
			if configFile, ok := config.FindConfigFileAny(".", configName, 10, false); ok {
				if err := config.ReadConfigTo(configFile, opts); err != nil {
					return nil, err
				}
			}
		}
	}
	if cfg.CfgGenOpt != "" {
		needsVal, err := cargs.NeedsVal(scanned, cfg.CfgGenOpt)
		if err != nil {
			return nil, err
		}
		var configName string
		if needsVal {
			if configName, err = cargs.GetVal(scanned, cfg.CfgGenOpt, ""); err != nil {
				return nil, err
			}
		} else {
			flag, err := cargs.GetFlag(scanned, cfg.CfgGenOpt)
			if err != nil {
				return nil, err
			}
			if flag {
				configName = cfg.CfgFile
			}
		}
		if configName != "" {
			if err := genCfg(cfg, opts, configName); err != nil {
				return nil, err
			}
		}
	}
	args, err := cargs.ParseScannedTo(scanned, &cfg.Input, opts)
	if err != nil {
		return nil, err
	}
	if cfg.CfgGenArg != "" && len(args) > 0 && args[0] == cfg.CfgGenArg {
		if err := genCfg(cfg, opts, cfg.CfgFile); err != nil {
			return nil, err
		}
	}
	return args, nil
}

// Run wraps an execution of a command-line tool. It initialises the
// application and calls body with a structure initialised from the
// configuration file and command line and the rest of command-line
// arguments. If an error occurs, it is printed to the standard error output
// and the process exits with the code 1.
func Run[T any](cfg *Cli, body func(*T, []string) error) {
	RunWithOpts(cfg, new(T), body)
}

// RunWithOpts wraps an execution of a command-line tool like Run, but uses
// the structure pre-initialised by the caller, which is updated from the
// configuration file and command line before it is passed to body.
func RunWithOpts[T any](cfg *Cli, opts *T, body func(*T, []string) error) {
	if err := runInt(cfg, opts, body); err != nil {
		fmt.Fprintln(os.Stderr, config.ErrorMsgFull(err))
		os.Exit(1)
	}
}

func runInt[T any](cfg *Cli, opts *T, body func(*T, []string) error) error {
	args, err := InitializeWithOpts(cfg, opts)
	if err != nil {
		return err
	}
	return body(opts, args)
}

// loadEnv sets environment variables from the file, overwriting the existing
// ones. A missing file is ignored.
func loadEnv(file string) error {
	if err := godotenv.Overload(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func genCfg[T any](cfg *Cli, opts *T, configName string) error {
	configFile := configName
	if !strutil.ContainsByteWithin(configName, '.', 1, -1) {
		ext := cfg.CfgGenExt
		if ext == "" {
			ext = ".ini"
		}
		configFile += ext
	}
	if err := config.WriteConfig(configFile, opts); err != nil {
		return err
	}
	fmt.Printf("configuration written to \"%s\"\n", configFile)
	os.Exit(0)
	return nil
}
