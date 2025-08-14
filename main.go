package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const BrightnessFilePath = "/sys/class/backlight/amdgpu_bl1/brightness"
const MaxBrightnessFilePath = "/sys/class/backlight/amdgpu_bl1/max_brightness"

func readBrightnessFromFile(filePath string) int {
	fileContent, err := os.ReadFile(filePath)

	if err != nil {
		log.Fatal("Cannot read file:", filePath, err)
	}

	numberAsString := strings.TrimSpace(string(fileContent))
	number, err := strconv.Atoi(numberAsString)

	if err != nil {
		log.Fatal("Cannot convert to number:", numberAsString, err)
	}

	return number
}

func writeBrightnessToFile(number int) {
	numberAsString := strconv.Itoa(number)

	file, err := os.OpenFile(BrightnessFilePath, os.O_WRONLY|os.O_TRUNC, 0)

	if err != nil {
		log.Fatal("Cannot open file:", BrightnessFilePath, err)
	}

	defer file.Close()

	_, err = file.WriteString(numberAsString)

	if err != nil {
		log.Fatal("Cannot write to file:", BrightnessFilePath, err)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: dimmer up   - increase brightness by 10%")
		fmt.Println("       dimmer down - decrease brightness by 10%")
		os.Exit(1)
	}

	command := os.Args[1]

	currentBrightness := readBrightnessFromFile(BrightnessFilePath)
	maxBrightness := readBrightnessFromFile(MaxBrightnessFilePath)

	brightnessIncrement := maxBrightness / 10
	var newBrightness int

	switch command {
	case "up":
		newBrightness = min(currentBrightness+brightnessIncrement, maxBrightness)
	case "down":
		newBrightness = max(currentBrightness-brightnessIncrement, 0)
	default:
		fmt.Println("Invalid command. Use 'up' or 'down'")
		os.Exit(1)
	}

	writeBrightnessToFile(newBrightness)

	currentPercentage := (newBrightness * 100) / maxBrightness
	fmt.Printf("Brightness: %d%% (%d/%d)\n", currentPercentage, newBrightness, maxBrightness)
}
