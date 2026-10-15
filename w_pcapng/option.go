/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

// Options are what can be attached to the messages in blocks

package w_pcapng

import "bytes"

// General options valid for all packet blocks
const Opt_endofopt uint16 = 0
const Opt_comment uint16 = 1

// Section header block options
const Opt_shb_hardware uint16 = 2
const Opt_shb_os uint16 = 3
const Opt_shb_userappl uint16 = 4

// Interface description block options
const Opt_if_name uint16 = 2
const Opt_if_description uint16 = 3
const Opt_if_IPv4addr uint16 = 4
const Opt_if_IPv6addr uint16 = 5
const Opt_if_MACaddr uint16 = 6
const Opt_if_EUIaddr uint16 = 7
const Opt_if_speed uint16 = 8
const Opt_if_tsresol uint16 = 9
const Opt_if_tzone uint16 = 10
const Opt_if_filter uint16 = 11
const Opt_if_os uint16 = 12
const Opt_if_fcslen uint16 = 13
const Opt_if_tsoffset uint16 = 14
const Opt_if_hardware uint16 = 15
const Opt_if_txspeed uint16 = 16
const Opt_if_rxspeed uint16 = 17

// Enhanced packet block options
const Opt_epb_flags uint16 = 2
const Opt_epb_hash uint16 = 3
const Opt_epb_dropcount uint16 = 4
const Opt_epb_packetid uint16 = 5
const Opt_epb_queue uint16 = 6
const Opt_epb_verict uint16 = 7

// Custom option that is a UTF-8 string and can be copied is marked with this option code
const Opt_custom_string_can_copy uint16 = 0x0BAC

// Custom option that is a binary and can be copied is marked with this option code
const Opt_custom_binary_can_copy uint16 = 0x0BAD

// Custom option that is a UTF-8 string and MUST NOT be copied is marked with this option code
const Opt_custom_string_no_copy uint16 = 0x4BAC

// Custom option that is a binary and MUST NOT be copied is marked with this option code
const Opt_custom_binary_no_copy uint16 = 0x4BAD

type PcapngOption struct {
	raw            *bytes.Buffer
	isLittleEndian bool
}

// Adds the endofopt marker and returns the resulting byte array
func (o *PcapngOption) Finalize() []byte {
	// end of opt marker is all zeroes, but only add it if there was any data here.
	if o.raw.Len() > 0 {
		o.raw.Write([]byte{0, 0, 0, 0})
	}
	return o.raw.Bytes()
}

// Adds a string option to the list of options. If passed string is empty, then skip it.
func (o *PcapngOption) AddStringOption(optionType uint16, optionData string) {
	// No data, we do nothing.
	if len(optionData) == 0 {
		return
	}

	if len(optionData) > 0xFFFF {
		panic("You can't use string with length larger than uint16.")
	}

	optionBytes := []byte(optionData)
	l := len(optionBytes)
	paddingLength := paddingLength(l)

	data := make([]byte, l+paddingLength+4)
	bo := ByteOrder(o.isLittleEndian)

	bo.PutUint16(data, optionType)
	bo.PutUint16(data[2:], uint16(l))
	copy(data[4:], optionBytes)
	pad(&data, l+paddingLength+3, paddingLength)
	o.raw.Write(data)
}

// Adds an uint32 based option.
func (o *PcapngOption) AddUint32Option(optionType uint16, optionValue uint32) {
	data := make([]byte, 8)
	bo := ByteOrder(o.isLittleEndian)
	bo.PutUint16(data, optionType)
	bo.PutUint16(data[2:], 4)
	bo.PutUint32(data[4:], optionValue)
	o.raw.Write(data)
}

// Adds an uint32 based option.
func (o *PcapngOption) AddUint32CustomOption(optionType uint16, privateEntepriseNumber uint32, optionValue uint32) {
	data := make([]byte, 12)
	bo := ByteOrder(o.isLittleEndian)
	bo.PutUint16(data, optionType)
	bo.PutUint16(data[2:], 8)
	bo.PutUint32(data[4:], privateEntepriseNumber)
	bo.PutUint32(data[8:], optionValue)
	o.raw.Write(data)
}

func (o *PcapngOption) AddUint8Option(optionType uint16, optionValue uint8) {
	data := make([]byte, 8)
	bo := ByteOrder(o.isLittleEndian)
	bo.PutUint16(data, optionType)
	bo.PutUint16(data[2:], 1)
	data[4] = optionValue
	data[5] = 0xff
	data[6] = 0xff
	data[7] = 0xff
	o.raw.Write(data)
}

func (o *PcapngOption) AddUint8CustomOption(optionType uint16, privateEntepriseNumber uint32, optionValue uint8) {
	data := make([]byte, 12)
	bo := ByteOrder(o.isLittleEndian)
	bo.PutUint16(data, optionType)
	bo.PutUint16(data[2:], 5)
	bo.PutUint32(data[4:], privateEntepriseNumber)
	data[8] = optionValue
	data[9] = 0xff
	data[10] = 0xff
	data[11] = 0xff
	o.raw.Write(data)
}

// Short options are saved: 2 bytes for type, 2 bytes for value, so they just add another uint32
// This is using the Silicon Labs PEN, which is automatically inserted.
// See: https://www.ietf.org/archive/id/draft-tuexen-opsawg-pcapng-03.html#name-custom-options
func (o *PcapngOption) AddSilabsShortOption(silabsOptionType uint16, silabsOptionValue uint16) {
	data := make([]byte, 12)
	bo := ByteOrder(o.isLittleEndian)
	bo.PutUint16(data, Opt_custom_binary_can_copy)
	bo.PutUint16(data[2:], 8)
	bo.PutUint32(data[4:], SiliconLabsPEN)
	bo.PutUint16(data[8:], silabsOptionType)
	bo.PutUint16(data[10:], silabsOptionValue)
	o.raw.Write(data)
}

// Creates the options structure.
func CreateOptions(isLittleEndian bool) *PcapngOption {
	return &PcapngOption{isLittleEndian: isLittleEndian, raw: bytes.NewBuffer([]byte{})}
}
