package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hugolgst/rich-go/client"
)

type Config struct {
	ClientID   string `json:"client_id"`
	State      string `json:"state_format"`   // Línea 2
	Details    string `json:"details_format"` // Línea 1
	LargeImage string `json:"large_image"`
	SmallImage string `json:"small_image"`
	ButtonText string `json:"button_text"`
}

var defaultConfig = Config{
	ClientID:   "1495982264666816563",
	State:      "{bar}",
	Details:    "{title} - {artist}",
	LargeImage: "{image}",
	SmallImage: "",
	ButtonText: "",
}

var currentConfig Config

func loadConfig() {
	execPath, err := os.Executable()
	if err != nil {
		currentConfig = defaultConfig
		return
	}
	dir := filepath.Dir(execPath)
	configPath := filepath.Join(dir, "config.json")

	file, err := os.Open(configPath)
	if err != nil {
		saveConfig(configPath, defaultConfig)
		currentConfig = defaultConfig
		return
	}
	defer file.Close()

	bytes, _ := io.ReadAll(file)
	json.Unmarshal(bytes, &currentConfig)
}

func saveConfig(path string, cfg Config) {
	bytes, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(path, bytes, 0644)
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type TrackData struct {
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Duration int    `json:"duration"`
	Progress int    `json:"progress"`
	IsPaused bool   `json:"isPaused"`
	Image    string `json:"image,omitempty"`
	URL      string `json:"url,omitempty"`
}

var discordConnected = false

func connectDiscord() error {
	if discordConnected {
		return nil
	}
	err := client.Login(currentConfig.ClientID)
	if err != nil {
		return err
	}
	discordConnected = true
	log.Println("✅ [Discord RPC] Conectado exitosamente")
	return nil
}

func disconnectDiscord() {
	if discordConnected {
		client.Logout()
		discordConnected = false
		log.Println("❌ [Discord RPC] Desconectado")
	}
}

func generateProgressBar(progressMs, totalMs int) string {
	if totalMs <= 0 {
		return ""
	}
	progressSec := progressMs / 1000
	totalSec := totalMs / 1000

	progressStr := fmt.Sprintf("%d:%02d", progressSec/60, progressSec%60)
	totalStr := fmt.Sprintf("%d:%02d", totalSec/60, totalSec%60)

	length := 8
	ratio := float64(progressMs) / float64(totalMs)
	pos := int(ratio * float64(length))
	if pos >= length {
		pos = length - 1
	}
	if pos < 0 {
		pos = 0
	}

	bar := ""
	for i := 0; i < length; i++ {
		if i == pos {
			bar += "●"
		} else if i < pos {
			bar += "━"
		} else {
			bar += "─"
		}
	}
	return fmt.Sprintf("%s %s %s", progressStr, bar, totalStr)
}

func formatString(format string, data TrackData) string {
	str := strings.ReplaceAll(format, "{title}", data.Title)
	str = strings.ReplaceAll(str, "{artist}", data.Artist)
	str = strings.ReplaceAll(str, "{album}", data.Album)
	str = strings.ReplaceAll(str, "{bar}", generateProgressBar(data.Progress, data.Duration))
	return str
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	connectDiscord()
	var lastActivityUpdate time.Time

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("🔴 [WebSocket] Desconexion de Spotify.")
			break
		}

		var data TrackData
		if err := json.Unmarshal(message, &data); err != nil {
			continue
		}

		if data.IsPaused {
			disconnectDiscord()
			continue
		}

		if !discordConnected {
			connectDiscord()
		}

		if discordConnected {
			// Throttle The rate limit de Discord a 2-3 seg
			if time.Since(lastActivityUpdate) < 3*time.Second {
				continue
			}
			lastActivityUpdate = time.Now()

			stateStr := formatString(currentConfig.State, data)
			detailsStr := formatString(currentConfig.Details, data)

			largeImg := currentConfig.LargeImage
			if largeImg == "{image}" {
				largeImg = data.Image
				if largeImg == "" {
					largeImg = "spotify-large"
				}
			}

			var buttons []*client.Button
			if currentConfig.ButtonText != "" && data.URL != "" {
				buttons = append(buttons, &client.Button{
					Label: currentConfig.ButtonText,
					Url:   data.URL,
				})
			}

			// Actualiza Discord
			activity := client.Activity{
				State:      stateStr,
				Details:    detailsStr,
				LargeImage: largeImg,
				LargeText:  data.Album,
				Buttons:    buttons,
			}
			err = client.SetActivity(activity)

			if err != nil {
				discordConnected = false
			}
		}
	}

	disconnectDiscord()
}

func main() {
	loadConfig()

	http.HandleFunc("/ws", handleWebSocket)

	port := "8410"
	log.Printf("🚀 Servidor Go originado en port %s\n", port)
	http.ListenAndServe(":"+port, nil)
}
