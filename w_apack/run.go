// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// Running external programs for APACK functions: platform checks, environment setup,
// and execute helpers ported from wing-daemon apack-util.js.
//
// Typical flow: ParseCommandLine (or (*ApackFunction).Command) for the executable referent (key
// into executable.{...}) and argument slice; (*AdapterPack).Run* resolves the referent via
// executables[].exe inside the pack, then calls one of the ExecuteProgram* functions.

package w_apack

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// PlatformMatches returns whether an apack.json platform string (e.g. "linux.amd64",
// "mac.arm64:arm64") matches the current OS/architecture, matching platformMatches()
// in apack-util.js.
func PlatformMatches(platformFromApack string) bool {
	if platformFromApack == "" {
		return true
	}
	switch runtime.GOOS {
	case "darwin":
		if !strings.HasPrefix(platformFromApack, "mac") {
			return false
		}
	case "linux":
		if !strings.HasPrefix(platformFromApack, "linux") {
			return false
		}
	case "windows":
		if !strings.HasPrefix(platformFromApack, "win") {
			return false
		}
	}
	i := strings.Index(platformFromApack, ":")
	if i != -1 {
		archFromApack := platformFromApack[i+1:]
		goarch := runtime.GOARCH
		if strings.Contains(archFromApack, "64") && strings.Contains(goarch, "32") {
			return false
		}
		if strings.Contains(archFromApack, "32") && strings.Contains(goarch, "64") {
			return false
		}
	}
	return true
}

// AddLibsToEnvironment returns a copy of env with library directories prepended to
// DYLD_LIBRARY_PATH (macOS), LD_LIBRARY_PATH (Linux), or unchanged on Windows,
// matching addLibsToEnvironment() in apack-util.js. If env is nil, os.Environ() is used.
func AddLibsToEnvironment(env []string, directory string, libs []string) []string {
	if env == nil {
		env = os.Environ()
	} else {
		env = append([]string(nil), env...)
	}
	if len(libs) == 0 {
		return env
	}
	paths := make([]string, 0, len(libs))
	for _, l := range libs {
		paths = append(paths, filepath.Join(directory, l))
	}
	extra := strings.Join(paths, string(os.PathListSeparator))
	switch runtime.GOOS {
	case "darwin":
		return mergeEnvKey(env, "DYLD_LIBRARY_PATH", extra)
	case "linux":
		return mergeEnvKey(env, "LD_LIBRARY_PATH", extra)
	default:
		return env
	}
}

func mergeEnvKey(env []string, key, add string) []string {
	prefix := key + "="
	for i, e := range env {
		if strings.HasPrefix(e, prefix) {
			cur := strings.TrimPrefix(e, prefix)
			merged := add
			if cur != "" {
				merged = cur + string(os.PathListSeparator) + add
			}
			env[i] = prefix + merged
			return env
		}
	}
	return append(env, prefix+add)
}

// ProgramResult is the outcome of ExecuteProgramUntilFinished, matching the JS resolve value.
type ProgramResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

// ParsedProgramRun is returned when a stream parser signals completion before the process exits.
type ParsedProgramRun struct {
	Cmd     *exec.Cmd
	Context any
	Stdout  string
	Stderr  string
}

