# Sounder

Sounder is a simple, atmospheric command-line tool for Linux that transforms your typing|click experience into an immersive journey. It listens to your key events and plays random sounds, while simultaneously running a background music playlist.

## Features

- **Key Sounds**: Plays random sound files from a specified directory on every key press.
- **Background Music**: Sequentially plays random tracks from a separate directory to create a productive atmosphere.
- **Independent Volume Control**: Set different volume multipliers for keyboard clicks and background music.
- **Optimized for Linux**: Built specifically for Linux using native PulseAudio (`paplay`).

## Prerequisites

- **Go**: Version 1.16 or higher.
- **PulseAudio**: The standard sound server for Linux.
- **Dependencies**:
  ```bash
  sudo apt update
  sudo apt install pulseaudio-utils
  ```

## Setup & Installation

1. **Clone or navigate to the project directory**:

   ```bash
   cd /home/user/it/sounder
   ```

2. **Grant Permissions**:
   To allow the app to listen to keyboard events without `sudo`, add your user to the `input` group:

   ```bash
   sudo usermod -a -G input $USER
   ```

   _Note: You may need to log out and log back in for this change to take effect._

3. **Build the project**:
   ```bash
   go build -o sounder main.go
   ```

## Usage

Run the application by providing paths to your sound directories:

```bash
./sounder --keyboard-sounds ./clicks --background-sounds ./music --volume 1.0 --bg-volume 0.5
```

### Command Line Arguments

| Argument              | Description                                                   | Default        |
| --------------------- | ------------------------------------------------------------- | -------------- |
| `--keyboard-sounds`   | Path to directory with keyboard sound files (wav, ogg, mp3)   | System Default |
| `--background-sounds` | Path to directory with background music files (wav, ogg, mp3) | None           |
| `--volume`            | Keyboard volume multiplier (e.g., 0.5 for 50%, 1.5 for 150%)  | 1.0            |
| `--bg-volume`         | Background music volume multiplier                            | 0.5            |

## How It Works

Sounder directly reads raw input events from `/dev/input/event*` using Go's concurrency model. Each key press triggers an asynchronous call to PulseAudio, ensuring that the typing speed is never bottlenecked by audio playback. The background music runs in its own dedicated loop, shuffling tracks after each full playlist cycle.

## Sound Assets Tip

A great source for atmospheric sound packs is the community-driven mod library for **Opera GX**. These mods often contain high-quality click samples and matching background ambient music.

If you have these mods installed, you can typically find the raw `.mp3` or `.wav` assets within the mod's extension folder and use them directly with Sounder for a perfectly tuned experience in system (not only in browser).
