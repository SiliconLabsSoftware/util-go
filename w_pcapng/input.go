/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

// This file contains the toplevel API for reading in the PCAPNG data.

package w_pcapng

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

type PcapngInput struct {
	file           *os.File
	reader         *bufio.Reader
	isLittleEndian bool
}

// Flushes and closes the stream. After this operation, you should no longer write to it.
func (p *PcapngInput) Close() {
	if p.file != nil {
		p.file.Close()
	}
}

// Sets the byte order of the stream. Typically, you would want to call this
// only just before you write a new section header block. If you call this
// in the middle of outputting packets, you will get an inconsistent file.
func (p *PcapngInput) SetByteOrder(isLittleEndian bool) {
	p.isLittleEndian = isLittleEndian
}

// Shortcut for SetByteOrder(true)
func (p *PcapngInput) SetLittleEndian() {
	p.isLittleEndian = true
}

func (p *PcapngInput) ToggleEndianess() {
	p.isLittleEndian = !p.isLittleEndian
}

// Shortcut for SetByteOrder(false)
func (p *PcapngInput) SetBigEndian() {
	p.isLittleEndian = false
}

func (p *PcapngInput) NextBlock() (*PcapngBlock, error) {
	buffer := make([]byte, 8)
	_, err := io.ReadFull(p.reader, buffer)
	if err != nil {
		return nil, err
	}
	bo := ByteOrder(p.isLittleEndian)
	blockType := BlockType(bo.Uint32(buffer))

	var readAheadBuffer []byte
	var readAheadCount int

	if blockType == BT_SectionHeader {
		// Special logic for SectionHeader, because section header can flip endianess around.
		readAheadBuffer = make([]byte, 4)
		readAheadCount = 4
		_, err := io.ReadFull(p.reader, readAheadBuffer)
		if err != nil {
			return nil, err
		}
		bom := bo.Uint32(readAheadBuffer)
		if bom == ByteOrderMagic {
			// All good. We have a right endianess.
		} else if bom == ByteOrderMagicReversed {
			// We need to flip the endianess.
			p.ToggleEndianess()
			bo = ByteOrder(p.isLittleEndian)

		} else {
			return nil, errors.New(fmt.Sprintf("Byte order magic expected. Got: %08x\n", bom))
		}
	} else {
		readAheadCount = 0
	}

	blockTotalLength := bo.Uint32(buffer[4:])
	// Ok, we have blockType and total length. Now read the rest.

	remainingData := make([]byte, int(blockTotalLength)-readAheadCount-8)
	_, err = io.ReadFull(p.reader, remainingData)
	if err != nil {
		return nil, err
	}

	totalData := make([]byte, blockTotalLength)
	copy(totalData, buffer)
	if readAheadCount > 0 {
		copy(totalData[8:], readAheadBuffer)
	}
	copy(totalData[8+readAheadCount:], remainingData)

	return &PcapngBlock{isLittleEndian: p.isLittleEndian, raw: totalData}, nil
}

// Create a PCAPNG stream into a file, using buffered writing.
func ReadPcapNgFile(path string) (*PcapngInput, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	reader := bufio.NewReader(file)

	return &PcapngInput{file: file, reader: reader, isLittleEndian: true}, nil
}

// Create a PCAPNG stream into a buffer.
func ReadPcapNgBuffer(data []byte) *PcapngInput {

	reader := bufio.NewReader(bytes.NewReader(data))

	return &PcapngInput{file: nil, reader: reader, isLittleEndian: true}
}
