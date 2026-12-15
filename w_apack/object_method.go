// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// Package w_apack defines types for the APACK object model.

package w_apack

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// Adapter pack printer
func (ap *AdapterPack) String(noEmoji bool) string {
	var sb strings.Builder

	var validString string
	if ap.isValid {
		validString = w_go.EmojiPackage.Emoji(noEmoji)
	} else {
		validString = w_go.EmojiOneWayStreet.Emoji(noEmoji)
	}
	sb.WriteString(fmt.Sprintf("%s Adapter Pack: %s\n", validString, ap.label))
	sb.WriteString(fmt.Sprintf("  %s id: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.apackId))
	sb.WriteString(fmt.Sprintf("  %s description: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.description))
	sb.WriteString(fmt.Sprintf("  %s AI visibility: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.aiVisibility))
	sb.WriteString(fmt.Sprintf("  %s JSON path: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.apackJsonPath))
	sb.WriteString(fmt.Sprintf("  %s directory: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.apackDirectory))
	sb.WriteString(fmt.Sprintf("  %s path: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), strings.Join(ap.path, ":")))
	sb.WriteString(fmt.Sprintf("  %s feature level: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.featureLevel))
	sb.WriteString(fmt.Sprintf("  %s required feature level: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), ap.requiredFeatureLevel))

	sb.WriteString(fmt.Sprintf("  %s executables: %d\n", w_go.EmojiSubtree.Emoji(noEmoji), len(ap.executables)))
	for _, exe := range ap.executables {
		sb.WriteString(fmt.Sprintf("    %s name: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), exe.name))
		sb.WriteString(fmt.Sprintf("      %s exe: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), exe.exe))
		if exe.platform != nil {
			sb.WriteString(fmt.Sprintf("      %s platform: %s/%s\n", w_go.EmojiSubtree.Emoji(noEmoji), exe.platform.os, exe.platform.arch))
		}
		if len(exe.lib) > 0 {
			sb.WriteString(fmt.Sprintf("      %s libs:\n", w_go.EmojiSubtree.Emoji(noEmoji)))
			for _, lib := range exe.lib {
				sb.WriteString(fmt.Sprintf("        %s %s\n", w_go.EmojiSubtree.Emoji(noEmoji), lib))
			}
		}
		if len(exe.arg) > 0 {
			sb.WriteString(fmt.Sprintf("      %s args:\n", w_go.EmojiSubtree.Emoji(noEmoji)))
			for _, arg := range exe.arg {
				sb.WriteString(fmt.Sprintf("        %s %s\n", w_go.EmojiSubtree.Emoji(noEmoji), arg))
			}
		}
	}

	sb.WriteString(fmt.Sprintf("  %s functions: %d\n", w_go.EmojiSubtree.Emoji(noEmoji), len(ap.functions)))
	for _, function := range ap.functions {
		sb.WriteString(fmt.Sprintf("    %s function: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), function.name))
		sb.WriteString(fmt.Sprintf("      %s cmd: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), function.cmd))
		sb.WriteString(fmt.Sprintf("      %s AI visibility: %s\n", w_go.EmojiSubtree.Emoji(noEmoji), function.aiVisibility))
	}

	if ap.HasLinks() {
		sb.WriteString(fmt.Sprintf("  %s link count: %d\n", w_go.EmojiSubtree.Emoji(noEmoji), len(ap.linkedAdapterPacks)))

		// Now write subtrees for linked apacks, if any.
		for _, linked := range ap.linkedAdapterPacks {
			sb.WriteString(linked.String(noEmoji))
		}
	}

	return sb.String()
}

func (ap *AdapterPack) HasLinks() bool {
	return len(ap.linkedAdapterPacks) > 0
}

func (p *ApackPlatform) MatchesCurrentPlatform() bool {
	currentOs := os.Getenv("GOOS")
	currentArch := os.Getenv("GOARCH")
	return p.os == currentOs && p.arch == currentArch
}

func (ap *ApackFunction) Command(argMap ArgMap, options Options) (string, []string, error) {
	return ParseCommandLine(ap.cmd, argMap, options)
}

// RunUntilFinished parses fn.cmd, resolves the $(...) referent against ap.executables to obtain
// the real binary path, and runs the program to completion.
func (ap *AdapterPack) RunUntilFinished(fn ApackFunction, argMap ArgMap, options Options, env []string, cwd string, lineConsumer func(line string)) (ProgramResult, error) {
	referent, args, err := ParseCommandLine(fn.cmd, argMap, options)
	if err != nil {
		return ProgramResult{}, err
	}
	exeMeta, err := ap.selectExecutable(referent)
	if err != nil {
		return ProgramResult{}, err
	}
	exePath, env, err := ap.resolveProgramPath(exeMeta, env)
	if err != nil {
		return ProgramResult{}, err
	}
	return ExecuteProgramUntilFinished(exePath, args, env, cwd, lineConsumer)
}

// RunAsDaemon parses fn.cmd, resolves the executable from this pack, and starts a detached child (see ExecuteProgramAsDaemon).
func (ap *AdapterPack) RunAsDaemon(fn ApackFunction, argMap ArgMap, options Options, env []string, cwd string) (*exec.Cmd, error) {
	referent, args, err := ParseCommandLine(fn.cmd, argMap, options)
	if err != nil {
		return nil, err
	}
	exeMeta, err := ap.selectExecutable(referent)
	if err != nil {
		return nil, err
	}
	exePath, env, err := ap.resolveProgramPath(exeMeta, env)
	if err != nil {
		return nil, err
	}
	return ExecuteProgramAsDaemon(exePath, args, env, cwd)
}

// RunUntilParsedAndThenForget parses fn.cmd, resolves the executable from this pack, and runs with a stdout parser (see ExecuteProgramUntilParsedAndThenForget).
func (ap *AdapterPack) RunUntilParsedAndThenForget(fn ApackFunction, argMap ArgMap, options Options, env []string, cwd string, parser func(ctx any, chunk []byte) bool, ctx any, timeout time.Duration) (*ParsedProgramRun, error) {
	referent, args, err := ParseCommandLine(fn.cmd, argMap, options)
	if err != nil {
		return nil, err
	}
	exeMeta, err := ap.selectExecutable(referent)
	if err != nil {
		return nil, err
	}
	exePath, env, err := ap.resolveProgramPath(exeMeta, env)
	if err != nil {
		return nil, err
	}
	return ExecuteProgramUntilParsedAndThenForget(exePath, args, env, cwd, parser, ctx, timeout)
}

// FindFunctionByName returns the function and the adapter pack that defines it (this pack or a linked one).
func (ap *AdapterPack) FindFunctionByName(name string) (ApackFunction, *AdapterPack, bool) {
	if fn, ok := ap.functions[name]; ok {
		return fn, ap, true
	}
	if ap.HasLinks() {
		for i := range ap.linkedAdapterPacks {
			linked := &ap.linkedAdapterPacks[i]
			if fn, pack, found := linked.FindFunctionByName(name); found {
				return fn, pack, true
			}
		}
	}
	return ApackFunction{}, nil, false
}

// Directory returns the registered adapter-pack directory path.
func (r RegisteredAdapterPack) Directory() string {
	return r.directory
}

// AdapterPack returns the loaded pack, or nil when loading did not succeed.
func (r RegisteredAdapterPack) AdapterPack() *AdapterPack {
	return r.adapterPack
}

// State returns the load outcome for this registered directory.
func (r RegisteredAdapterPack) State() AdapterPackLoadState {
	return r.state
}

// LoadError returns the load error when State is load_failure; otherwise nil.
func (r RegisteredAdapterPack) LoadError() error {
	return r.loadError
}

// Packs returns the registered adapter packs in this loaded registry.
func (lr LoadedRegistry) Packs() []RegisteredAdapterPack {
	return lr.packs
}

// FindFunctionByName searches successfully loaded packs (including linked packs) for name.
func (lr LoadedRegistry) FindFunctionByName(name string) (ApackFunction, *AdapterPack, bool) {
	for i := range lr.packs {
		pack := &lr.packs[i]
		if pack.state != AdapterPackLoadStateLoadSuccess || pack.adapterPack == nil {
			continue
		}
		if fn, ap, found := pack.adapterPack.FindFunctionByName(name); found {
			return fn, ap, true
		}
	}
	return ApackFunction{}, nil, false
}
