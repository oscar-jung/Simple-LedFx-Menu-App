# LedFx Menu Bar Controller

A simple MacOS menu bar application to control [LedFx](https://github.com/LedFx/LedFx).

## Prerequisites

**LedFx must be installed and available in your system PATH.**

This application assumes `ledfx` can be invoked directly from the command line.
If you installed LedFx via `pip` or homebrew, ensure the installation location is in your PATH.

For example, verify it runs in your terminal:
```bash
ledfx --version
```

## Features

- **Menu Bar Only**: No Dock icon, lives unobtrusively in your menu bar.
- **Auto-Start**: Automatically starts the LedFx process when the app launches.
- **Controls**:
    - **Start**: Manually start the LedFx process.
    - **Stop**: Gracefully stop the LedFx process.
    - **Open**: Open the LedFx Web UI (http://127.0.0.1:8888) in your default browser.

## Installation & Build

Requires [Go](https://go.dev/) (1.16+) to build.

1.  **Clone the repository**.
2.  **Build the App Bundle**:

    ```bash
    make all
    ```

    This command compiles the Go binary and packages it into `LedFx.app` with the necessary `Info.plist` configuration.

3.  **Run**:
    - Locate `LedFx.app` in the project directory.
    - Double-click to launch.

    > **Important**: On the first run / audio activation, MacOS should prompt you for **Microphone Access**. You MUST allow this for LedFx to react to audio properly.

## Configuration

If the app fails to start LedFx, it might be due to PATH issues in the app bundle environment.
You can hardcode the path to your `ledfx` executable in `main.go`:

```go
// main.go ~ line 87
cmd = exec.Command("/opt/homebrew/bin/ledfx") // Replace with your path
```

## Troubleshooting

-   **App starts but LedFx doesn't**: Check `/tmp/ledfx_debug.log` (if logging is enabled) or try running `./LedFxApp` directly from terminal to see output.
-   **No Audio Reactivity**: Check **System Settings > Privacy & Security > Microphone** and ensure "LedFx" is allowed.
