/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_pcapng

import (
	"encoding/binary"
	"fmt"
	"strings"

	"golang.org/x/exp/maps"
	"golang.org/x/exp/slices"
)

// This is what's read from BOM field in section header if we got endianess right
const ByteOrderMagic uint32 = 0x1A2B3C4D

// This is what's read from BOM field in section header if we go endianess wrong
const ByteOrderMagicReversed uint32 = 0x4D3C2B1A

// Silicon Labs PEN: see https://www.iana.org/assignments/enterprise-numbers/?q=Silicon+Labs
// This number is used in any PEN-specific custom options.
const SiliconLabsPEN uint32 = 39873

type BlockType uint32

const (
	BT_InterfaceDescription BlockType = 0x00000001
	BT_Packet               BlockType = 0x00000002 // This one is obsolete. Never write these out, only deal with them if you read them.
	BT_SimplePacket         BlockType = 0x00000003
	BT_NameResolution       BlockType = 0x00000004
	BT_InterfaceStatistics  BlockType = 0x00000005
	BT_EnhancedPacket       BlockType = 0x00000006
	BT_SystemdJournal       BlockType = 0x00000009
	BT_DecryptionSecrets    BlockType = 0x0000000A
	BT_CustomCanCopy        BlockType = 0x00000BAD
	BT_CustomCanNotCopy     BlockType = 0x40000BAD
	BT_SectionHeader        BlockType = 0x0A0D0D0A // Palindromic and ASCII-sensitive
)

// This is the TCPDUMP assigned link type number for the
// Silicon Labs Debug Channel. If the link type
// of the packet is this value, then the payload
// is the exact message payload received from the debug channel,
// minus the [ ] delimeters and the 2-byte length.
type LinkType uint16

const (
	LT_Unknown            LinkType = 0
	LT_SilabsDebugChannel LinkType = 298
	LT_FifteenFourTAP     LinkType = 283
	LT_FifteenFourWithFCS LinkType = 195
	LT_FifteenFourNoFCS   LinkType = 230
)

// When passing CLI arguments, these are the string names
// we use for the given dlts.
var SupportedLinkTypes = map[string]LinkType{
	"dch":      LT_SilabsDebugChannel,
	"154tap":   LT_FifteenFourTAP,
	"154fcs":   LT_FifteenFourWithFCS,
	"154nofcs": LT_FifteenFourNoFCS,
}

const SnapLenNoLimit = 0

type TimeResolution uint8

const (
	TR_Microseconds TimeResolution = 6 // This is a default
	TR_Nanoseconds  TimeResolution = 9
)

func ResolveDltName(dltName string) (LinkType, error) {
	lts := maps.Keys(SupportedLinkTypes)
	if !slices.Contains(lts, dltName) {
		return LT_Unknown, fmt.Errorf("invalid link type: '%v', allowed values: %v", dltName, strings.Join(lts, ", "))
	} else {
		return SupportedLinkTypes[dltName], nil
	}
}

// Returns the human readable block type name.
func (blockType BlockType) Name() string {
	switch blockType {
	case BT_InterfaceDescription:
		return "Interface Description"
	case BT_Packet:
		return "Packet"
	case BT_SimplePacket:
		return "Simple Packet"
	case BT_NameResolution:
		return "Name Resolution"
	case BT_InterfaceStatistics:
		return "Interface Statistics"
	case BT_EnhancedPacket:
		return "Enhanced Packet"
	case BT_SystemdJournal:
		return "Systemd Journal"
	case BT_DecryptionSecrets:
		return "Decryption Secrets"
	case BT_CustomCanCopy:
		return "Custom Can-copy BLock"
	case BT_CustomCanNotCopy:
		return "Custom Can-not-copy BLock"
	case BT_SectionHeader:
		return "Section Header"
	default:
		return "Unknown"
	}
}

// Static functions: returns the ByteOrder interface
// for a given boolean.
func ByteOrder(isLittleEndian bool) binary.ByteOrder {
	if isLittleEndian {
		return binary.LittleEndian
	} else {
		return binary.BigEndian
	}
}

// Assuming 32-bit boundaries, as they all are in PCAPNG,
// return the amount of padding bytes after the l bytes
// required to match the padding.
func paddingLength(l int) int {
	return (4 - l%4) % 4
}

// Pads up to a given index, with given length.
func pad(b *[]byte, padUpTo int, padLength int) {
	for i := 0; i < padLength; i++ {
		(*b)[padUpTo-i] = 0xFF
	}
}

func (linkType LinkType) Description() string {
	switch linkType {
	case LT_SilabsDebugChannel:
		return fmt.Sprintf("%d [%s]", linkType, "Silabs Debug Channel")
	case LT_FifteenFourNoFCS:
		return fmt.Sprintf("%d [%s]", linkType, "802.15.4 no FCS")
	case LT_FifteenFourTAP:
		return fmt.Sprintf("%d [%s]", linkType, "802.15.4 TAP")
	case LT_FifteenFourWithFCS:
		return fmt.Sprintf("%d [%s]", linkType, "802.15.4 with FCS")
	default:
		return fmt.Sprintf("%d", linkType)
	}
}
