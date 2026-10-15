/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_dch

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const (
	DCH_VERSION_1 = 1
	DCH_VERSION_2 = 2
	DCH_VERSION_3 = 3
)

type DebugMessage struct {
	raw []byte
}

// Returns the raw debug message. Does not include the framing.
func (dm *DebugMessage) Raw() []byte {
	return dm.raw
}

// Returns the raw debug message, with framing [ LEN .... ] included.
func (dm *DebugMessage) Framed() []byte {
	len := len(dm.raw)
	output := make([]byte, len+4)

	binary.LittleEndian.PutUint16(output[1:], uint16(len+2))

	copy(output[3:], dm.raw)
	output[0] = '['
	output[len+3] = ']'
	return output
}

func (dm *DebugMessage) Version() uint16 {
	return binary.LittleEndian.Uint16(dm.raw)
}

func (dm *DebugMessage) Length() uint32 {
	return uint32(len(dm.raw))
}

func (dm *DebugMessage) Timestamp() uint64 {
	switch dm.Version() {
	case DCH_VERSION_2:
		b1 := uint64(binary.LittleEndian.Uint32(dm.raw[2:]))
		b2 := uint64(binary.LittleEndian.Uint16(dm.raw[6:]))
		return (b2<<32 | b1)
	case DCH_VERSION_3:
		return binary.LittleEndian.Uint64(dm.raw[2:])
	default:
		panic("Only versions 2 or 3 are supported")
	}
}

// Returns the Network Analyzer event type for this debug message and it name for it.
// TODO: This is currently just a quick hardcoded hack to get the packet-based exports to
// show data. We should properly calculate this for all types of debug messages!
func (dm *DebugMessage) NetworkAnalyzerEventType() (uint32, string) {
	// low 2 bytes is the dchType
	// middle 1 byte is the category "backchannel" = 0x02
	// then add mask_packet = 1 << 24

	const MASK_PACKET = 1 << 24
	const CATEGORY_BACKCHANNEL = 2
	dchType := dm.Type()

	return uint32(0x0000FFFF&dchType) | uint32(CATEGORY_BACKCHANNEL<<16) | uint32(MASK_PACKET), "PKT"
}

func (dm *DebugMessage) Type() uint16 {
	switch dm.Version() {
	case DCH_VERSION_2:
		return binary.LittleEndian.Uint16(dm.raw[8:])
	case DCH_VERSION_3:
		return binary.LittleEndian.Uint16(dm.raw[10:])
	default:
		panic("Only versions 2 or 3 are supported")
	}
}

func (dm *DebugMessage) Sequence() uint16 {
	switch dm.Version() {
	case DCH_VERSION_2:
		return uint16(dm.raw[10])
	case DCH_VERSION_3:
		return binary.LittleEndian.Uint16(dm.raw[16:])
	default:
		panic("Only versions 2 or 3 are supported")
	}
}

func (dm *DebugMessage) Payload() []byte {
	switch dm.Version() {
	case DCH_VERSION_2:
		return dm.raw[11:]
	case DCH_VERSION_3:
		return dm.raw[18:]
	default:
		panic("Only versions 2 or 3 are supported")
	}
}

func (dm *DebugMessage) Format() string {
	return fmt.Sprintf("[%v %v] [%04x] %s", dm.Timestamp(), dm.Type(), dm.Sequence(), hex.EncodeToString(dm.Payload()))
}

// Returns the raw payload as a space separated hex string in the format AB CD EF
func (dm *DebugMessage) RawPayloadHex() string {
	payload := dm.Payload()
	hexStr := ""
	for i, b := range payload {
		hexStr += fmt.Sprintf("%02X", b)
		if i < len(payload)-1 {
			hexStr += " "
		}
	}
	return hexStr
}

// Creates a version 3 debug message with the timestamp set to current time on the PC.
func CreateCurrentDebugMessage(messageType uint16, sequence uint16, payload []byte) (*DebugMessage, error) {
	return CreateDebugMessage(DCH_VERSION_3, uint64(time.Now().UnixNano()), messageType, sequence, payload)
}

// Creates a structured debug message
func CreateDebugMessage(version uint16, timestamp uint64, messageType uint16, sequence uint16, payload []byte) (*DebugMessage, error) {
	if version == DCH_VERSION_2 {
		data := make([]byte, 11+len(payload))
		binary.LittleEndian.PutUint16(data, version)
		// timestamp is just 6 bytes, so we write it at 2, then let type overwrite the last 2 bytes
		binary.LittleEndian.PutUint64(data[2:], timestamp)
		binary.LittleEndian.PutUint16(data[8:], messageType)
		data[10] = uint8(sequence)
		copy(data[11:], payload)
		return CreateDebugMessageFromRawPayload(data)
	} else if version == DCH_VERSION_3 {
		data := make([]byte, 18+len(payload))
		binary.LittleEndian.PutUint16(data, version)
		binary.LittleEndian.PutUint64(data[2:], timestamp)
		binary.LittleEndian.PutUint16(data[10:], messageType)
		binary.LittleEndian.PutUint32(data[12:], 0) // flags, reserved
		binary.LittleEndian.PutUint16(data[16:], sequence)
		copy(data[18:], payload)
		return CreateDebugMessageFromRawPayload(data)
	} else {
		return nil, fmt.Errorf("debug message version %d is not supported, only 2 or 3 is allowed", version)
	}
}

// This function gets the contents of a debug message, WITHOUT the framing
// as an argument and creates a DebugMessage out of it.
func CreateDebugMessageFromRawPayload(raw []byte) (*DebugMessage, error) {
	dm := &DebugMessage{raw: raw}
	ver := dm.Version()
	if ver == DCH_VERSION_2 || ver == DCH_VERSION_3 {
		return dm, nil
	} else {
		return nil, errors.New("only debug messages version 2 or 3 are supported")
	}
}

// This function gets the contents of a debug message, WITH the framing
// as an argument and creates a DebugMessage out of it.
func DeframeDebugMessage(raw []byte) (*DebugMessage, error) {
	if raw[0] != '[' {
		return nil, errors.New("'[' missing to start the framing")
	}
	if raw[len(raw)-1] != ']' {
		return nil, errors.New("']' missing to close the framing")
	}

	dmLen := int(binary.LittleEndian.Uint16(raw[1:]))
	if dmLen != len(raw)-2 {
		return nil, errors.New("invalid length in the framing")
	}
	return CreateDebugMessageFromRawPayload(raw[3 : 1+dmLen])
}
