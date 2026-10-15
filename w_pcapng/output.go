/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

// This file contains the toplevel API for writing out the pcapng data.

package w_pcapng

import (
	"bufio"
	"bytes"
	"os"
	"strings"
	"time"
)

type PcapngOutput struct {
	file           *os.File
	buffer         *bytes.Buffer
	writer         *bufio.Writer
	isLittleEndian bool
}

// Flushes and closes the stream. After this operation, you should no longer write to it.
func (p *PcapngOutput) Close() {
	p.writer.Flush()
	if p.file != nil {
		p.file.Close()
	}
}

// Returns raw bytes from the buffer, if this was a buffer-based stream. If not, it returns an empty array.
func (p *PcapngOutput) Bytes() []byte {
	if p.buffer != nil {
		return p.buffer.Bytes()
	} else {
		return []byte{}
	}
}

// Appends a block to the stream.
func (p *PcapngOutput) WriteBlock(block *PcapngBlock) error {
	_, err := p.writer.Write(block.raw)
	if err != nil {
		return err
	} else {
		return p.writer.Flush()
	}
}

// Sets the byte order of the stream. Typically, you would want to call this
// only just before you write a new section header block. If you call this
// in the middle of outputting packets, you will get an inconsistent file.
func (p *PcapngOutput) SetByteOrder(isLittleEndian bool) {
	p.isLittleEndian = isLittleEndian
}

// Shortcut for SetByteOrder(true)
func (p *PcapngOutput) SetLittleEndian() {
	p.isLittleEndian = true
}

// Shortcut for SetByteOrder(false)
func (p *PcapngOutput) SetBigEndian() {
	p.isLittleEndian = false
}

// Writes out the section header block, with given strings for options.
// Any option that is nil, will be omitted.
func (p *PcapngOutput) WriteSectionHeaderBlock(hardware string, osName string, applicationName string) error {
	opts := CreateOptions(p.isLittleEndian)

	opts.AddStringOption(Opt_shb_hardware, hardware)
	opts.AddStringOption(Opt_shb_os, osName)
	opts.AddStringOption(Opt_shb_userappl, applicationName)
	options := opts.Finalize()

	data := make([]byte, 16+len(options))
	bo := ByteOrder(p.isLittleEndian)
	bo.PutUint32(data, ByteOrderMagic)
	bo.PutUint16(data[4:], 1)
	bo.PutUint16(data[6:], 0)
	bo.PutUint64(data[8:], 0xFFFFFFFFFFFFFFFF)
	if len(options) > 0 {
		copy(data[16:], options)
	}
	b := CreateBlock(p.isLittleEndian, BT_SectionHeader, data)
	return p.WriteBlock(b)
}

// Writes out the interface description block. You need to have one of those if you want
// to write out packets. If the string data are empty strings, then they are not added to
func (p *PcapngOutput) WriteInterfaceDescriptionBlock(linkType LinkType, snapLen uint32, timeResolution TimeResolution, name string, description string) error {
	opts := CreateOptions(p.isLittleEndian)
	if len(name) > 0 {
		opts.AddStringOption(Opt_if_name, name)
	}
	if len(description) > 0 {
		opts.AddStringOption(Opt_if_description, description)
	}

	opts.AddUint8Option(Opt_if_tsresol, uint8(timeResolution))
	options := opts.Finalize()

	data := make([]byte, 8+len(options))
	bo := ByteOrder(p.isLittleEndian)
	bo.PutUint16(data, uint16(linkType))
	bo.PutUint16(data[2:], 0)
	bo.PutUint32(data[4:], snapLen)
	if len(options) > 0 {
		copy(data[8:], options)
	}
	b := CreateBlock(p.isLittleEndian, BT_InterfaceDescription, data)
	return p.WriteBlock(b)
}

// Creates a block. Low level function.
func (p *PcapngOutput) CreateBlock(blockType BlockType, data []byte) *PcapngBlock {
	l := len(data)
	paddingLength := paddingLength(l)
	totalLength := l + paddingLength + 12

	output := make([]byte, totalLength)
	bo := ByteOrder(p.isLittleEndian)

	bo.PutUint32(output, uint32(blockType))
	bo.PutUint32(output[4:], uint32(totalLength))
	copy(output[8:], data)
	pad(&output, totalLength-5, paddingLength)
	bo.PutUint32(output[totalLength-4:], uint32(totalLength))

	return &PcapngBlock{raw: output, isLittleEndian: p.isLittleEndian}
}

// Create a PCAPNG stream into a file, using buffered writing.
// If file exists, the data will be appended to it.
// If file does not exist, it will be created.
func OutputToPcapNgFile(path string, overwrite bool) (*PcapngOutput, error) {

	var file *os.File
	var err error

	// Check if the path is a Windows Pipe - this is used by Wireshark extcap on Windows
	if strings.HasPrefix(path, `\\.\pipe\`) {
		// Retry loop to wait for the pipe to be available
		for i := 0; i < 10; i++ {
			file, err = os.OpenFile(path, os.O_WRONLY, 0600)
			if err == nil {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
	} else {
		// Handle regular file output
		switch overwrite {
		case true:
			file, err = os.Create(path)
		default:
			file, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0664)
		}
	}

	if err != nil {
		return nil, err
	}

	writer := bufio.NewWriter(file)

	return &PcapngOutput{file: file, buffer: nil, writer: writer, isLittleEndian: true}, nil
}

// Create a PCAPNG stream into a buffer.
func CreatePcapNgBuffer() *PcapngOutput {
	var b bytes.Buffer

	writer := bufio.NewWriter(&b)

	return &PcapngOutput{file: nil, buffer: &b, writer: writer, isLittleEndian: true}
}
