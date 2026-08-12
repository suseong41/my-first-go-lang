package main

// Linux에서 동작

/*
 requires: sudo apt install go-lang libpcap-dev gcc
 go mod init wireshark
 go get github.com/google/gopacket
 go get github.com/google/gopacket/pcap

 소문자로 시작하는 필드는 비공개 필드. (접근 불가) 이것으로 접근 제어
*/

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"

	"github.com/google/gopacket/pcap"
)

type ethHdr struct {
	DMac [6]byte
	SMac [6]byte
	Type uint16
}

type ipHdr struct {
	VersionIhl      uint8
	Tos             uint8
	TotlaLen        uint16
	Id              uint16
	FlagsFragOffset uint16
	Ttl             uint8
	Protocol        uint8
	CheckSum        uint16
	SIp             [4]byte
	DIp             [4]byte
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run sshark.go <interface>")
		fmt.Println("Example: go run sshark.go eth0")
	}

	deviceName := os.Args[1]

	handle, err := pcap.OpenLive(deviceName, 1600, true, pcap.BlockForever)
	if err != nil {
		fmt.Printf("interface open fail (%s): %v\n", deviceName, err)
		os.Exit(1)
	}
	defer handle.Close()

	fmt.Printf("cap start: %s\n", deviceName)

	for {
		rawPacket, capInfo, err := handle.ReadPacketData()
		if err != nil {
			continue
		}
		caplen := capInfo.CaptureLength

		var eth ethHdr
		buf := bytes.NewReader(rawPacket)
		err = binary.Read(buf, binary.BigEndian, &eth)
		if err != nil {
			continue
		}

		if eth.Type == 0x0800 {
			var ip ipHdr
			ipBuf := bytes.NewReader(rawPacket[14:]) // eth 이후부터
			err = binary.Read(ipBuf, binary.BigEndian, &ip)
			if err != nil {
				continue
			}

			proto := "other"
			if ip.Protocol == 1 {
				proto = "icmp"
			} else if ip.Protocol == 6 {
				proto = "tcp"
			} else if ip.Protocol == 17 {
				proto = "udp"
			}

			if proto == "tcp" || proto == "udp" || proto == "icmp" {
				smac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
					eth.SMac[0], eth.SMac[1], eth.SMac[2],
					eth.SMac[3], eth.SMac[4], eth.SMac[5])
				sip := fmt.Sprintf("%d.%d.%d.%d",
					ip.SIp[0], ip.SIp[1], ip.SIp[2], ip.SIp[3])
				fmt.Printf("caplen: %d Byte | smac: %s | sip: %s | %s\n", caplen, smac, sip, proto)
			}
		}
	}
}
