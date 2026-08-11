package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// InputEvent reflects the input_event structure from linux/input.h
type InputEvent struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

const (
	EV_KEY  = 1
	KEYDOWN = 1
)

var (
	soundFiles   []string
	bgMusicFiles []string
	soundsDir    string
	bgMusicDir   string
	volume       float64
	bgVolume     float64
)

func main() {
	// Flags definition
	flag.StringVar(&soundsDir, "keyboard-sounds", "", "Path to directory with keyboard sound files (wav, ogg, mp3)")
	flag.StringVar(&bgMusicDir, "background-sounds", "", "Path to directory with background music files (wav, ogg, mp3)")
	flag.Float64Var(&volume, "volume", 1.0, "Keyboard volume multiplier (1.0 = 100%)")
	flag.Float64Var(&bgVolume, "bg-volume", 0.5, "Background music volume multiplier (1.0 = 100%)")
	flag.Parse()

	rand.New(rand.NewSource(time.Now().UnixNano()))

	// Load keyboard sounds
	if soundsDir != "" {
		var err error
		soundFiles, err = scanDir(soundsDir)
		if err != nil {
			fmt.Printf("Error reading keyboard sounds: %v\n", err)
			return
		}
		if len(soundFiles) == 0 {
			fmt.Printf("No suitable keyboard sound files found in %s\n", soundsDir)
			return
		}
		fmt.Printf("Loaded %d keyboard sound files.\n", len(soundFiles))
	} else {
		fmt.Println("Keyboard sounds directory not specified. Using default system sound.")
	}

	// Load background music
	if bgMusicDir != "" {
		var err error
		bgMusicFiles, err = scanDir(bgMusicDir)
		if err != nil {
			fmt.Printf("Error reading background music: %v\n", err)
			return
		}
		if len(bgMusicFiles) > 0 {
			fmt.Printf("Loaded %d background music files.\n", len(bgMusicFiles))
			go playBackgroundMusic()
		} else {
			fmt.Printf("No suitable background music files found in %s\n", bgMusicDir)
		}
	}

	// Search for all event* input devices
	matches, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		fmt.Printf("Error searching for input devices: %v\n", err)
		return
	}

	if len(matches) == 0 {
		fmt.Println("No input devices found in /dev/input/")
		return
	}

	fmt.Printf("Found %d input devices. Listening for key presses...\n", len(matches))
	fmt.Println("Press Ctrl+C to exit.")

	for _, device := range matches {
		go listen(device)
	}

	select {}
}

func scanDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	extensions := map[string]bool{
		".wav": true,
		".ogg": true,
		".oga": true,
		".mp3": true,
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if extensions[ext] {
				files = append(files, filepath.Join(dir, entry.Name()))
			}
		}
	}
	return files, nil
}

func listen(devicePath string) {
	file, err := os.Open(devicePath)
	if err != nil {
		return
	}
	defer file.Close()

	for {
		var ev InputEvent
		err := binary.Read(file, binary.LittleEndian, &ev)
		if err != nil {
			return
		}

		if ev.Type == EV_KEY && ev.Value == KEYDOWN {
			go playRandomSound()
		}
	}
}

func playRandomSound() {
	var targetSound string

	if len(soundFiles) > 0 {
		targetSound = soundFiles[rand.Intn(len(soundFiles))]
	} else {
		targetSound = "/usr/share/sounds/freedesktop/stereo/message-new-instant.oga"
	}

	// Use paplay back again but with better parameters for Bluetooth.
	// We remove aggressive --latency-msec that was causing issues with BT stacks.
	volValue := int(65536 * volume)
	cmd := exec.Command("paplay",
		fmt.Sprintf("--volume=%d", volValue),
		"--property=media.role=event",
		"--property=canberra.cork.skip=1",
		"--property=module-role-ducking.skip=1",
		targetSound,
	)
	_ = cmd.Run()
}

func playBackgroundMusic() {
	for {
		// Shuffle playlist for each round
		playlist := make([]string, len(bgMusicFiles))
		copy(playlist, bgMusicFiles)
		rand.Shuffle(len(playlist), func(i, j int) {
			playlist[i], playlist[j] = playlist[j], playlist[i]
		})

		for _, track := range playlist {
			volValue := int(65536 * bgVolume)
			// For background music, we DON'T use --latency-msec=20 as it's not a short event
			// We use --property=media.role=music to tell PulseAudio this is background music
			cmd := exec.Command("paplay",
				fmt.Sprintf("--volume=%d", volValue),
				"--property=media.role=music",
				"--property=canberra.cork.skip=1",
				"--property=module-role-ducking.skip=1",
				track,
			)

			// Wait for the track to finish before starting the next one
			_ = cmd.Run()

			// Short pause between tracks
			time.Sleep(1 * time.Second)
		}
	}
}
