# GG EZ Print

A lightweight Windows system tray application that provides WebSocket access to local printers for web applications.

## Overview

GG EZ Print acts as a bridge between web applications and local printers (USB and network). Since browsers cannot directly access system printers due to security restrictions, this application runs locally and exposes a WebSocket API on `localhost:8080`.

### Key Features

- **WebSocket Server** - Simple API for listing printers and sending print jobs
- **System Tray Integration** - Runs quietly in the background with status indicators
- **Dynamic Status Icons** - Green icon when clients are connected, red when idle
- **USB & Network Printer Support** - Works with Windows system printers and direct network connections
- **ESC/POS Support** - Built-in support for thermal receipt printers
- **No Console Window** - Clean system tray-only interface

## Prerequisites

- **Windows** operating system
- **Go 1.25+** (for building from source)
- Printers configured in Windows Settings

## Installation

### Option 1: Run Pre-built Binary

1. Download `gg-ez-print.exe`
2. Ensure icon files (`printerGreen.ico`, `printerRed.ico`) are in the same directory
3. Double-click to run

### Option 2: Build from Source

```bash
# Clone the repository
git clone <repository-url>
cd Printers

# Build with version info and icon
.\build.bat

# The executable will be created: gg-ez-print.exe
```

## Usage

### Starting the Application

1. Run `gg-ez-print.exe`
2. The application starts in the system tray (no console window)
3. **Red icon** = No connections (server idle)
4. **Green icon** = Clients connected

### System Tray Menu

Right-click the tray icon to access:
- **Conexiones: X** - Shows number of active connections
- **Abrir en navegador** - Opens localhost:8080 in default browser
- **Salir** - Closes the server

### WebSocket API

**Endpoint:** `ws://localhost:8080/ws`

#### List Available Printers

**Request:**
```json
{
  "action": "list"
}
```

**Response:**
```json
{
  "type": "printer_list",
  "printers": [
    {
      "name": "Thermal Printer",
      "type": "USB"
    },
    {
      "name": "192.168.1.100",
      "type": "Network"
    }
  ]
}
```

#### Send Print Job

**Request:**
```json
{
  "action": "print",
  "data": {
    "printer_name": "Thermal Printer",
    "type": "USB",
    "content": "=== RECEIPT ===\nItem 1: $10.00\nItem 2: $15.00\n--------------\nTotal: $25.00\n\nThank you!",
    "font_size": 1,
    "paper_width": 80
  }
}
```

**Response (Success):**
```json
{
  "status": "success"
}
```

**Response (Error):**
```json
{
  "status": "error",
  "message": "Printer not found"
}
```

### Configuration

#### Printer Types

- **USB/System Printers**:
  - Set `type` to `"USB"`
  - Use the exact printer name from Windows (case-sensitive)
  - Uses Windows printer drivers

- **Network Printers**:
  - Set `type` to `"Network"`
  - Set `printer_name` to the printer's IP address (e.g., `"192.168.1.100"`)
  - Connects directly via TCP on port 9100 (RAW printing)

#### Font Sizes

- `1` - Normal size
- `2` - Double size (2x height and width)
- `3` - Triple size (3x height and width)

## Security Considerations

### Important Security Notes

⚠️ **This application is designed for local use only.** Please review these security implications:

- **No Authentication** - Any application on your local machine can connect to the WebSocket server
- **Open Origin Policy** - Accepts connections from any origin (`CheckOrigin: true`)
- **Direct Printer Access** - Connected clients have full access to send print jobs to any configured printer
- **Localhost Only** - Binds to `localhost:8080` by default (not exposed to network)
- **No Encryption** - WebSocket communication is unencrypted (WS, not WSS)

### Recommendations

**For Safe Operation:**
- ✅ Only run when actively needed
- ✅ Ensure Windows Firewall blocks external access to port 8080
- ✅ **Never** port-forward or expose to the internet
- ✅ Only connect from trusted local web applications
- ✅ Monitor the system tray icon to see when clients connect
- ✅ Use in isolated/local networks (POS systems, restaurant environments)
- ✅ Close the application when not in use

