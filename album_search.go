package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/eiannone/keyboard"
	"github.com/joho/godotenv"
)

//go:embed .env
var envFile []byte

type SpotifyAuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type Album struct {
	ID          string
	Name        string
	Artists     []string
	ReleaseDate string
	SpotifyURL  string
}

type Track struct {
	Name        string
	Duration    int
	TrackNumber int
}

type SpotifySearchResponse struct {
	Albums struct {
		Items []struct {
			Id      string `json:"id"`
			Name    string `json:"name"`
			Artists []struct {
				Name string `json:"name"`
			} `json:"artists"`
			ReleaseDate  string `json:"release_date"`
			ExternalURLs struct {
				Spotify string `json:"spotify"`
			} `json:"external_urls"`
		} `json:"items"`
	} `json:"albums"`
}

type SpotifyAlbumTracksResponse struct {
	Items []struct {
		Name        string `json:"name"`
		DurationMS  int    `json:"duration_ms"`
		TrackNumber int    `json:"track_number"`
	} `json:"items"`
	Next *string `json:"next"`
}

func getSpotifyToken() (string, error) {
	envMap, err := godotenv.Parse(bytes.NewReader(envFile))
	if err != nil {
		return "", fmt.Errorf("error parsing embedded .env file: %w", err)
	}

	clientID := envMap["CLIENT_ID"]
	clientSecret := envMap["CLIENT_SECRET"]

	if clientID == "" || clientSecret == "" {
		return "", fmt.Errorf("CLIENT_ID or CLIENT_SECRET not found in .env")
	}

	auth := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))

	data := url.Values{}
	data.Set("grant_type", "client_credentials")

	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var authResp SpotifyAuthResponse
	err = json.Unmarshal(body, &authResp)
	if err != nil {
		return "", err
	}

	return authResp.AccessToken, nil
}

func searchAlbum(token string, albumName string) ([]Album, error) {
	searchURL := fmt.Sprintf("https://api.spotify.com/v1/search?q=%s&type=album&limit=10", url.QueryEscape(albumName))

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		fmt.Printf(ColorRed+"Error creating request: %v\n"+ColorReset, err)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf(ColorRed+"Error searching album: %v\n"+ColorReset, err)
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf(ColorRed+"Error reading response: %v\n"+ColorReset, err)
		return nil, err
	}

	var searchResp SpotifySearchResponse
	err = json.Unmarshal(body, &searchResp)
	if err != nil {
		fmt.Printf(ColorRed+"Error parsing response: %v\n"+ColorReset, err)
		return nil, err
	}

	if len(searchResp.Albums.Items) == 0 {
		fmt.Println(ColorYellow + "No albums found" + ColorReset)
		return nil, err
	}

	albums := make([]Album, 0, len(searchResp.Albums.Items))
	for _, item := range searchResp.Albums.Items {
		artistNames := []string{}
		for _, artist := range item.Artists {
			artistNames = append(artistNames, artist.Name)
		}
		albums = append(albums, Album{
			ID:          item.Id,
			Name:        item.Name,
			Artists:     artistNames,
			ReleaseDate: item.ReleaseDate,
			SpotifyURL:  item.ExternalURLs.Spotify,
		})
	}

	return albums, nil
}

func getAlbumTracks(token, albumId, albumName string) ([]Track, error) {
	tracks := make([]Track, 0)
	nextURL := fmt.Sprintf("https://api.spotify.com/v1/albums/%s/tracks", url.QueryEscape(albumId))

	client := &http.Client{}

	for nextURL != "" {
		req, err := http.NewRequest("GET", nextURL, nil)
		if err != nil {
			fmt.Printf(ColorRed+"Error creating request: %v\n"+ColorReset, err)
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf(ColorRed+"Error searching for album tracks for album %s: %v\n"+ColorReset, albumName, err)
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Printf(ColorRed+"Error reading response: %v\n"+ColorReset, err)
			return nil, err
		}

		var albumTracksResponse SpotifyAlbumTracksResponse
		err = json.Unmarshal(body, &albumTracksResponse)
		if err != nil {
			fmt.Printf(ColorRed+"Error parsing response: %v\n"+ColorReset, err)
			return nil, err
		}

		for _, item := range albumTracksResponse.Items {
			tracks = append(tracks, Track{
				Name:        item.Name,
				Duration:    item.DurationMS,
				TrackNumber: item.TrackNumber,
			})
		}

		if albumTracksResponse.Next != nil {
			nextURL = *albumTracksResponse.Next
		} else {
			nextURL = ""
		}
	}

	return tracks, nil
}

func showArrowMenu(albums []Album) int {
	selected := 0

	if err := keyboard.Open(); err != nil {
		return showNumberedMenu(albums)
	}
	defer keyboard.Close()

	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h")

	printMenu(albums, selected)

	for {
		char, key, err := keyboard.GetKey()
		if err != nil {
			return -1
		}

		oldSelected := selected

		switch key {
		case keyboard.KeyArrowUp:
			if selected > 0 {
				selected--
			}
		case keyboard.KeyArrowDown:
			if selected < len(albums)-1 {
				selected++
			}
		case keyboard.KeyEnter:
			clearMenu(len(albums))
			return selected
		case keyboard.KeyEsc:
			clearMenu(len(albums))
			return -1
		}

		if char == 'q' || char == 'Q' {
			clearMenu(len(albums))
			return -1
		}

		if selected != oldSelected {
			clearMenu(len(albums))
			printMenu(albums, selected)
		}
	}
}

func printMenu(albums []Album, selected int) {
	fmt.Println(ColorCyan + "Use ↑/↓ arrows, Enter to select, Esc/q to cancel" + ColorReset)
	fmt.Println()

	for i, album := range albums {
		artistStr := strings.Join(album.Artists, ", ")
		if i == selected {
			fmt.Printf(ColorGreen+"→ %s"+ColorReset+" by "+ColorYellow+"%s"+ColorReset+" (%s)\n",
				album.Name, artistStr, album.ReleaseDate)
		} else {
			fmt.Printf("  "+ColorCyan+"%s"+ColorReset+" by %s (%s)\n",
				album.Name, artistStr, album.ReleaseDate)
		}
	}
}

func clearMenu(itemCount int) {
	for i := 0; i < itemCount+2; i++ {
		fmt.Print("\033[1A\033[2K")
	}
}

func showNumberedMenu(albums []Album) int {
	fmt.Println(ColorCyan + "\nSearch Results:" + ColorReset)
	fmt.Println()

	for i, album := range albums {
		artistStr := strings.Join(album.Artists, ", ")
		fmt.Printf("%s%d.%s "+ColorCyan+"%s"+ColorReset+" by "+ColorYellow+"%s"+ColorReset+" (%s)\n",
			ColorGreen, i+1, ColorReset, album.Name, artistStr, album.ReleaseDate)
	}

	fmt.Println()
	fmt.Print("Enter number (1-" + fmt.Sprint(len(albums)) + ") or 0 to cancel: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	var choice int
	_, err := fmt.Sscanf(input, "%d", &choice)
	if err != nil || choice < 0 || choice > len(albums) {
		return -1
	}

	if choice == 0 {
		return -1
	}

	return choice - 1
}