func newCmd(exeFullPath string, args []string, env []string, cwd string) *exec.Cmd {
	cmd := exec.Command(exeFullPath, args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	if env != nil {
		cmd.Env = env
	}
	return cmd
}

// ExecuteProgramUntilFinished runs the program to completion and returns stdout, stderr,
// and exit code (non-zero exit still returns a ProgramResult with ExitCode set, matching JS).
// lineConsumer is optional; when set, each complete line from stdout is passed (without trailing \n).
func ExecuteProgramUntilFinished(exeFullPath string, args []string, env []string, cwd string, lineConsumer func(line string)) (ProgramResult, error) {
	cmd := newCmd(exeFullPath, args, env, cwd)
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return ProgramResult{}, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return ProgramResult{}, err
	}
	if err := cmd.Start(); err != nil {
		return ProgramResult{}, fmt.Errorf("could not start %s: %w", exeFullPath, err)
	}
	var stdoutBuf, stderrBuf strings.Builder
	var wg sync.WaitGroup
	wg.Add(2)
	var stdoutErr, stderrErr error
	go func() {
		defer wg.Done()
		if lineConsumer != nil {
			data, rerr := io.ReadAll(stdoutPipe)
			stdoutErr = rerr
			if rerr == nil {
				stdoutBuf.Write(data)
				emitStdoutLines(string(data), lineConsumer)
			}
			return
		}
		_, stdoutErr = io.Copy(&stdoutBuf, stdoutPipe)
	}()
	go func() {
		defer wg.Done()
		_, stderrErr = io.Copy(&stderrBuf, stderrPipe)
	}()

	waitErr := cmd.Wait()
	wg.Wait()

	if stdoutErr != nil {
		return ProgramResult{}, stdoutErr
	}
	if stderrErr != nil {
		return ProgramResult{}, stderrErr
	}

	out := ProgramResult{Stdout: stdoutBuf.String(), Stderr: stderrBuf.String()}
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			out.ExitCode = ee.ExitCode()
			return out, nil
		}
		return out, waitErr
	}
	return out, nil
}

func emitStdoutLines(data string, lineConsumer func(string)) {
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] != '\n' {
			continue
		}
		lineConsumer(strings.TrimSuffix(data[start:i], "\r"))
		start = i + 1
	}
	if start < len(data) {
		lineConsumer(strings.TrimSuffix(data[start:], "\r"))
	}
}

// ExecuteProgramAsDaemon starts a detached child process. If it is still running after
// a short grace period (100ms), the function returns successfully and a background goroutine
// reaps the process when it exits. If the process exits before then with a non-zero status,
// an error is returned. If it exits with code zero immediately, (*exec.Cmd, nil) is returned.
func ExecuteProgramAsDaemon(exeFullPath string, args []string, env []string, cwd string) (*exec.Cmd, error) {
	cmd := newCmd(exeFullPath, args, env, cwd)
	prepareDetachedCmd(cmd)
	var earlyOut bytes.Buffer
	cmd.Stdout = &earlyOut
	cmd.Stderr = &earlyOut
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("could not start %s: %w", exeFullPath, err)
	}
	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()
	select {
	case err := <-waitDone:
		if err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) && ee.ExitCode() != 0 {
				return nil, fmt.Errorf("started %s but it immediately exited with exit code %d:\n%s", exeFullPath, ee.ExitCode(), earlyOut.String())
			}
			if errors.As(err, &ee) && ee.ExitCode() == 0 {
				return cmd, nil
			}
			return nil, err
		}
		return cmd, nil
	case <-time.After(100 * time.Millisecond):
		go func() { _ = <-waitDone }()
		return cmd, nil
	}
}

// ExecuteProgramUntilParsedAndThenForget runs the program and calls parser on each stdout chunk.
// When parser returns true, the function returns successfully with accumulated output; the child
// keeps running. If timeout elapses after start without the parser finishing, or the process
// exits before the parser finishes (after a 500ms grace period), an error is returned.
func ExecuteProgramUntilParsedAndThenForget(exeFullPath string, args []string, env []string, cwd string, parser func(ctx any, chunk []byte) bool, ctx any, timeout time.Duration) (*ParsedProgramRun, error) {
	cmd := newCmd(exeFullPath, args, env, cwd)
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	var resolved atomic.Bool
	var stdoutAccum, stderrAccum strings.Builder
	type parseOutcome struct {
		res *ParsedProgramRun
		err error
	}
	outcomeCh := make(chan parseOutcome, 1)
	var outcomeOnce sync.Once
	finish := func(res *ParsedProgramRun, err error) {
		outcomeOnce.Do(func() {
			outcomeCh <- parseOutcome{res, err}
		})
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("could not start %s: %w", exeFullPath, err)
	}

	timer := time.AfterFunc(timeout, func() {
		if !resolved.Load() {
			finish(nil, fmt.Errorf("program timed out before parser was done. stdout: %s", stdoutAccum.String()))
		}
	})

	var stderrWG sync.WaitGroup
	stderrWG.Add(1)
	go func() {
		defer stderrWG.Done()
		_, _ = io.Copy(&stderrAccum, stderrPipe)
	}()

	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, readErr := stdoutPipe.Read(buf)
			if n > 0 {
				stdoutAccum.Write(buf[:n])
				chunk := append([]byte(nil), buf[:n]...)
				if parser(ctx, chunk) {
					resolved.Store(true)
					timer.Stop()
					stderrWG.Wait()
					finish(&ParsedProgramRun{
						Cmd:     cmd,
						Context: ctx,
						Stdout:  stdoutAccum.String(),
						Stderr:  stderrAccum.String(),
					}, nil)
					return
				}
			}
			if readErr != nil {
				if errors.Is(readErr, io.EOF) {
					break
				}
				finish(nil, readErr)
				return
			}
		}
	}()

	go func() {
		_ = cmd.Wait()
		time.Sleep(500 * time.Millisecond)
		if !resolved.Load() {
			finish(nil, fmt.Errorf("program finished without parser being done. stdout: %s", stdoutAccum.String()))
		}
	}()

	o := <-outcomeCh
	return o.res, o.err
}

