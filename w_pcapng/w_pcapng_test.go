/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_pcapng

import (
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestSimpleBytes(t *testing.T) {
	test := []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99}
	pcap := CreatePcapNgBuffer()
	leBlock := pcap.CreateBlock(BT_Packet, test)
	pcap.SetBigEndian()
	beBlock := pcap.CreateBlock(BT_Packet, test)
	pcap.WriteBlock(leBlock)
	pcap.WriteBlock(beBlock)
	pcap.Close()
	a := pcap.Bytes()
	expected := "0200000018000000112233445566778899ffffff180000000000000200000018112233445566778899ffffff00000018"
	if expected != hex.EncodeToString(a) {
		t.Errorf("Did not retrieve the same bytes:\n%v\n%v\n", expected, hex.EncodeToString(a))
	}
}

func TestDltParsing(t *testing.T) {
	dlt, err := ResolveDltName("dch")
	if err != nil {
		t.Errorf("Can't resolve dch: %v\n", err)
	}
	if dlt != LT_SilabsDebugChannel {
		t.Errorf("Wrong mapping for dch.")
	}
}

func TestOptions(t *testing.T) {
	opts := CreateOptions(true)

	if len(opts.Finalize()) != 0 {
		t.Errorf("Empty options finalized should still be empty.")
	}

	opts = CreateOptions(true)
	opts.AddUint32Option(Opt_if_speed, 666)
	b := opts.Finalize()
	if len(b) != 12 {
		t.Errorf("Single 32-bit option with overhead should be 12 bytes.")
	}
}

// This test writes a file and then reads it back in
func TestSimpleFile(t *testing.T) {
	pd := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 0xAA}
	file, err := os.CreateTemp(os.TempDir(), "pcap-test-")
	if err != nil {
		t.Errorf("Could not create temporary file.")
	}

	defer os.Remove(file.Name())

	// Start the Pcapng writing
	p, err := OutputToPcapNgFile(file.Name(), false)
	if err != nil {
		t.Errorf("Could not create PCAPNG file.")
	}
	p.WriteSectionHeaderBlock("Test hardware", "Linux", "Wing unit test")
	p.WriteInterfaceDescriptionBlock(LT_SilabsDebugChannel, 99, TR_Nanoseconds, "Interface1", "Description of interface 1")
	time := 10000
	for i := 0; i < 10; i++ {
		pd[0] = byte(i)
		pd[len(pd)-1] = byte(i)
		p.WriteEnhancedPacketBlock(0, uint64(time+i), uint32(len(pd)), uint32(len(pd)), pd)
	}
	for i := 0; i < 10; i++ {
		pd[0] = byte(100 + i)
		pd[len(pd)-1] = byte(100 + i)
		p.WriteSimplePacketBlock(pd)
	}
	p.Close()

	// Now read it back in
	in, err := ReadPcapNgFile(file.Name())
	if err != nil {
		t.Errorf("Could not read a file.")
	}
	cnt := 0
	for {
		b, err := in.NextBlock()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				t.Error(err)
				break
			}
		}
		m := b.Decode()
		fmt.Printf("%d: ", cnt)
		fmt.Println(m)
		switch cnt {
		case 0:
			if b.BlockType() != BT_SectionHeader {
				t.Errorf("Expecting section header")
			}

		case 1:
			if b.BlockType() != BT_InterfaceDescription {
				t.Errorf("Expecting interface descriptions")
			}

		case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
			if b.BlockType() != BT_EnhancedPacket {
				t.Errorf("Expecting enhanced packet.")
			}
			pd := m[DecodedPacketData].([]byte)
			if len(pd) != 21 {
				t.Errorf("Expecting 21 bytes of payload")
			}
			if int(pd[0]) != (cnt - 2) {
				t.Errorf("Wrong byte in packet.")
			}

		case 12, 13, 14, 15, 16, 17, 18, 19, 20, 21:
			if b.BlockType() != BT_SimplePacket {
				t.Errorf("Expecting simple packet.")
			}
			pd := m[DecodedPacketData].([]byte)
			if len(pd) != 21 {
				t.Errorf("Expecting 21 bytes of payload")
			}
			if int(pd[0]) != (cnt + 88) {
				t.Errorf("Wrong byte in packet.")
			}
		}
		cnt++

		if m[DecodedType] == BT_EnhancedPacket && m[DecodedTypeDescription] != "Enhanced Packet" {
			t.Errorf("Wrong description")
		}
	}
	if cnt != 22 {
		t.Errorf("Expecting 22 blocks.")
	}

}
