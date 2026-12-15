// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"fmt"
	"strings"
)

// This file contains feedback styles for command-line interactions.

// This is the object you pass along.
type FeedbackStyle struct {
	NoEmoji bool
	Quiet   bool
}

func (s *FeedbackStyle) Emoji(e EmojiType) string {
	return e.Emoji(s.NoEmoji)
}

func (s *FeedbackStyle) Printf(format string, args ...interface{}) {
	if !s.Quiet {
		fmt.Printf(format, args...)
	}
}

func (s *FeedbackStyle) PrintfAnyway(format string, args ...interface{}) {
	fmt.Printf(format, args...)
}

// This is a uniform way to format content received from or sent to an LLM.
// The idea is that EVERYONE prints this out the same, so that EVERYONE
// gets used to this formatting.
func (s *FeedbackStyle) FormatAiContent(content string, isFromLlm bool) string {
	// split content by lines and ident each line with 4 spaces
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if isFromLlm {
			lines[i] = fmt.Sprintf("    %v %v %s", s.Emoji(EmojiArrowLeft), s.Emoji(EmojiRobot), line)
		} else {
			lines[i] = fmt.Sprintf("    %v %v %s", s.Emoji(EmojiNeutralFace), s.Emoji(EmojiArrowRight), line)
		}
	}
	return strings.Join(lines, "\n")
}
