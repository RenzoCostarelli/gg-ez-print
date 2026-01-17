package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"time"

	"github.com/alexbrainman/printer"
	"github.com/gorilla/websocket"
)

// Estructuras
type PrintJob struct {
	PrinterName string `json:"printer_name"`
	Type        string `json:"type"`
	Content     string `json:"content"`
	FontSize    int    `json:"font_size"`
	PaperWidth  int    `json:"paper_width"`
}

type WSMessage struct {
	Action string   `json:"action"`
	Data   PrintJob `json:"data"` // Opcional para "list"
}

type PrinterInfo struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Función para listar impresoras USB/Sistema en Windows
func getWindowsPrinters() []PrinterInfo {
	// Ejecutamos PowerShell para obtener los nombres
	cmd := exec.Command("powershell", "-Command", "Get-Printer | Select-Object Name | ConvertTo-Json")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()

	var list []PrinterInfo
	if err != nil {
		fmt.Println("Error ejecutando PowerShell:", err)
		return list
	}

	// PowerShell puede devolver un objeto solo o un array
	// Intentamos decodificar como array primero
	var raw []map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &raw); err != nil {
		// Si falla, intentamos decodificar como un solo objeto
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

func formatESCPOSTicket(job PrintJob) []byte {
	var b bytes.Buffer
	b.Write([]byte{0x1B, 0x40}) // Init
	sizeByte := byte(0x00)
	if job.FontSize == 2 { sizeByte = 0x11 } else if job.FontSize == 3 { sizeByte = 0x22 }
	b.Write([]byte{0x1D, 0x21, sizeByte})
	b.WriteString(job.Content + "\n")
	b.Write([]byte{0x1B, 0x64, 0x03}) // Feed
	b.Write([]byte{0x1D, 0x56, 0x00}) // Cut
	return b.Bytes()
}

func printToUSB(printerName string, rawData []byte) error {
	p, err := printer.Open(printerName)
	if err != nil { return err }
	defer p.Close()
	err = p.StartDocument("Ticket", "RAW")
	if err != nil { return err }
	defer p.EndDocument()
	_, err = p.Write(rawData)
	return err
}

func printToNetwork(ip string, rawData []byte) error {
	conn, err := net.DialTimeout("tcp", ip+":9100", 3*time.Second)
	if err != nil { return err }
	defer conn.Close()
	_, err = conn.Write(rawData)
	return err
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Error upgrade:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Cliente conectado")

	for {
		var msg WSMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Println("Error de lectura / Descoonectado")
			break
		}

		fmt.Println("Acción recibida:", msg.Action)

		if msg.Action == "list" {
			printers := getWindowsPrinters()
			fmt.Printf("Found %d printers\n", len(printers))
			conn.WriteJSON(map[string]interface{}{
				"type":     "printer_list",
				"printers": printers,
			})
		} else if msg.Action == "print" {
			rawBytes := formatESCPOSTicket(msg.Data)
			var printErr error
			if msg.Data.Type == "Network" {
				printErr = printToNetwork(msg.Data.PrinterName, rawBytes)
			} else {
				printErr = printToUSB(msg.Data.PrinterName, rawBytes)
			}

			if printErr != nil {
				conn.WriteJSON(map[string]string{"status": "error", "message": printErr.Error()})
			} else {
				conn.WriteJSON(map[string]string{"status": "success"})
			}
		}
	}
}

func main() {
	http.HandleFunc("/ws", handleConnections)
	fmt.Println("Corriendo en :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}