// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pcapng

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"os"
)

// Function that simply dumps the information from the pcapng file into a text form.
func PrintPcapDump(input string, output io.Writer) error {
	in, err := ReadPcapNgFile(input)
	if err != nil {
		return err
	}
	defer in.Close()

	cnt := 0
	for {
		block, err := in.NextBlock()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		blockType := block.BlockType()
		decodeData := block.Decode()
		s := fmt.Sprintf("[========= Begin Block %d: %v / %d bytes ", cnt, blockType.Name(), block.BodyLength())
		for len(s) < 79 {
			s = s + "="
		}
		s = s + "]"
		fmt.Fprintf(output, "%s\n", s)
		fmt.Fprintf(output, "%s\n", hex.Dump(block.Body()))
		fmt.Fprintln(output, "=== Decoding ===")
		fmt.Fprintln(output, decodeData.Format())

		s = fmt.Sprintf("[========= End Block %v ", cnt)
		for len(s) < 79 {
			s = s + "="
		}
		s = s + "]"
		fmt.Fprintf(output, "%s\n\n", s)
		cnt++
	}
	fmt.Fprintf(output, "Total block count: %v\n", cnt)
	return nil
}

// Print out a summary of the pcapng file.
func PrintPcapSummary(input string, output io.Writer) error {
	in, err := ReadPcapNgFile(input)
	if err != nil {
		return err
	}
	defer in.Close()

	blockMap := make(map[BlockType]int)
	var linkType LinkType = LT_Unknown
	cnt := 0
	for {
		block, err := in.NextBlock()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		blockType := block.BlockType()

		val, ok := blockMap[blockType]

		if ok {
			blockMap[blockType] = val + 1
		} else {
			blockMap[blockType] = 1
		}
		if blockType == BT_InterfaceDescription {
			db := block.Decode()
			linkType = LinkType(db[DecodedLinkType].(uint16))
		}

		cnt++
	}
	fmt.Fprintf(output, "Block count: %d\nBlock types:\n", cnt)
	for k, v := range blockMap {
		fmt.Fprintf(output, "  - %v: %d\n", k.Name(), v)
	}
	if linkType != 0 {
		fmt.Fprintf(output, "Link type: %s\n", linkType.Description())
	}
	return nil
}

// Convert PCAPNG file into a CSV representation.
func PcapngToCsv(input string, outputPath string) error {

	pcap, err := ReadPcapNgFile(input)
	if err != nil {
		return err
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}

	var timer float32 = 0.0

	for {
		pcap_block, err := pcap.NextBlock()
		if err != nil {
			break
		}

		if pcap_block.BlockType() == BT_EnhancedPacket {
			messageType := binary.LittleEndian.Uint16(pcap_block.Body()[30:32])
			if messageType == uint16(99) {
				sampleRate := binary.LittleEndian.Uint32(pcap_block.Body()[40:44])
				sampleBufferSize := binary.LittleEndian.Uint16(pcap_block.Body()[44:46])
				for j := 0; j < int(sampleBufferSize); j++ {
					_, err := file.Write([]byte(fmt.Sprintf("%v, %v\n", timer, math.Float32frombits(binary.LittleEndian.Uint32(pcap_block.Body()[(72+(j*4)):(72+(j*4)+4)])))))
					if err != nil {
						return err
					}
					timer += float32(sampleBufferSize) / float32(sampleRate)
				}
			}
		}
	}
	return nil
}
