/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

// Decoding for the blocks

package w_pcapng

// Global
const DecodedType = "block-type"
const DecodedTypeDescription = "block-type-description"
const DecodedTotalLength = "block-total-length"
const DecodedBodyLength = "block-body-length"

// Section header
const DecodedEndianess = "endianness"
const DecodedMajorVersion = "major-version"
const DecodedMinorVersion = "minor-version"
const DecodedSectionLength = "section-length"

// Inderface description
const DecodedLinkType = "link-type"
const DecodedSnapLen = "snap-len"

// Enhanced packet
const DecodedInterfaceId = "interface-id"
const DecodedTimestamp = "timestamp"
const DecodedCapturePacketLength = "capture-packet-length"
const DecodedOriginalPacketLength = "original-packet-length"
const DecodedPacketData = "packet-data"

// This method takes a raw block, and analyzes it into a map
// of string-value pairs.
func (b *PcapngBlock) Decode() DecodedBlock {
	m := make(DecodedBlock)
	m[DecodedType] = b.BlockType()
	m[DecodedTypeDescription] = b.BlockType().Name()
	m[DecodedTotalLength] = b.BlockLength()
	m[DecodedBodyLength] = b.BodyLength()

	switch b.BlockType() {

	case BT_SectionHeader:
		m[DecodedMajorVersion] = b.ReadUint16(12)
		m[DecodedMinorVersion] = b.ReadUint16(14)
		if b.isLittleEndian {
			m[DecodedEndianess] = "little-endian"
		} else {
			m[DecodedEndianess] = "big-endian"
		}
		m[DecodedSectionLength] = b.ReadUint64(16)

	case BT_InterfaceDescription:
		m[DecodedLinkType] = b.ReadUint16(8)
		m[DecodedSnapLen] = b.ReadUint16(12)

	case BT_EnhancedPacket:
		m[DecodedInterfaceId] = b.ReadUint32((8))
		m[DecodedTimestamp] = uint64(b.ReadUint32(12))<<32 + uint64(b.ReadUint32(16))
		len := b.ReadUint32(20)
		m[DecodedCapturePacketLength] = len
		m[DecodedOriginalPacketLength] = b.ReadUint32(24)
		m[DecodedPacketData] = b.Body()[20 : 20+len]

	case BT_SimplePacket:
		len := b.ReadUint32(8)
		m[DecodedCapturePacketLength] = len
		m[DecodedPacketData] = b.Body()[4 : 4+len]

	case BT_NameResolution:

	case BT_InterfaceStatistics:

	case BT_SystemdJournal:

	case BT_DecryptionSecrets:

	case BT_Packet:

	default:

	}
	return m
}
