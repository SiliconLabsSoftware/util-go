// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pcapng

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"path/filepath"

	"fmt"
	"github.com/SiliconLabsSoftware/util-go/w_dch"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/SiliconLabsSoftware/util-go/w_isd"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Entry point for command line. output file should not exist and will be overwritten.
type InputType int

const (
	INPUT_TYPE_NOT_EXIST     InputType = iota
	INPUT_TYPE_UNKNOWN                 = iota
	INPUT_TYPE_ISD                     = iota
	INPUT_TYPE_LOG_NA                  = iota
	INPUT_TYPE_LOG_SIMULATOR           = iota
	INPUT_TYPE_PCAPNG                  = iota
)

func (inputType *InputType) Name() string {
	switch *inputType {
	case INPUT_TYPE_NOT_EXIST:
		return "Non-existent file"
	case INPUT_TYPE_ISD:
		return "Network Analyzer ISD file"
	case INPUT_TYPE_LOG_NA:
		return "Network Analyzer individual log file"
	case INPUT_TYPE_LOG_SIMULATOR:
		return "Simulator log file"
	case INPUT_TYPE_PCAPNG:
		return "PcapNG File Format"
	}
	return "Unknown file type"
}

func PcapConvert(linkType LinkType, input string, inputFileType string, output string, noEmoji bool) error {

	devices := make(map[string]int) // This is a map that contains different input devices. We need to collect these, so that pcapng can create appropriate blocks

	var inputType InputType
	switch inputFileType {
	case "auto":
		inputType = DetectInputTypeByPath(input)
	case "isd":
		inputType = INPUT_TYPE_ISD
	case "log":
		// We simply detect input as if it's AUTO and then blow up if it's not SIMULATOR or NA log file. A bit silly....
		inputType = DetectInputTypeByPath(input)
		if inputType != INPUT_TYPE_LOG_NA && inputType != INPUT_TYPE_LOG_SIMULATOR {
			return fmt.Errorf("file %v is not a valid log file", input)
		}
	default:
		return fmt.Errorf("unknown file type: %v", inputFileType)
	}

	fmt.Printf("%s Input: %v (%v)\n%s Output: %v\n", w_go.EmojiPointLeft.Emoji(noEmoji), input, inputType.Name(), w_go.EmojiPointRight.Emoji(noEmoji), output)

	switch inputType {

	case INPUT_TYPE_NOT_EXIST:
		return fmt.Errorf("input file %v does not exist", input)

	case INPUT_TYPE_UNKNOWN:
		return fmt.Errorf("could not detect file type for %v. Use the --file-type switch to specify type", input)

	case INPUT_TYPE_PCAPNG:
		copiedBlocks, convertedBlocks, err := convertSilabsPcapngFileToPcapngFile(input, output, linkType, noEmoji)
		if err != nil {
			return err
		}
		fmt.Printf("%v Done, %d packets copied and %d packets converted from PcapNG file.\n", w_go.EmojiThumbsUp.Emoji(noEmoji), copiedBlocks, convertedBlocks)

	case INPUT_TYPE_ISD:
		cnt, err := convertIsdFileToPcapngFile(linkType, input, output, devices, noEmoji)
		if err != nil {
			return err
		}
		fmt.Printf("%v Done, %d packets converted from ISD file.\n", w_go.EmojiThumbsUp.Emoji(noEmoji), cnt)

	case INPUT_TYPE_LOG_NA, INPUT_TYPE_LOG_SIMULATOR:
		cnt, err := convertLogFileToPcapngFile(inputType, linkType, input, output, true, devices, noEmoji)
		if err != nil {
			return err
		}
		fmt.Printf("%v Done, %d packets converted from log file.\n", w_go.EmojiThumbsUp.Emoji(noEmoji), cnt)

	}

	return nil
}

