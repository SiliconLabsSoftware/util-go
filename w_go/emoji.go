// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import "fmt"

var emojiArray = []string{
	"⛔", "👍", "👎", "👉", "🔎",
	"✅", "↳", "⚠️", "😎", "🤖",
	"👈", "🐝", "🔍", "🐧 ", "🪟  ",
	"🍏 ", "❓", "🔧", "🡲", "📦", "📚",
	"🎁", "⏳", "🔒", "🔓", "⏰",
	"📃", "📌", "🎾", "💬", "📖",
	"🛠️", "📊", "📝", "🚀", "🌛",
	"🪽", "📈", "🏆", "🛸", "🔸",
	"🌐", "→", "←", "😐", "⚖️",
}
var noEmojiArray = []string{
	"(!)", ">", "_", ">", ">",
	"=>", "-", "(!)", "(--)", "(--)",
	"<", "", "<", "", "",
	"", "(?)", "-", "=>", "", "[]",
	"[]", "X", "O", "C", "*",
	"S", "T", "P", "...", "[]",
	"X", ".I.", "[/]", "=>", ")",
	"))", "V/", "(*)", "(O)", "-",
	"www", ">", "<", ":|", "_/A\\_",
}

type EmojiType uint8

const (
	EmojiOneWayStreet   EmojiType = 0
	EmojiFail           EmojiType = 0
	EmojiThumbsUp       EmojiType = 1
	EmojiThumbsDown     EmojiType = 2
	EmojiPointRight     EmojiType = 3
	EmojiMagnifierRight EmojiType = 4
	EmojiCheck          EmojiType = 5
	EmojiSubtree        EmojiType = 6
	EmojiWarning        EmojiType = 7
	EmojiSunglasses     EmojiType = 8
	EmojiCoolGuy        EmojiType = 8 // Deprecated: use EmojiSunglasses.
	EmojiRobot          EmojiType = 9
	EmojiPointLeft      EmojiType = 10
	EmojiBee            EmojiType = 11
	EmojiMagnifierLeft  EmojiType = 12
	EmojiLinux          EmojiType = 13
	EmojiWindows        EmojiType = 14
	EmojiMac            EmojiType = 15
	EmojiQuestion       EmojiType = 16
	EmojiWrench         EmojiType = 17
	EmojiRightBoldArrow EmojiType = 18
	EmojiPackage        EmojiType = 19
	EmojiBooks          EmojiType = 20
	EmojiGiftPackage    EmojiType = 21
	EmojiHourglass      EmojiType = 22
	EmojiLock           EmojiType = 23
	EmojiUnlock         EmojiType = 24
	EmojiClock          EmojiType = 25
	EmojiSession        EmojiType = 26
	EmojiPin            EmojiType = 27
	EmojiRacket         EmojiType = 28
	EmojiPrompt         EmojiType = 29
	EmojiBook           EmojiType = 30
	EmojiTool           EmojiType = 31
	EmojiChart          EmojiType = 32
	EmojiWriting        EmojiType = 33
	EmojiRocket         EmojiType = 34
	EmojiMoon           EmojiType = 35
	EmojiWing           EmojiType = 36
	EmojiScore          EmojiType = 37
	EmojiTrophy         EmojiType = 38
	EmojiFlyingSaucer   EmojiType = 39
	EmojiIdentDiamond   EmojiType = 40
	EmojiGlobe          EmojiType = 41
	EmojiArrowRight     EmojiType = 42
	EmojiArrowLeft      EmojiType = 43
	EmojiNeutralFace    EmojiType = 44
	EmojiBalanceScale   EmojiType = 45
)

func (emoji EmojiType) Emoji(noEmoji bool) string {
	if noEmoji {
		return noEmojiArray[emoji]
	} else {
		return emojiArray[emoji]
	}
}

func EmojiCheckOrFail(check bool, noEmoji bool) string {
	if check {
		return EmojiCheck.Emoji(noEmoji)
	} else {
		return EmojiFail.Emoji(noEmoji)
	}
}

func EmojiSuccessOrFailure(ok bool, success string, failure string, noEmoji bool) string {
	if ok {
		return fmt.Sprintf("%v %v", EmojiCheck.Emoji(noEmoji), success)
	} else {
		return fmt.Sprintf("%v %v", EmojiFail.Emoji(noEmoji), failure)
	}
}

func Plural(word string, count int) string {
	if count == 1 {
		return word
	} else {
		return word + "s"
	}
}