// selectExecutable maps the referent token from "$(referent)" in a function cmd to one entry in
// ap.executables, preferring a platform-qualified key ("name:linux.amd64") when it matches GOOS/GOARCH.
func (ap *AdapterPack) selectExecutable(referent string) (ApackExecutable, error) {
	referent = strings.TrimSpace(referent)
	if referent == "" {
		return ApackExecutable{}, fmt.Errorf("empty executable referent in command template")
	}
	var exact *ApackExecutable
	var platformMatches []ApackExecutable
	for i := range ap.executables {
		e := &ap.executables[i]
		if e.exe == referent {
			eCopy := *e
			exact = &eCopy
			continue
		}
		if strings.HasPrefix(e.name, referent+":") && e.platform != nil && e.platform.MatchesCurrentPlatform() {
			platformMatches = append(platformMatches, *e)
		}
	}
	switch {
	case len(platformMatches) > 1:
		return ApackExecutable{}, fmt.Errorf("ambiguous executable referent %q: multiple matching platform entries", referent)
	case len(platformMatches) == 1:
		return platformMatches[0], nil
	case exact != nil:
		return *exact, nil
	default:
		return ApackExecutable{}, fmt.Errorf("no executable referent %q in adapter pack", referent)
	}
}

func isRunnableFile(path string) bool {
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return fi.Mode()&0111 != 0
}

// resolveProgramPath locates exe.exe relative to ap.apackDirectory and ap.path[], then merges lib paths into env (see AddLibsToEnvironment).
func (ap *AdapterPack) resolveProgramPath(exe ApackExecutable, env []string) (fullPath string, envOut []string, err error) {
	name := strings.TrimSpace(exe.exe)
	if name == "" {
		return "", nil, fmt.Errorf("executable definition has empty exe field")
	}
	searchDirs := make([]string, 0, 1+len(ap.path))
	searchDirs = append(searchDirs, ap.apackDirectory)
	for _, rel := range ap.path {
		if strings.TrimSpace(rel) == "" {
			continue
		}
		searchDirs = append(searchDirs, filepath.Join(ap.apackDirectory, rel))
	}
	for _, dir := range searchDirs {
		base := filepath.Join(dir, filepath.FromSlash(name))
		if isRunnableFile(base) {
			envOut = AddLibsToEnvironment(env, ap.apackDirectory, exe.lib)
			return filepath.Clean(base), envOut, nil
		}
		if runtime.GOOS == "windows" {
			baseExe := base + ".exe"
			if isRunnableFile(baseExe) {
				envOut = AddLibsToEnvironment(env, ap.apackDirectory, exe.lib)
				return filepath.Clean(baseExe), envOut, nil
			}
		}
	}
	// Fallback: honor host PATH when the binary is installed system-wide (matches shell behavior).
	if p, lerr := exec.LookPath(filepath.Base(name)); lerr == nil && isRunnableFile(p) {
		envOut = AddLibsToEnvironment(env, ap.apackDirectory, exe.lib)
		return filepath.Clean(p), envOut, nil
	}
	return "", nil, fmt.Errorf("could not resolve program %q (from executable %q) under pack %s", name, exe.name, ap.apackDirectory)
}
