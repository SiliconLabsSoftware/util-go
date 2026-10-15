/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_dev

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// executeGh runs gh with args. If nonInteractive, prompts are disabled and stdin is /dev/null.
// If print is false, output is captured only (interleaved like CombinedOutput).
// If print is true, stdout and stderr are also written to this process's stdout/stderr as produced;
// the returned string is stdout followed by stderr (not byte-interleaved).
func executeGh(nonInteractive, print bool, args ...string) (output string, err error) {
	cmd := exec.Command("gh", args...)
	if nonInteractive {
		cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
		devnull, err := os.Open(os.DevNull)
		if err != nil {
			return "", err
		}
		defer devnull.Close()
		cmd.Stdin = devnull
	} else {
		cmd.Env = os.Environ()
	}
	if print {
		var stdoutBuf, stderrBuf bytes.Buffer
		cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
		cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)
		err := cmd.Run()
		return stdoutBuf.String() + stderrBuf.String(), err
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// GhInstallSkill installs an agent skill from repoName (OWNER/REPO) using
// `gh skill install <repository> <skill> --agent github-copilot --force`
// as documented at https://cli.github.com/manual/gh_skill_install .
//
// It runs non-interactively: stdin is discarded and GH_PROMPT_DISABLED is set so gh does not prompt.
// On failure, the returned error includes combined stdout/stderr from gh.
func GhInstallSkill(repoName string, agent string, skill string) error {
	out, err := executeGh(true, true,
		"skill", "install", repoName, skill,
		"--agent", agent,
		"--force",
	)
	if err != nil {
		return fmt.Errorf("gh skill install %q %q: %w\n%s",
			repoName, skill, err, strings.TrimSpace(out))
	}
	return nil
}
