# LinkedIn Automation Bot

A robust, stealthy, and configurable automation tool for LinkedIn written in Go. This bot automates the process of finding profiles, detecting accepted connections, and sending personalized welcome messages.

## 🚀 Project Overview

This tool is designed to help manage LinkedIn networking by:
1.  **Searching**: Automatically finding profiles based on keywords and locations.
2.  **Tracking**: Saving discovered profiles to a local SQLite database.
3.  **Monitoring**: Detecting when a connection request has been accepted.
4.  **Messaging**: Sending a personalized "Thank you" message to new connections.

It emphasizes **safety** and **stealth** to avoid detection, using human-like typing delays, random cooldowns, and session persistence.

## 🛠️ Tech Stack

-   **Language**: Go (Golang) 1.21+
-   **Browser Automation**: [go-rod](https://github.com/go-rod/rod) (DevTools Protocol)
-   **Stealth**: [go-rod/stealth](https://github.com/go-rod/stealth) (Evasion techniques)
-   **Database**: SQLite (via `modernc.org/sqlite`)
-   **Configuration**: YAML
-   **Logging**: Zap (Structured logging)

## 🏗️ Architecture Flow

1.  **Initialization**: Loads config, connects to DB, and launches Chrome (Headless or GUI).
2.  **Authentication**:
    -   Checks if already logged in (persisted session).
    -   If not, logs in using credentials from `.env`.
    -   **CAPTCHA Guard**: If a security checkpoint is detected, it pauses and waits for manual user intervention.
3.  **Cleanup**: Aggressively closes any lingering chat windows to ensure a clean slate.
4.  **Search Phase**:
    -   Navigates to search results based on `config.yaml`.
    -   Scrapes profile URLs and saves new ones to the database.
5.  **Connection Check**:
    -   Checks the "My Network" or "Connections" page to see who accepted requests.
6.  **Messaging Phase**:
    -   Iterates through new connections.
    -   Checks working hours and rate limits.
    -   Sends a personalized message (simulating human typing).
    -   Updates the database to prevent duplicate messages.

## 🛡️ Safety & CAPTCHA Handling

### Stealth Mode
The bot uses `go-rod/stealth` to mask the fact that it is an automated browser. It modifies navigator properties and behaves more like a standard user.

### Manual CAPTCHA Solving
If LinkedIn presents a CAPTCHA or Security Checkpoint:
1.  The bot detects the "checkpoint" URL.
2.  It **pauses** execution.
3.  It alerts you in the terminal: `⚠️ Security checkpoint detected!`.
4.  **You solve the CAPTCHA manually** in the open browser window.
5.  Press `Enter` in the terminal to resume automation.

### Rate Limiting
-   **Daily/Hourly Limits**: Configurable in `config.yaml`.
-   **Cooldowns**: Random delays between actions.
-   **Working Hours**: Only runs during specified hours (e.g., 9 AM - 6 PM).

## ⚙️ Configuration

### `configs/config.yaml`
Control every aspect of the bot:
```yaml
browser:
  headless: false          # Set to true for background execution
  persist_session: true    # Keep login cookies between runs

messaging:
  dry_run: false           # If true, types message but DOES NOT click send

rate_limit:
  max_per_hour: 10
  cooldown_sec: 20         # Wait time between messages
```

### `.env`
Store sensitive credentials here:
```env
LINKEDIN_EMAIL=your_email@example.com
LINKEDIN_PASSWORD=your_password
```

## 🏃 How to Run

1.  **Install Go**: Ensure Go is installed on your machine.
2.  **Setup**:
    ```bash
    # Clone repository
    git clone https://github.com/Dipurajasaha/linkedin-automation.git
    cd linkedin-automation

    # Install dependencies
    go mod tidy
    ```
3.  **Configure**:
    -   Edit `configs/config.yaml` to set your keywords and limits.
    -   Create a `.env` file with your login details.
4.  **Run**:
    ```bash
    go run cmd/main.go
    ```

## ⚠️ Disclaimer

**This tool is for educational purposes only.**

Automating LinkedIn actions violates their [User Agreement](https://www.linkedin.com/legal/user-agreement) and [Professional Community Policies](https://www.linkedin.com/legal/professional-community-policies). Using this tool may result in your account being restricted, temporarily suspended, or permanently banned.

**Use at your own risk.** The authors accept no responsibility for any consequences resulting from the use of this software.
