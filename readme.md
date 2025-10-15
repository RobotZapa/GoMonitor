# Ping Monitor

A simple Go-based ping monitoring server with a web frontend and JSON API.

---

## Prerequisites

- Go **1.25.3** or higher installed
- Running as **root** (required for ICMP ping)
- Systemd (for service installation)

---

## Features

- Continuously pings a list of hosts
- Serves the latest results as **raw JSON** at `/ping`
- Optional frontend to display results in a table
- Runs as a **systemd service**

---

## Installation

1. Extract all project files to a folder on your server.
2. Make the installer executable:
   ```bash
   sudo chmod +x install.sh
   sudo ./install.sh
   ```