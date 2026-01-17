package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/getlantern/systray"
)

// startServer starts the HTTP server in a goroutine
func startServer() {
	http.HandleFunc("/ws", handleConnections)
	fmt.Println("Servidor WebSocket corriendo en :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Error al iniciar el servidor:", err)
	}
}

// updateTrayIcon updates the system tray icon based on connection status
func updateTrayIcon(hasConnections bool) {
	if hasConnections {
		systray.SetIcon(loadGreenIcon())
		systray.SetTooltip("GG EZ Print - Clientes conectados")
	} else {
		systray.SetIcon(loadRedIcon())
		systray.SetTooltip("GG EZ Print - Sin conexiones")
	}
}

// getConnectionCount safely gets the current connection count
func getConnectionCount() int {
	connectionMutex.Lock()
	defer connectionMutex.Unlock()
	return activeConnections
}

// onReady is called when the system tray is ready
func onReady() {
	// Start with red icon (no connections initially)
	systray.SetIcon(loadRedIcon())
	systray.SetTitle("GG EZ Print")
	systray.SetTooltip("GG EZ Print - Sin conexiones")

	// Add menu items
	mStatus := systray.AddMenuItem("Conexiones: 0", "Número de clientes conectados")
	mStatus.Disable() // Make it non-clickable, just informational

	systray.AddSeparator()

	mOpen := systray.AddMenuItem("Abrir en navegador", "Abre localhost:8080 en el navegador")
	mQuit := systray.AddMenuItem("Salir", "Cierra el servidor")

	// Start the web server in a separate goroutine
	go startServer()

	// Monitor connection status changes
	go func() {
		for hasConnections := range connectionStatusChan {
			updateTrayIcon(hasConnections)

			// Update status menu item
			count := getConnectionCount()
			if count == 0 {
				mStatus.SetTitle("Conexiones: 0")
			} else if count == 1 {
				mStatus.SetTitle("Conexiones: 1")
			} else {
				mStatus.SetTitle(fmt.Sprintf("Conexiones: %d", count))
			}
		}
	}()

	// Handle menu item clicks
	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				// Open browser (Windows-specific)
				openBrowser("http://localhost:8080")
			case <-mQuit.ClickedCh:
				fmt.Println("Cerrando servidor...")
				systray.Quit()
				return
			}
		}
	}()
}

// onExit is called when the system tray is about to quit
func onExit() {
	fmt.Println("Servidor detenido")
}

// runSystemTray initializes and runs the system tray application
func runSystemTray() {
	systray.Run(onReady, onExit)
}
