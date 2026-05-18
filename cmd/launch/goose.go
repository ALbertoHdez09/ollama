package launch

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/ollama/ollama/envconfig"
)

// gooseAppPath is the macOS application bundle path for the Goose desktop app.
// Overridable in tests.
var gooseAppPath = "/Applications/Goose.app"

// gooseGOOS allows tests to override the detected operating system.
var gooseGOOS = runtime.GOOS

// gooseStatFn allows tests to override how the Goose.app bundle is detected.
var gooseStatFn = os.Stat

// Goose implements Runner for the Goose coding agent integration.
//
// Goose ships with a built-in `ollama` provider, so this launcher just sets
// the standard GOOSE_PROVIDER / GOOSE_MODEL / OLLAMA_HOST env vars and
// launches either the Goose.app desktop bundle (on macOS, when present) or
// falls back to the `goose` CLI in `session` mode.
type Goose struct{}

func (g *Goose) String() string { return "Goose" }

// envVars returns the environment variables that configure Goose to use
// the local Ollama server as its model provider.
func (g *Goose) envVars(model string) []string {
	env := []string{
		"GOOSE_PROVIDER=ollama",
		"OLLAMA_HOST=" + envconfig.Host().String(),
	}
	if model != "" {
		env = append(env, "GOOSE_MODEL="+model)
	}
	return env
}

// desktopAppAvailable reports whether the Goose desktop app bundle exists
// on macOS. It returns false on every other platform.
func (g *Goose) desktopAppAvailable() bool {
	if gooseGOOS != "darwin" {
		return false
	}
	_, err := gooseStatFn(gooseAppPath)
	return err == nil
}

// runDesktopApp launches the macOS Goose.app bundle with the provider env
// vars baked into the spawned process.
func (g *Goose) runDesktopApp(model string) error {
	// `open -a <app>` on macOS forwards env vars to the launched app, but only
	// when the app is not already running. We pass them explicitly via cmd.Env
	// so the user gets a deterministic configuration on first launch.
	cmd := exec.Command("open", "-a", gooseAppPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), g.envVars(model)...)
	return cmd.Run()
}

// runCLI launches `goose session` with the integration's env vars and
// passes through any extra args provided by the user.
func (g *Goose) runCLI(model string, extra []string) error {
	bin, err := exec.LookPath("goose")
	if err != nil {
		return fmt.Errorf("goose is not installed, install from https://block.github.io/goose/docs/getting-started/installation/")
	}

	args := append([]string{"session"}, extra...)
	cmd := exec.Command(bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), g.envVars(model)...)
	return cmd.Run()
}

// Run launches Goose with the given model. On macOS, if the Goose.app desktop
// bundle is installed it is preferred; otherwise the `goose` CLI is used.
func (g *Goose) Run(model string, args []string) error {
	if g.desktopAppAvailable() {
		return g.runDesktopApp(model)
	}
	return g.runCLI(model, args)
}

// installed reports whether either the Goose desktop app or the `goose` CLI
// is available on this machine.
func (g *Goose) installed() bool {
	if g.desktopAppAvailable() {
		return true
	}
	_, err := exec.LookPath("goose")
	return err == nil
}