// Entry point for filtering
func PcapFilter(input string, output string, dchMessageType uint16) error {
	pcapInput, err := ReadPcapNgFile(input)
	if err != nil {
		return err
	}
	defer pcapInput.Close()

	pcapOutput, err := OutputToPcapNgFile(output, true)
	if err != nil {
		return err
	}
	defer pcapOutput.Close()

	var interfaceID uint32 = 0
	linkTypes := make(map[uint32]LinkType)

	for {
		pcapBlock, err := pcapInput.NextBlock()
		if err != nil {
			break
		}
		switch blockType := pcapBlock.BlockType(); blockType {
		case BT_InterfaceDescription:
			linkType := LinkType(binary.LittleEndian.Uint16(pcapBlock.Body()[0:2]))
			linkTypes[interfaceID] = linkType
			err := pcapOutput.WriteBlock(pcapBlock)
			if err != nil {
				return err
			}
		case BT_EnhancedPacket:
			messageType := binary.LittleEndian.Uint16(pcapBlock.Body()[30:32])
			id := binary.LittleEndian.Uint32(pcapBlock.Body()[0:4])
			linkType := linkTypes[id]
			if messageType == dchMessageType && linkType == LT_SilabsDebugChannel {
				err := pcapOutput.WriteBlock(pcapBlock)
				if err != nil {
					return err
				}
			}
		default:
			err := pcapOutput.WriteBlock(pcapBlock)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func DetectInputTypeByTextContent(textContent string) InputType {
	if strings.HasPrefix(textContent, "# (c) Ember - InSight Desktop") {
		return INPUT_TYPE_LOG_NA
	} else if strings.Contains(textContent, "] [") && strings.Contains(textContent, " SIM ") {
		return INPUT_TYPE_LOG_SIMULATOR
	} else {
		return INPUT_TYPE_UNKNOWN
	}
}

func DetectInputTypeByPath(input string) InputType {
	if !w_go.PathExists(input) {
		return INPUT_TYPE_NOT_EXIST
	}

	contentType, buff, err := w_go.DetectContentType(input)
	if err != nil {
		return INPUT_TYPE_UNKNOWN
	}

	if contentType == "application/zip" {
		return INPUT_TYPE_ISD
	} else if strings.Contains(contentType, "text/plain") {
		startOfFile := string(buff)
		return DetectInputTypeByTextContent(startOfFile)
	} else if strings.Contains(contentType, "octet-stream") {
		// These are general binary files.
		// We mostlyjust support PCAPNG here.
		in, err := ReadPcapNgFile(input)
		if err != nil {
			return INPUT_TYPE_UNKNOWN
		} else {
			defer in.Close()
			return INPUT_TYPE_PCAPNG
		}
	} else {
		return INPUT_TYPE_UNKNOWN
	}
}

// Converts an ISD file to a PCAPNG file.
func convertIsdFileToPcapngFile(linkType LinkType, input string, output string, devices map[string]int, noEmoji bool) (int, error) {

	ii, err := w_isd.OpenIsdFile(input)
	if err != nil {
		return 0, err
	}
	defer w_isd.CloseIsdFile(ii)

	cnt := 0
	cntx := 0

	// Convert each individual segment.
	createSectionHeader := true
	for _, s := range ii.Segments {
		path := filepath.Join(ii.TempDir, s.FileName)
		cntx, err = convertLogFileToPcapngFile(INPUT_TYPE_LOG_NA, linkType, path, output, createSectionHeader, devices, noEmoji)
		if err != nil {
			return 0, err
		}
		cnt += cntx
		createSectionHeader = false
	}

	return cnt, nil
}

// Converts the *.log file to pcapng file. It can be either the NA style log file, or the simulator log file. The inputType argument is used to determine the format.
func convertLogFileToPcapngFile(inputType InputType, linkType LinkType, input string, output string, writeSectionHeader bool, devices map[string]int, noEmoji bool) (int, error) {

	readFile, err := os.Open(input)
	if err != nil {
		return 0, err
	}
	defer readFile.Close()

	pcap, err := OutputToPcapNgFile(output, writeSectionHeader)
	if err != nil {
		return 0, err
	}
	defer pcap.Close()

	//TODO: we are not writing SHB when we have to. If overwrite is false, and the file doesn't exist we have to do this.
	if writeSectionHeader {
		pcap.WriteSectionHeaderBlock(runtime.GOARCH, runtime.GOOS, "wing")
	}

	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)
	var mode InputType = inputType
	cnt := 0

nextLine:
	for fileScanner.Scan() {
		line := fileScanner.Text()
		switch mode {

		case INPUT_TYPE_UNKNOWN:
			mode = DetectInputTypeByTextContent(line)
			fmt.Printf("%v WARNING: unknown type. Using line to detect: %v\n", w_go.EmojiWarning.Emoji(noEmoji), line)
			continue nextLine

		case INPUT_TYPE_LOG_SIMULATOR:
			// Simulator log file: radio-info.log
			s := strings.Split(line, "] [")

			header := strings.TrimPrefix(s[0], "[")
			headerSplit := strings.Split(header, " ")

			device := headerSplit[1]
			timestamp, err := strconv.ParseFloat(headerSplit[0], 64)
			if err != nil {
				fmt.Printf("%v WARNING: can't parse timestamp: %v\n", w_go.EmojiWarning.Emoji(noEmoji), headerSplit[0])
				continue nextLine
			}
			var timestamp_uint uint64
			var payloadLen uint32
			var decodedPayload []byte

			timestamp_uint = uint64(timestamp)
			payload := strings.ReplaceAll(strings.TrimSuffix(s[1], "]"), " ", "")

			// NOTE: We should make sure all these "other" type of events are properly converted if  link type is DCH.
			// For now, we don't do it.
			if strings.Contains(header, "SIM LOCATION") {
				continue nextLine
			} else if strings.Contains(header, "SIM ENCRYPTION") {
				continue nextLine
			} else if strings.Contains(header, "SERIAL1") {
				// Serial1 data.
				continue nextLine
			} else if strings.Contains(header, "SERIAL0") {
				// Serial0 data.
				continue nextLine
			} else if strings.Contains(header, "DEBUG") {
				// DEBUG data. Ignore for now...
				continue nextLine
			} else if strings.Contains(header, "PHY RX") {
				// Payload has the LQI stuff.
				continue nextLine
			} else if strings.Contains(header, "PHY TX") {
				decodedPayload, err = hex.DecodeString(payload)
				if err != nil {
					fmt.Printf("%v WARNING: can't parse hex numbers: %v\n", w_go.EmojiWarning.Emoji(noEmoji), payload)
					continue nextLine
				}
				payloadLen = uint32(len(decodedPayload))
			} else {
				fmt.Printf("%v WARNING: unknown event type %v\n", w_go.EmojiWarning.Emoji(noEmoji), header)
				fmt.Println("  ", line)
				continue nextLine
			}

			_, ok := devices[device]
			if !ok {
				pcap.WriteInterfaceDescriptionBlock(linkType, SnapLenNoLimit, TR_Microseconds, device, "")
				devices[device] = len(devices)
			}

			pcap.WriteEnhancedPacketForLinkType(linkType, uint32(devices[device]), timestamp_uint, payloadLen, payloadLen, decodedPayload)
			cnt++

		case INPUT_TYPE_LOG_NA:
			// Log file from the network analyzer.
			if strings.HasPrefix(line, "#") {
				continue nextLine
			}
			s := strings.Split(line, "] [")
			if len(s) != 3 {
				fmt.Printf("%v WARNING: Failed to parse line: %v\n", w_go.EmojiWarning.Emoji(noEmoji), line)
				continue nextLine
			}
			header := strings.TrimPrefix(s[0], "[")
			headerSplit := strings.Split(header, " ")
			if len(headerSplit) != 4 && len(headerSplit) != 5 {
				fmt.Printf("%v WARNING: Failed to parse header: %v\n", w_go.EmojiWarning.Emoji(noEmoji), header)
				continue nextLine

			}

			device := s[1]
			payload := ""
			// This is not enough, really. We need to tag this packet somehow in the PCAP file.
			if strings.HasSuffix(s[2], "]: decrypted") {
				payload = strings.ReplaceAll(strings.TrimSuffix(s[2], "]: decrypted"), " ", "")
			} else {
				payload = strings.ReplaceAll(strings.TrimSuffix(s[2], "]"), " ", "")
			}

			decodedPayload, err := hex.DecodeString(payload)
			if err != nil {
				fmt.Printf("%v WARNING: can't parse hex numbers: %v\n", w_go.EmojiWarning.Emoji(noEmoji), s[2])
				continue nextLine
			}
			payloadLen := uint32(len(decodedPayload))

			_, ok := devices[device]
			if !ok {
				pcap.WriteInterfaceDescriptionBlock(linkType, SnapLenNoLimit, TR_Microseconds, device, "")
				devices[device] = len(devices)
			}

			timestamp, err := strconv.ParseUint(headerSplit[0], 10, 32)
			if err != nil {
				fmt.Printf("%v WARNING: can't parse timestamp: %v\n", w_go.EmojiWarning.Emoji(noEmoji), header)
			}

			if linkType != LT_SilabsDebugChannel {
				// If we don't output full DCH, we strip things away.
				if decodedPayload[0] == 0xF8 || decodedPayload[0] == 0xFC {
					payloadLen -= 1
					decodedPayload = decodedPayload[1:]
				}
			}

			pcap.WriteEnhancedPacketForLinkType(linkType, uint32(devices[device]), timestamp, payloadLen, payloadLen, decodedPayload)
			cnt++

		} // switch
	} // nextLine

	return cnt, nil

}

func convertSilabsPcapngFileToPcapngFile(input string, output string, outputLinkType LinkType, noEmoji bool) (int, int, error) {

	// Create a temp  dir to unzip the file
	in, err := ReadPcapNgFile(input)
	if err != nil {
		return 0, 0, err
	}
	defer in.Close()

	out, err := OutputToPcapNgFile(output, true)
	if err != nil {
		return 0, 0, err
	}
	defer out.Close()

	interfaceLinkTypeMap := make(map[int]LinkType)
	copiedBlocks := 0
	convertedBlocks := 0
	interfaceId := 0
	for {
		block, err := in.NextBlock()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, 0, err
		}

		if block.BlockType() == BT_InterfaceDescription {
			db := block.Decode()
			inputLinkType := LinkType(db[DecodedLinkType].(uint16))
			interfaceLinkTypeMap[interfaceId] = inputLinkType
			if (inputLinkType == LT_SilabsDebugChannel) && (inputLinkType != outputLinkType) { // Converting from Silabs DCH to specified link type
				convertSilabsInterfaceDescriptionBlock(block, outputLinkType)
				fmt.Printf("Interface ID %d: Converting link-type: %s => %s\n", interfaceId, inputLinkType.Description(), outputLinkType.Description())
			} else {
				fmt.Printf("Interface ID %d: Copying link-type: %s => %s\n", interfaceId, inputLinkType.Description(), outputLinkType.Description())
			}
			out.WriteBlock(block)
			interfaceId++

		} else if block.IsPacketType() {
			db := block.Decode()
			interfaceId := db[DecodedInterfaceId].(uint32)
			inputLinkType := interfaceLinkTypeMap[int(interfaceId)]
			if (inputLinkType == LT_SilabsDebugChannel) && (inputLinkType != outputLinkType) { // Converting from Silabs DCH to specified link type
				convertedBlock := convertSilabsEnhancedPacketBlock(block, outputLinkType, interfaceId)
				err = out.WriteEnhancedPacketBlock(interfaceId, db[DecodedTimestamp].(uint64), uint32(len(convertedBlock)), uint32(len(convertedBlock)), convertedBlock)
				convertedBlocks++
			} else {
				err = out.WriteBlock(block)
				copiedBlocks++
			}

		} else {
			// Not a packet. We simply copy this block to output.
			err = out.WriteBlock(block)
			copiedBlocks++
		}

		if err != nil {
			return 0, 0, err
		}
	}

	return copiedBlocks, convertedBlocks, nil
}

func convertSilabsInterfaceDescriptionBlock(block *PcapngBlock, outputLinkType LinkType) {
	// Only changing the link type in the interface description block since we want to preserve the other fields.
	if len(block.raw) >= 10 {
		block.raw[8] = byte(outputLinkType & 0xFF)        // Least significant byte
		block.raw[9] = byte((outputLinkType >> 8) & 0xFF) // Most significant byte
	}
}

func convertSilabsEnhancedPacketBlock(block *PcapngBlock, outputLinkType LinkType, interfaceId uint32) []byte {
	convertedPayload, err := stripSilabsLayers(block)
	if err != nil {
		return []byte{}
	}
	return convertedPayload
}

func stripSilabsLayers(block *PcapngBlock) ([]byte, error) {
	db := block.Decode()
	packetData := db[DecodedPacketData].([]byte)
	var cleanPayload []byte

	// Strip the DCH header
	debugMessage, _ := w_dch.CreateDebugMessageFromRawPayload(packetData)
	debugMessageType := debugMessage.Type()
	debugMessagePayload := debugMessage.Payload()

	// Strip further layers if supported (currently only EFR32 layers are supported)
	switch debugMessageType {
	case 0x029, 0x02A:
		efr32Message, err := w_dch.DecodeEFR32(debugMessagePayload)
		if err != nil || efr32Message == nil {
			return nil, err
		}
		cleanPayload = efr32Message.OtaPayload
	default:
		cleanPayload = debugMessagePayload
	}
	return cleanPayload, nil
}
