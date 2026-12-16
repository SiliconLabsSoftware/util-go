// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_net

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNewSimAdapter(t *testing.T) {
	adapter := NewSimAdapter()
	if adapter.Ports == nil || len(adapter.Ports) != 0 {
		t.Fatalf("Ports = %#v", adapter.Ports)
	}
}

func TestOpenServerOnNextAvailablePort(t *testing.T) {
	held, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	occupied := held.Addr().(*net.TCPAddr).Port

	_, err = OpenServerOnNextAvailablePort(occupied, occupied)
	if err == nil || !strings.Contains(err.Error(), strconv.Itoa(occupied)) {
		t.Fatalf("occupied range error = %v", err)
	}

	opened, err := OpenServerOnNextAvailablePort(occupied, occupied+20)
	if err != nil {
		t.Fatal(err)
	}
	defer (*opened.Listener).Close()
	if opened.Port <= occupied || opened.Port > occupied+20 {
		t.Fatalf("port = %d, occupied = %d", opened.Port, occupied)
	}
}

func TestDetermineAdapterDiscoveryFile(t *testing.T) {
	dir := t.TempDir()
	first, err := DetermineAdapterDiscoveryFile(dir, "sim")
	if err != nil {
		t.Fatal(err)
	}
	if first != filepath.Join(dir, "sim.0") {
		t.Fatalf("first = %s", first)
	}
	if err := os.WriteFile(first, []byte("taken"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sim.1"), []byte("taken"), 0644); err != nil {
		t.Fatal(err)
	}
	next, err := DetermineAdapterDiscoveryFile(dir, "sim")
	if err != nil {
		t.Fatal(err)
	}
	if next != filepath.Join(dir, "sim.2") {
		t.Fatalf("next = %s", next)
	}
}

func TestWriteAdapterDiscoveryFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sim.0")
	server := NewSimAdapter()
	server.Ports["admin"] = &PortAndListener{Port: 4400}

	id, err := WriteAdapterDiscoveryFileWithHardware("sim", file, server, "1.2.3", "adapter-1", []string{"brd4180a"}, []string{"efr32"})
	if err != nil {
		t.Fatal(err)
	}
	if id != "adapter-1" {
		t.Fatalf("id = %q", id)
	}

	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["type"] != "sim" || got["id"] != "adapter-1" || got["firmwareVersion"] != "1.2.3" {
		t.Fatalf("discovery = %#v", got)
	}
	if got["adminPort"] != float64(4400) {
		t.Fatalf("adminPort = %#v", got["adminPort"])
	}
	if _, err := time.Parse(time.RFC3339, got["firmwareBuild"].(string)); err != nil {
		t.Fatalf("firmwareBuild = %#v: %v", got["firmwareBuild"], err)
	}
	boards, _ := got["board"].([]any)
	parts, _ := got["part"].([]any)
	if len(boards) != 1 || boards[0] != "brd4180a" || len(parts) != 1 || parts[0] != "efr32" {
		t.Fatalf("hardware = %#v %#v", got["board"], got["part"])
	}
}

func TestWriteAdapterDiscoveryFileUsesFileNameWithoutOptionalFields(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sim.4")
	id, err := WriteAdapterDiscoveryFile("sim", file, NewSimAdapter(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if id != "sim.4" {
		t.Fatalf("id = %q", id)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"firmwareVersion", "firmwareBuild", "id", "board", "part"} {
		if _, ok := got[key]; ok {
			t.Fatalf("unexpected %s in %#v", key, got)
		}
	}
	if got["type"] != "sim" {
		t.Fatalf("type = %#v", got["type"])
	}
}