**For Production Environments:**
- Consider implementing authentication (API keys, JWT tokens)
- Add origin whitelisting for specific trusted domains
- Implement rate limiting to prevent print job spam
- Add comprehensive logging for all print requests
- Consider upgrading to WSS (WebSocket Secure) with self-signed certificates
- Restrict printer access per client/session
- Add confirmation prompts for high-value print operations

### Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Malicious local app sends print jobs | Medium | Low | Run only when needed, monitor tray icon |
| Port exposed to network | Low | High | Verify firewall settings, localhost binding |
| Unauthorized web page access | Medium | Low | Close browser tabs, monitor connections |

## Development

### Project Structure

```
Printers/
├── main.go              # Entry point
├── handlers.go          # WebSocket handlers and connection tracking
├── printers.go          # Printer discovery and printing functions
├── tray.go              # System tray integration
├── icon.go              # Icon loading utilities
├── types.go             # Data structures (PrintJob, WSMessage, etc.)
├── utils.go             # Helper functions (browser opening, etc.)
├── versioninfo.json     # Windows version metadata
├── build.bat            # Build script with icon/version embedding
├── printerIcon.ico      # Default application icon
├── printerGreen.ico     # Connected state icon
└── printerRed.ico       # Disconnected state icon
```

### Building

```bash
# Build with full version info and icons
.\build.bat

# Run from source (for development)
go run .

# Build manually
go build -ldflags -H=windowsgui -o gg-ez-print.exe
```

### Dependencies

- [`github.com/gorilla/websocket`](https://github.com/gorilla/websocket) - WebSocket implementation
- [`github.com/alexbrainman/printer`](https://github.com/alexbrainman/printer) - Windows printer access
- [`github.com/getlantern/systray`](https://github.com/getlantern/systray) - System tray integration

## Troubleshooting

### Icon doesn't appear in system tray

- Ensure `printerRed.ico` and `printerGreen.ico` are in the same directory as the executable
- Check Windows system tray settings (taskbar overflow)
- Restart the application

### Can't connect to WebSocket

- **Port already in use**: Check if another application is using port 8080
  ```bash
  netstat -ano | findstr :8080
  ```
- **Firewall blocking**: Check Windows Firewall settings for localhost exceptions
- **Wrong URL**: Ensure you're connecting to `ws://localhost:8080/ws` (not `http://`)

### Printer not found

- Verify the printer is installed and configured in Windows Settings
- Check that the printer name matches **exactly** (case-sensitive)
- For USB printers, ensure the printer is online and ready
- For network printers, verify IP address and port 9100 accessibility
- Run PowerShell command to list printers:
  ```powershell
  Get-Printer | Select-Object Name
  ```

### Print job fails silently

- Check if the printer supports ESC/POS commands (for thermal printers)
- Verify printer is online and has paper
- For network printers, ensure firewall allows outbound connections to port 9100
- Check application console output (run from command line to see errors)

## Example Client Code

### JavaScript/Browser

```javascript
// Connect to the server
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onopen = () => {
  console.log('Connected to printer server');

  // List available printers
  ws.send(JSON.stringify({ action: 'list' }));
};

ws.onmessage = (event) => {
  const response = JSON.parse(event.data);

  if (response.type === 'printer_list') {
    console.log('Available printers:', response.printers);

    // Print a receipt
    ws.send(JSON.stringify({
      action: 'print',
      data: {
        printer_name: response.printers[0].name,
        type: response.printers[0].type,
        content: 'Hello from the web!',
        font_size: 1,
        paper_width: 80
      }
    }));
  }

  if (response.status === 'success') {
    console.log('Print job sent successfully!');
  }
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
};
```

## License

Copyright © 2026 Renzo Costarelli

This software is provided as-is without warranty of any kind.

## Author

**Renzo Costarelli**

---

For questions, issues, or contributions, please open an issue in the repository.
