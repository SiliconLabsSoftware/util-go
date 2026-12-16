// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_dch

import (
	"encoding/binary"
	"fmt"
)

type Efr32Message struct {
	HwStart      uint8
	Phr          []byte
	OtaPayload   []byte
	HwEnd        uint8
	Rssi         int8
	Syncword     uint32
	RadioCfg     uint8
	RadioInfo    uint8
	Status       uint8
	AppendedInfo uint8
	ProtocolID   uint8
}

type AppendedInfoDetails struct {
	HasRssi     bool
	HasSyncword bool
	HasRadioCfg bool
	RssiLen     uint8
	SyncwordLen uint8
	RadioCfgLen uint8
	Version     uint8
	Length      uint8
}

// Decodes raw EFR32 payload into an Efr32Message struct.
func DecodeEFR32(payload []byte) (*Efr32Message, error) {
	payloadLen := len(payload)
	if payloadLen < 5 {
		return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - payload too short to decode: length %d", payloadLen)
	}

	msg := &Efr32Message{}
	offset := 0

	// Decode Appended Info Config (last byte)
	msg.AppendedInfo = payload[payloadLen-1]
	appendedInfoDetails, err := DecodeAppendedInfo(msg.AppendedInfo)
	if err != nil {
		return nil, err
	}

	// Decode Status (penultimate byte)
	msg.Status = payload[payloadLen-2]

	// Extract Protocol ID
	msg.ProtocolID = msg.Status & 0x0F

	// Adjust payload length to exclude the last two bytes
	payloadLen -= 2

	// Decode HW Start
	msg.HwStart = payload[offset]
	offset++

	// Decode PHR (Packet Header)
	phrLen, offset := getPhrLength(payload, offset, msg.ProtocolID, payloadLen, appendedInfoDetails.RadioCfgLen)
	if payloadLen < offset+int(phrLen) {
		return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - invalid PHR length at offset")
	}
	msg.Phr = payload[offset : offset+int(phrLen)]
	offset += phrLen

	// Decode OTA Payload (excluding CRC)
	crc := getCrc(msg.ProtocolID)
	if crc == -1 {
		return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - Z-Wave not supported yet (Protocol ID: %d)", msg.ProtocolID)
	}
	otaPayloadLen := len(payload) - offset - int(appendedInfoDetails.Length) - crc - 1
	if otaPayloadLen > 0 {
		msg.OtaPayload = payload[offset : offset+otaPayloadLen]
		offset += otaPayloadLen
	}

	// Decode HW End
	if offset >= payloadLen {
		return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - missing HW End field")
	}
	msg.HwEnd = payload[offset]
	offset++

	// Decode RSSI (if present)
	if appendedInfoDetails.HasRssi {
		if offset >= payloadLen {
			return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - missing RSSI field")
		}
		msg.Rssi = int8(payload[offset])
		if appendedInfoDetails.Version >= 1 {
			msg.Rssi -= 0x32
		}
		offset++
	}

	// Decode Syncword (if present)
	if appendedInfoDetails.HasSyncword {
		if offset+4 > payloadLen {
			return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - missing Syncword field")
		}
		msg.Syncword = binary.LittleEndian.Uint32(payload[offset:])
		offset += 4
	}

	// Decode Radio Config (if present)
	if appendedInfoDetails.HasRadioCfg {
		if offset >= payloadLen {
			return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - missing Radio Config field")
		}
		msg.RadioCfg = payload[offset]
		offset += int(appendedInfoDetails.RadioCfgLen)
	}

	// Decode Radio Info
	if offset >= payloadLen {
		return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - missing Radio Info field")
	}
	msg.RadioInfo = payload[offset]
	offset++

	return msg, nil
}

