/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_dch

import (
	"bytes"
	"fmt"
	"testing"
)

func TestSimpleFormat(t *testing.T) {
	testLength := 20
	a, err := CreateDebugMessage(2, 0, 12, 1, []byte{1, 2, 4, 5, 6, 7, 8, 9, 10})
	if err != nil {
		t.Errorf("Creating debug message:%v", err)
	}
	b := a.Format()
	if len(b) < testLength {
		t.Errorf("Format error: %v", b)
	}
	raw := a.Raw()
	framed := a.Framed()

	if len(raw) != testLength {
		t.Errorf("Invalid length: %v, expecting %v.", len(raw), testLength)
	}
	if len(framed) != testLength+4 {
		t.Errorf("Invalid length: %v, expecting %v.", len(framed), testLength+4)
	}
}

func TestFraming(t *testing.T) {
	l := 10
	raw := make([]byte, l)
	for i := 0; i < l; i++ {
		raw[i] = byte(i)
	}

	a, err := CreateDebugMessage(3, 0, 12, 1, raw)
	if err != nil {
		t.Errorf("Can't create debug message.")
	}

	if len(a.Raw()) != 18+l {
		t.Errorf("The raw array is not of the right length.")
	}

	f := a.Framed()
	if len(f) != l+18+4 {
		t.Errorf("Framed array is not of the right length")
	}

	dm2, err := DeframeDebugMessage(f)

	if err != nil {
		t.Errorf("Deframing: %v", err)
	} else if len(dm2.Raw()) != l+18 {
		t.Error("The raw array of deframed message is not of the right length.")
	}
}

func TestStructuredDebugMessage(t *testing.T) {
	payload := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}
	d, err := CreateDebugMessage(3, 12345, 13, 10, payload)
	if err != nil {
		t.Error(err.Error())
	}
	if d.Version() != 3 {
		t.Errorf("Wrong version: %d", d.Version())
	}
	if d.Timestamp() != 12345 {
		t.Errorf("Wrong time: %d", d.Timestamp())
	}
	if d.Type() != 13 {
		t.Errorf("Wrong type: %d", d.Type())
	}
	if d.Sequence() != 10 {
		t.Errorf("Wrong sequence: %d", d.Sequence())
	}
	if !bytes.Equal(d.Payload(), payload) {
		t.Errorf("Wrong payload: %v", d.Payload())
	}
}

func TestNegativeCases(t *testing.T) {
	payload := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}
	d, err := DeframeDebugMessage(payload)
	if err == nil {
		t.Errorf("Function should fail!")
	}
	if d != nil {
		t.Errorf("Function should return nil.")
	}
}

func TestVersion3DebugMessage(t *testing.T) {
	d, err := CreateDebugMessage(3, 22, 45, 16, []byte{1, 2, 3, 4, 5})
	fmt.Println(d.Raw())
	if err != nil {
		t.Error("Could not create debug message.")
	}
	if d.Version() != 3 {
		t.Errorf("Wrong version: %v\n", d.Version())
	}
	if d.Timestamp() != 22 {
		t.Errorf("Wrong timestamp: %v\n", d.Timestamp())
	}
	if d.Type() != 45 {
		t.Errorf("Wrong type: %v\n", d.Type())
	}
	if d.Sequence() != 16 {
		t.Errorf("Wrong sequence: %v\n", d.Sequence())
	}
	if len(d.Payload()) != 5 {
		t.Error("Wrong length.")
	}
}

func TestVersion2DebugMessage(t *testing.T) {
	d, err := CreateDebugMessage(2, 22, 45, 16, []byte{1, 2, 3, 4, 5})
	fmt.Println(d.Raw())
	if err != nil {
		t.Error("Could not create debug message.")
	}
	if d.Version() != 2 {
		t.Errorf("Wrong version: %v\n", d.Version())
	}
	if d.Timestamp() != 22 {
		t.Errorf("Wrong timestamp: %v\n", d.Timestamp())
	}
	if d.Type() != 45 {
		t.Errorf("Wrong type: %v\n", d.Type())
	}
	if d.Sequence() != 16 {
		t.Errorf("Wrong sequence: %v\n", d.Sequence())
	}
	if len(d.Payload()) != 5 {
		t.Error("Wrong length.")
	}
}

func TestVersion2And3Timestamps(t *testing.T) {
	for a := uint64(1); a < 0xAFFFFFFFFFFFFFFF; a *= 0xFF {
		d3, err := CreateDebugMessage(3, a, 45, 16, []byte{1, 2, 3, 4, 5})
		if err != nil {
			t.Error("Could not create debug message.")
		}
		d2, err := CreateDebugMessage(2, a, 45, 16, []byte{1, 2, 3, 4, 5})
		if err != nil {
			t.Error("Could not create debug message.")
		}
		if d2.Timestamp() != a && a < 0xFFFFFFFFFFFF {
			// version 2 has only 48 bits
			t.Errorf("Wrong timestamp: %v", d2.Timestamp())
		}
		if d3.Timestamp() != a {
			// version 3 is full 64 bits
			t.Errorf("Wrong timestamp: %v", d3.Timestamp())
		}
	}
}

func TestCurrentMessage(t *testing.T) {
	d, err := CreateCurrentDebugMessage(45, 16, []byte{1, 2, 3, 4, 5})
	if err != nil {
		t.Error("Could not create debug message.")
	}
	if d.Version() != DCH_VERSION_3 {
		t.Errorf("Wrong version: %v\n", d.Version())
	}
}
