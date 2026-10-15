/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_dev

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ExecuteGit runs git with the given arguments in the current working directory.
// It returns the combined standard output and standard error as output.
// If git exits successfully, err is nil.
// If git fails, err is non-nil and output still contains everything written to stdout and stderr.
func ExecuteGit(args ...string) (output string, err error) {
	cmd := exec.Command("git", args...)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// CreateTag creates a lightweight tag named tagName at the current HEAD.
// If remote is empty (after trimming whitespace), the tag is only created locally.
// Otherwise it runs git push <remote> <tagName> after creating the tag.
// It returns an error if the tag cannot be created or, when remote is set, cannot be pushed.
func CreateTag(tagName string, remote string) error {
	if strings.TrimSpace(tagName) == "" {
		return fmt.Errorf("tag name is empty")
	}
	out, err := ExecuteGit("tag", tagName)
	if err != nil {
		return fmt.Errorf("git tag %q: %w\n%s", tagName, err, strings.TrimSpace(out))
	}
	remote = strings.TrimSpace(remote)
	if remote != "" {
		out, err := ExecuteGit("push", remote, tagName)
		if err != nil {
			return fmt.Errorf("git push %s %q: %w\n%s", remote, tagName, err, strings.TrimSpace(out))
		}
	}
	return nil
}