// Extracts Appended Info details from the appendedInfoConfig byte.
func DecodeAppendedInfo(appendedInfo uint8) (*AppendedInfoDetails, error) {
	varLen := (appendedInfo & 0x38) >> 3
	isRx := (appendedInfo & 0x40) != 0
	version := appendedInfo & 0x07

	details := &AppendedInfoDetails{
		Version: version,
	}

	if isRx {
		switch varLen {
		case 1:
			details.HasSyncword = false
			details.HasRssi = true
			details.HasRadioCfg = false
		case 2, 3:
			details.HasSyncword = false
			details.HasRssi = true
			details.HasRadioCfg = true
		case 5:
			details.HasSyncword = true
			details.HasRssi = true
			details.HasRadioCfg = false
		case 6, 7:
			details.HasSyncword = true
			details.HasRssi = true
			details.HasRadioCfg = true
		default:
			return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - invalid appended info length for Rx: %d", varLen)
		}
	} else {
		switch varLen {
		case 0:
			details.HasSyncword = false
			details.HasRssi = false
			details.HasRadioCfg = false
		case 1, 2:
			details.HasSyncword = false
			details.HasRssi = false
			details.HasRadioCfg = true
		case 4:
			details.HasSyncword = true
			details.HasRssi = false
			details.HasRadioCfg = false
		case 5, 6:
			details.HasSyncword = true
			details.HasRssi = false
			details.HasRadioCfg = true
		default:
			return nil, fmt.Errorf("EFR32 Decoder Malformed Packet - invalid appended info length for Tx: %d", varLen)
		}
	}

	if details.HasRssi {
		details.RssiLen = 1
	}

	if details.HasSyncword {
		details.SyncwordLen = 1
	}

	if details.HasRadioCfg {
		if isRx {
			details.RadioCfgLen = 1
			if varLen == 3 || varLen == 7 {
				details.RadioCfgLen = 2
			}
		} else {
			details.RadioCfgLen = 1
			if varLen == 2 || varLen == 6 {
				details.RadioCfgLen = 2
			}
		}
	}

	details.Length = details.RssiLen + details.SyncwordLen + details.RadioCfgLen + 3
	return details, nil
}

// getPhrLength determines the length of the PHR based on the protocol ID and radio configuration.
func getPhrLength(payload []byte, offset int, protocolID uint8, payloadLen int, radioCfgLen uint8) (int, int) {
	phrLen := 1
	if radioCfgLen > 0 {
		switch protocolID {
		case 1, 2, 5, 7, 8:
			if payloadLen-int(radioCfgLen)-1 < 0 {
				return phrLen, offset
			}
			radioCfgByte := payload[payloadLen-int(radioCfgLen)-1]
			if radioCfgByte&(0x40) != 0 {
				phrLen = 4
			} else if radioCfgByte&(0x80) != 0 {
				phrLen = 2
			} else {
				phrLen = 1
			}
		default:
			phrLen = 1
		}
	}

	// Check for garbage byte after HW Start
	if payload[offset] == 0x0b && protocolID == 7 {
		return phrLen, offset + 1
	}
	return phrLen, offset
}

func getCrc(protocolID uint8) int {
	switch protocolID {
	case 0, 1, 2, 4, 5: // Custom, EFR32 EmberPHY, Thread on RAIL, Connect on RAIL, ZigBee on RAIL (2-byte CRC)
		return 2
	case 3: // BLE (3-byte CRC)
		return 3
	case 6: // Z-Wave on RAIL (variable CRC length, -1 indicates variable)
		return -1
	case 7: // Wi-SUN (4-byte CRC)
		return 4
	default: // Unknown protocol (no CRC)
		return 0
	}
}

// Format the EFR32Message into a human-readable string.
func (msg *Efr32Message) Format() string {
	return fmt.Sprintf(
		"HW Start: 0x%02X\n"+
			"PHR: %X\n"+
			"HW End: 0x%02X\n"+
			"RSSI: %d dBm\n"+
			"Syncword: 0x%08X\n"+
			"RadioCfg: 0x%02X\n"+
			"RadioInfo: 0x%02X\n"+
			"Status: 0x%02X\n"+
			"AppendedInfo: 0x%02X\n"+
			"ProtocolID: %d\n"+
			"OTA Payload: %X",
		msg.HwStart, msg.Phr, msg.HwEnd, msg.Rssi, msg.Syncword, msg.RadioCfg, msg.RadioInfo, msg.Status, msg.AppendedInfo, msg.ProtocolID, msg.OtaPayload,
	)
}
