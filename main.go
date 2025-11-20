package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// ANSI color codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println(ColorCyan + "=== Album Rater ===" + ColorReset)
	fmt.Println("Type 'help' for available commands")
	fmt.Println()

	for {
		token, err := getSpotifyToken()
		if err != nil {
			fmt.Printf(ColorRed+"Error getting Spotify token: %v\n"+ColorReset, err)
			return
		}

		fmt.Print("Enter a command: ")

		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())

		parts := strings.SplitN(input, " ", 2)
		command := parts[0]
		var args string
		if len(parts) > 1 {
			args = parts[1]
		}

		switch command {
		case "help":
			showHelp()
		case "exit":
			fmt.Println("Goodbye!")
			return
		case "album":
			albums(token, args)
		default:
			fmt.Printf(ColorRed+"Unknown command: %s\n"+ColorReset, command)
			fmt.Println("Type 'help' to see available commands")
		}

		fmt.Println()
	}
}

func showHelp() {
	fmt.Println("\n=== Available Commands ===")
	fmt.Println("  help  - Show this help menu")
	fmt.Println("  exit  - Exit the application")
	fmt.Println("  album  - Search for an album")
	fmt.Println()
}

func albums(token, args string) {
	if args == "" {
		fmt.Println(ColorYellow + "Usage: album <search text>" + ColorReset)
	} else {
		albums, err := searchAlbum(token, args)

		if err != nil {
			fmt.Printf(ColorRed+"Error searching album: %v\n"+ColorReset, err)
			return
		}

		selectedIndex := showArrowMenu(albums)

		if selectedIndex == -1 {
			fmt.Println(ColorYellow + "Selection cancelled" + ColorReset)
			return
		}

		selectedAlbum := albums[selectedIndex]
		fmt.Printf("\n"+ColorGreen+"✓ You selected: %s by %s\n"+ColorReset, selectedAlbum.Name, strings.Join(selectedAlbum.Artists, ", "))
		fmt.Printf(ColorCyan+"Spotify URL: %s\n"+ColorReset, selectedAlbum.SpotifyURL)

		tracks, err := getAlbumTracks(token, selectedAlbum.ID, selectedAlbum.Name)
		if err != nil {
			fmt.Printf(ColorRed+"Error searching for album tracks: %v\n"+ColorReset, err)
			return
		}

		rate(selectedAlbum, tracks)
	}
}

func rate(album Album, tracks []Track) {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Printf(ColorCyan+"=== Rating %s ===\n"+ColorReset, album.Name)
	fmt.Println()

	ratings := make([]int, len(tracks))
	for i := range ratings {
		ratings[i] = -1
	}

	for i, track := range tracks {
		for {
			fmt.Printf("%d. %s: ", track.TrackNumber, track.Name)
			scanner.Scan()
			input := strings.TrimSpace(scanner.Text())

			if input == "skip" {
				fmt.Printf(ColorYellow+"Skipped song: %s\n"+ColorReset, track.Name)
				break
			}

			rating, err := strconv.Atoi(input)
			if err != nil {
				continue
			}

			if rating < 0 || rating > 10 {
				fmt.Println(ColorRed + "Rating must be between 0 and 10." + ColorReset)
				continue
			}

			fmt.Printf(ColorGreen+"✓ Rated: %d\n"+ColorReset, rating)
			ratings[i] = rating
			break
		}
		fmt.Println()
	}

	for {
		fmt.Println(ColorCyan + "=== Review Your Ratings ===" + ColorReset)
		fmt.Println()
		for i, track := range tracks {
			if ratings[i] == -1 {
				fmt.Printf("%d. %s: "+ColorYellow+"[SKIPPED]"+ColorReset+"\n", track.TrackNumber, track.Name)
			} else {
				fmt.Printf("%d. %s: "+ColorGreen+"%d"+ColorReset+"\n", track.TrackNumber, track.Name, ratings[i])
			}
		}

		fmt.Println()
		fmt.Print("Edit a rating? (Enter track number, or 'done' to finish): ")
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())

		if input == "done" {
			break
		}

		trackNum, err := strconv.Atoi(input)
		if err != nil || trackNum < 1 || trackNum > len(tracks) {
			fmt.Println(ColorRed + "Invalid track number." + ColorReset)
			continue
		}

		trackIndex := trackNum - 1
		for {
			fmt.Printf("New rating for '%s' (0-10, or 'skip'): ", tracks[trackIndex].Name)
			scanner.Scan()
			newInput := strings.TrimSpace(scanner.Text())

			if newInput == "skip" {
				ratings[trackIndex] = -1
				fmt.Println(ColorYellow + "Track marked as skipped" + ColorReset)
				break
			}

			newRating, err := strconv.Atoi(newInput)
			if err != nil {
				continue
			}

			if newRating < 0 || newRating > 10 {
				fmt.Println(ColorRed + "Rating must be between 0 and 10." + ColorReset)
				continue
			}

			ratings[trackIndex] = newRating
			fmt.Printf(ColorGreen+"✓ Updated to: %d\n"+ColorReset, newRating)
			break
		}
		fmt.Println()
	}

	ratingSum := 0
	totalRunTime := 0
	for i, track := range tracks {
		if ratings[i] != -1 {
			seconds := track.Duration / 1000
			ratingSum += ratings[i] * seconds
			totalRunTime += seconds
		}
	}

	if totalRunTime == 0 {
		fmt.Println(ColorYellow + "No tracks rated!" + ColorReset)
		return
	}

	finalRating := int(math.Round(float64(ratingSum) / float64(totalRunTime) * 10))
	fmt.Printf(ColorGreen+"Final rating: %d/100\n"+ColorReset, finalRating)
}
