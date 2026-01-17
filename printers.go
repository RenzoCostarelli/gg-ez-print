package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"time"

	"github.com/alexbrainman/printer"
)

// getWindowsPrinters retrieves a list of printers available on Windows
func getWindowsPrinters() []PrinterInfo {
	// Execute PowerShell to get printer names
	cmd := exec.Command("powershell", "-Command", "Get-Printer | Select-Object Name | ConvertTo-Json")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()

	var list []PrinterInfo
	if err != nil {
		fmt.Println("Error executing PowerShell:", err)
		return list
	}

	// PowerShell can return a single object or an array
	// Try to decode as array first
	var raw []map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &raw); err != nil {
		// If it fails, try to decode as a single object
		var single map[string]interface{}
		if err := json.Unmarshal(out.Bytes(), &single); err == nil {
			if name, ok := single["Name"].(string); ok {
				list = append(list, PrinterInfo{Name: name, Type: "USB"})
			}
		}
	} else {
		for _, p := range raw {
			if name, ok := p["Name"].(string); ok {
				list = append(list, PrinterInfo{Name: name, Type: "USB"})
			}
		}
	}
	return list
}

// formatESCPOSTicket converts a print job to ESC/POS commands
func formatESCPOSTicket(job PrintJob) []byte {
	var b bytes.Buffer
	b.Write([]byte{0x1B, 0x40}) // Init printer

	// Set font size
	sizeByte := byte(0x00)
	if job.FontSize == 2 {
		sizeByte = 0x11
	} else if job.FontSize == 3 {
		sizeByte = 0x22
	}
	b.Write([]byte{0x1D, 0x21, sizeByte})

	// Write content
	b.WriteString(job.Content + "\n")

	// Feed and cut paper
	b.Write([]byte{0x1B, 0x64, 0x03}) // Feed 3 lines
	b.Write([]byte{0x1D, 0x56, 0x00}) // Cut paper

	return b.Bytes()
}

// printToUSB sends raw data to a USB/system printer
func printToUSB(printerName string, rawData []byte) error {
	p, err := printer.Open(printerName)
	if err != nil {
		return err
	}
	defer p.Close()

	err = p.StartDocument("Ticket", "RAW")
	if err != nil {
		return err
	}
	defer p.EndDocument()

	_, err = p.Write(rawData)
	return err
}

// printToNetwork sends raw data to a network printer via TCP
func printToNetwork(ip string, rawData []byte) error {
	conn, err := net.DialTimeout("tcp", ip+":9100", 3*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	_, err = conn.Write(rawData)
	return err
}
