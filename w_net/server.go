// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_net

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type PortAndListener struct {
	Port     int
	Listener *net.Listener
}

type SimAdapter struct {
	Ports map[string]*PortAndListener
}

func NewSimAdapter() *SimAdapter {
	return &SimAdapter{
		Ports: make(map[string]*PortAndListener),
	}
}

// Taking a range of ports, it find the first one available and creates a server socket on it.
func OpenServerOnNextAvailablePort(startPort int, endPort int) (*PortAndListener, error) {
	var portAndListener PortAndListener
	var port = startPort
	for {
		listener, err := net.Listen("tcp", "localhost:"+strconv.Itoa(port))
		if err != nil {
			// Try next one.
			port++
			if port > endPort {
				return nil, fmt.Errorf("failed to find any available port within range %d - %d", startPort, endPort)
			}
			continue
		} else {
			// Found a good port.
			portAndListener.Port = port
			portAndListener.Listener = &listener
			return &portAndListener, nil
		}
	}
}

// DetermineAdapterDiscoveryFile picks a new discovery file path under adapterDir (e.g. SDM's
// ".adapter" directory). It creates adapterDir if needed.
func DetermineAdapterDiscoveryFile(adapterDir string, prefix string) (string, error) {
	err := os.MkdirAll(adapterDir, 0755)
	if err != nil {
		return "", fmt.Errorf("could not create adapter directory: %w", err)
	}
	cnt := 0
	var statusFile string
	for {
		statusFile = filepath.Join(adapterDir, fmt.Sprintf("%s.%d", prefix, cnt))
		cnt++
		_, err := os.Stat(statusFile)
		if err == nil {
			continue
		} else {
			break
		}
	}
	return statusFile, nil
}

func WriteAdapterDiscoveryFile(adapterTypeName string, file string, server *SimAdapter, firmwareVersion string, proposedId string) (string, error) {
	return WriteAdapterDiscoveryFileWithHardware(adapterTypeName, file, server, firmwareVersion, proposedId, nil, nil)
}

func WriteAdapterDiscoveryFileWithHardware(adapterTypeName string, file string, server *SimAdapter, firmwareVersion string, proposedId string, boards []string, parts []string) (string, error) {
	m := map[string]interface{}{}
	m["type"] = adapterTypeName
	if len(firmwareVersion) > 0 {
		m["firmwareVersion"] = firmwareVersion
		m["firmwareBuild"] = time.Now().Format(time.RFC3339)
	}
	for k, v := range server.Ports {
		m[k+"Port"] = v.Port
	}
	if len(proposedId) > 0 {
		m["id"] = proposedId
	}

	if len(boards) > 0 {
		m["board"] = boards
	}
	if len(parts) > 0 {
		m["part"] = parts
	}

	bytes, err := json.MarshalIndent(&m, "", "  ")
	if err != nil {
		return "", err
	}
	err = os.WriteFile(file, bytes, 0644)
	if err != nil {
		return "", err
	}

	var p string
	if len(proposedId) > 0 {
		p = proposedId
	} else {
		p = filepath.Base(file)
	}
	return p, nil
}
