/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

// This file contains the toplevel API for writing out packet data.

package w_pcapng

import "fmt"

// This is the main switch function to write an enhanced packet. The link type is specified, and has to be one of the
// supported link types.
func (pcap *PcapngOutput) WriteEnhancedPacketForLinkType(linkType LinkType, interfaceId uint32, timestamp uint64, captureLength uint32, originalLength uint32, payload []byte) error {
	switch linkType {
	case LT_SilabsDebugChannel:
		return pcap.WriteEnhancedPacketBlock(interfaceId, timestamp, captureLength, originalLength, payload)
	case LT_FifteenFourWithFCS:
		return nil
	case LT_FifteenFourNoFCS:
		return pcap.Write154PacketBlock(interfaceId, timestamp, captureLength, originalLength, payload)
	case LT_FifteenFourTAP:
		return pcap.Write154TAPPacketBlock(interfaceId, timestamp, captureLength, originalLength, payload)
	default:
		return fmt.Errorf("unsupported link type %d for writing enhanced packet", linkType)
	}
}

// Writes a simple packet block into the stream. Note that the simple packet block has no timestamp, so don't use this
// if you need to preserve timestamps.
func (p *PcapngOutput) WriteSimplePacketBlock(packetData []byte) error {
	l := len(packetData)
	paddingLength := paddingLength(l)

	data := make([]byte, l+paddingLength+4)
	bo := ByteOrder(p.isLittleEndian)
	bo.PutUint32(data, uint32(l))
	copy(data[4:], packetData)
	pad(&data, l+paddingLength+3, paddingLength)

	b := CreateBlock(p.isLittleEndian, BT_SimplePacket, data)

	return p.WriteBlock(b)
}

func (p *PcapngOutput) Write154PacketBlock(interfaceId uint32, timestamp uint64, capturedPacketLength uint32, originalPacketLength uint32, otaPacket []byte) error {

	l := len(otaPacket)
	paddingLength := paddingLength(l)
	totalPacketLength := l + paddingLength
	totalLength := totalPacketLength + 20 // 20 for enhanced packet stuff

	data := make([]byte, totalLength)

	bo := ByteOrder(p.isLittleEndian)
	// Regular enhanced packet stuff.
	bo.PutUint32(data, interfaceId)
	bo.PutUint32(data[4:], uint32(timestamp>>32))
	bo.PutUint32(data[8:], uint32(timestamp&0x00000000FFFFFFFF))
	bo.PutUint32(data[12:], capturedPacketLength)
	bo.PutUint32(data[16:], originalPacketLength)

	// And now the packet
	copy(data[20:], otaPacket)
	pad(&data, totalLength-1, paddingLength)
	b := CreateBlock(p.isLittleEndian, BT_EnhancedPacket, data)
	return p.WriteBlock(b)
}

// Writes out a packet using the 154 TAP dlt scheme.
func (p *PcapngOutput) Write154TAPPacketBlock(interfaceId uint32, timestamp uint64, capturedPacketLength uint32, originalPacketLength uint32, otaPacket []byte) error {

	l := len(otaPacket)
	paddingLength := paddingLength(l)
	totalPacketLength := l + paddingLength
	totalLength := totalPacketLength + 4 + 20 // 4 for TAP header, 8 for FCS TLV, 20 for enhanced packet stuff

	data := make([]byte, totalLength)

	bo := ByteOrder(p.isLittleEndian)
	// Regular enhanced packet stuff.
	bo.PutUint32(data, interfaceId)
	bo.PutUint32(data[4:], uint32(timestamp>>32))
	bo.PutUint32(data[8:], uint32(timestamp&0x00000000FFFFFFFF))
	bo.PutUint32(data[12:], capturedPacketLength+4)
	bo.PutUint32(data[16:], originalPacketLength+4)

	// Now TAP header
	bo.PutUint16(data[20:], 0)
	bo.PutUint16(data[22:], 4) // total length of header + TLV

	/*// Write out FCS type TLV
	bo.PutUint16(data[24:], 0)
	bo.PutUint16(data[26:], 1)
	data[28] = 2 // 32-bit CRC
	data[29] = 0
	data[30] = 0
	data[31] = 0*/

	// And now the packet
	copy(data[24:], otaPacket)
	pad(&data, totalLength-1, paddingLength)
	b := CreateBlock(p.isLittleEndian, BT_EnhancedPacket, data)
	return p.WriteBlock(b)
}

// Writes an enhanced packet block.
func (p *PcapngOutput) WriteEnhancedPacketBlock(interfaceId uint32, timestamp uint64, capturedPacketLength uint32, originalPacketLength uint32, packetData []byte) error {
	options := make([]byte, 0)

	l := len(packetData)
	paddingLength := paddingLength(l)
	totalPacketLength := l + paddingLength
	totalLength := totalPacketLength + 20 + len(options)

	data := make([]byte, totalLength)
	bo := ByteOrder(p.isLittleEndian)
	bo.PutUint32(data, interfaceId)
	bo.PutUint32(data[4:], uint32(timestamp>>32))
	bo.PutUint32(data[8:], uint32(timestamp&0x00000000FFFFFFFF))
	bo.PutUint32(data[12:], capturedPacketLength)
	bo.PutUint32(data[16:], originalPacketLength)
	copy(data[20:], packetData)
	pad(&data, totalLength-len(options)-1, paddingLength)
	b := CreateBlock(p.isLittleEndian, BT_EnhancedPacket, data)
	return p.WriteBlock(b)
}
