package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const (
	Version    = "1.0.0"
	ConfigFile = ".devshare"
)

type Config struct {
	APIKey    string `json:"api_key"`
	ServerURL string `json:"server_url"`
	Email     string `json:"email"`
}

type Route struct {
	Path      string `json:"path"`
	LocalPort int    `json:"local_port"`
}

type Project struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Subdomain string  `json:"subdomain"`
	Routes    []Route `json:"routes"`
}

var (
	config     Config
	configPath string
)

func main() {
	// Define CLI commands
	loginCmd := flag.NewFlagSet("login", flag.ExitOnError)
	shareCmd := flag.NewFlagSet("share", flag.ExitOnError)
	projectsCmd := flag.NewFlagSet("projects", flag.ExitOnError)
	versionCmd := flag.NewFlagSet("version", flag.ExitOnError)

	// Share command flags
	projectID := shareCmd.Int("project", 0, "Project ID to share")
	ports := shareCmd.String("ports", "", "Port mappings (e.g., '/:3000,/api:8000')")

	// Load config
	home, _ := os.UserHomeDir()
	configPath = filepath.Join(home, ConfigFile)
	loadConfig()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "login":
		loginCmd.Parse(os.Args[2:])
		handleLogin()
	case "share":
		shareCmd.Parse(os.Args[2:])
		handleShare(*projectID, *ports)
	case "projects":
		projectsCmd.Parse(os.Args[2:])
		handleProjects()
	case "version":
		versionCmd.Parse(os.Args[2:])
		fmt.Printf("devshare CLI v%s\n", Version)
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("DevShare CLI - Share your local development environment")
	fmt.Println("\nUsage:")
	fmt.Println("  devshare login                    - Login to your account")
	fmt.Println("  devshare share [options]          - Start sharing your local services")
	fmt.Println("  devshare projects                 - List your projects")
	fmt.Println("  devshare version                  - Show version")
	fmt.Println("\nShare Options:")
	fmt.Println("  --project <id>                    - Project ID to use")
	fmt.Println("  --ports <mappings>                - Port mappings (e.g., '/:3000,/api:8000,/admin:8080')")
	fmt.Println("\nExamples:")
	fmt.Println("  devshare share --project 1 --ports '/:3000,/api:8000'")
}

func loadConfig() {
	data, err := os.ReadFile(configPath)
	if err != nil {
		// Check for environment variable, otherwise default to localhost for local testing
		if serverURL := os.Getenv("DEVSHARE_SERVER_URL"); serverURL != "" {
			config.ServerURL = serverURL
		} else {
			config.ServerURL = "http://localhost:8080"
		}
		return
	}
	json.Unmarshal(data, &config)
	if config.ServerURL == "" {
		// Check for environment variable, otherwise default to localhost for local testing
		if serverURL := os.Getenv("DEVSHARE_SERVER_URL"); serverURL != "" {
			config.ServerURL = serverURL
		} else {
			config.ServerURL = "http://localhost:8080"
		}
	}
}

func saveConfig() error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0600)
}

func handleLogin() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	fmt.Print("Password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	// Login request
	loginData := map[string]string{
		"email":    email,
		"password": password,
	}
	jsonData, _ := json.Marshal(loginData)

	resp, err := http.Post(config.ServerURL+"/api/auth/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Login failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("Login failed: %s", body)
	}

	var result struct {
		Token string `json:"token"`
		User  struct {
			Email string `json:"email"`
			Name  string `json:"name"`
		} `json:"user"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	// Create API key
	req, _ := http.NewRequest("POST", config.ServerURL+"/api/api-keys", bytes.NewBuffer([]byte(`{"name":"CLI"}`)))
	req.Header.Set("Authorization", "Bearer "+result.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("Failed to create API key: %v", err)
	}
	defer resp.Body.Close()

	var keyResult struct {
		APIKey string `json:"api_key"`
	}
	json.NewDecoder(resp.Body).Decode(&keyResult)

	config.APIKey = keyResult.APIKey
	config.Email = email
	saveConfig()

	fmt.Println("\n✓ Login successful!")
	fmt.Printf("Logged in as: %s (%s)\n", result.User.Name, result.User.Email)
}

func handleProjects() {
	if config.APIKey == "" {
		log.Fatal("Not logged in. Run 'devshare login' first.")
	}

	req, _ := http.NewRequest("GET", config.ServerURL+"/api/projects", nil)
	req.Header.Set("Authorization", "Bearer "+config.APIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("Failed to fetch projects: %v", err)
	}
	defer resp.Body.Close()

	var projects []Project
	json.NewDecoder(resp.Body).Decode(&projects)

	if len(projects) == 0 {
		fmt.Println("No projects found. Create one at https://devshare.dev/dashboard")
		return
	}

	fmt.Println("\nYour Projects:")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	for _, p := range projects {
		fmt.Printf("\nID: %d\n", p.ID)
		fmt.Printf("Name: %s\n", p.Name)
		fmt.Printf("Subdomain: %s\n", p.Subdomain)
		fmt.Printf("Public URL: https://%s.devshare.dev\n", p.Subdomain)
		if len(p.Routes) > 0 {
			fmt.Println("Routes:")
			for _, r := range p.Routes {
				fmt.Printf("  %s -> localhost:%d\n", r.Path, r.LocalPort)
			}
		}
	}
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

func handleShare(projectID int, portsStr string) {
	if config.APIKey == "" {
		log.Fatal("Not logged in. Run 'devshare login' first.")
	}

	if projectID == 0 {
		log.Fatal("Project ID required. Use --project <id>")
	}

	// Parse port mappings
	routes := parseRoutes(portsStr)
	if len(routes) == 0 {
		log.Fatal("No valid port mappings provided. Use --ports '/:3000,/api:8000'")
	}

	// Connect to tunnel server
	wsURL := strings.Replace(config.ServerURL, "https://", "wss://", 1)
	wsURL = strings.Replace(wsURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "http://", "ws://", 1)
	wsURL += "/api/tunnels/connect"

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		log.Fatalf("Failed to connect to tunnel server: %v", err)
	}
	defer conn.Close()

	// Send handshake
	handshake := map[string]interface{}{
		"project_id": projectID,
		"api_key":    config.APIKey,
		"routes":     routes,
	}
	if err := conn.WriteJSON(handshake); err != nil {
		log.Fatalf("Failed to send handshake: %v", err)
	}

	// Wait for connection confirmation
	var response map[string]interface{}
	if err := conn.ReadJSON(&response); err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}

	if response["error"] != nil {
		log.Fatalf("Connection failed: %v", response["error"])
	}

	publicURL := response["public_url"].(string)
	fmt.Println("\n✓ Tunnel established!")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Public URL: %s\n", publicURL)
	fmt.Println("\nRoute Mappings:")
	for path, port := range routes {
		fmt.Printf("  %s%s -> localhost:%d\n", publicURL, path, port)
	}
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("\nPress Ctrl+C to stop sharing...")

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start request handler
	go handleRequests(conn, routes)

	// Keep alive with ping/pong
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := conn.WriteJSON(map[string]string{"type": "ping"}); err != nil {
				log.Println("Connection lost")
				return
			}
		case <-sigChan:
			fmt.Println("\n\nShutting down tunnel...")
			return
		}
	}
}

func parseRoutes(portsStr string) map[string]int {
	routes := make(map[string]int)
	if portsStr == "" {
		return routes
	}

	pairs := strings.Split(portsStr, ",")
	for _, pair := range pairs {
		parts := strings.Split(strings.TrimSpace(pair), ":")
		if len(parts) == 2 {
			path := parts[0]
			var port int
			fmt.Sscanf(parts[1], "%d", &port)
			if port > 0 {
				routes[path] = port
			}
		}
	}
	return routes
}

func handleRequests(conn *websocket.Conn, routes map[string]int) {
	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}

		if msg["type"] == "request" {
			go forwardRequest(conn, msg, routes)
		}
	}
}

func forwardRequest(conn *websocket.Conn, msg map[string]interface{}, routes map[string]int) {
	requestID := msg["request_id"].(string)
	path := msg["path"].(string)
	method := msg["method"].(string)

	// Find matching route and strip the prefix
	var localPort int
	var matchedPrefix string
	for routePath, port := range routes {
		if strings.HasPrefix(path, routePath) {
			// Use longest match
			if len(routePath) > len(matchedPrefix) {
				localPort = port
				matchedPrefix = routePath
			}
		}
	}

	if localPort == 0 {
		conn.WriteJSON(map[string]interface{}{
			"type":       "response",
			"request_id": requestID,
			"status":     404,
			"error":      "No matching route",
		})
		return
	}

	// Strip the route prefix from the path
	localPath := path
	if matchedPrefix != "/" {
		localPath = strings.TrimPrefix(path, matchedPrefix)
		// Ensure path starts with /
		if !strings.HasPrefix(localPath, "/") {
			localPath = "/" + localPath
		}
	}

	// Forward to local service
	localURL := fmt.Sprintf("http://localhost:%d%s", localPort, localPath)
	log.Printf("Forwarding %s -> %s (matched prefix: %s)", path, localURL, matchedPrefix)

	// Get body from message - Go sends []byte as base64-encoded string in JSON
	var bodyReader io.Reader
	if bodyData, ok := msg["body"].(string); ok && bodyData != "" {
		// Decode base64
		decoded, err := base64.StdEncoding.DecodeString(bodyData)
		if err != nil {
			log.Printf("Failed to decode body: %v", err)
			bodyReader = strings.NewReader(bodyData) // Fallback to raw string
		} else {
			log.Printf("Decoded body: %s", string(decoded))
			bodyReader = bytes.NewReader(decoded)
		}
	} else if bodyBytes, ok := msg["body"].([]byte); ok && len(bodyBytes) > 0 {
		log.Printf("Body as bytes: %s", string(bodyBytes))
		bodyReader = bytes.NewReader(bodyBytes)
	} else {
		log.Printf("No body found in message")
	}

	req, _ := http.NewRequest(method, localURL, bodyReader)

	// Copy headers from message
	if headers, ok := msg["headers"].(map[string]interface{}); ok {
		for key, value := range headers {
			if strValue, ok := value.(string); ok {
				req.Header.Set(key, strValue)
			} else if arrValue, ok := value.([]interface{}); ok && len(arrValue) > 0 {
				if strVal, ok := arrValue[0].(string); ok {
					req.Header.Set(key, strVal)
				}
			}
		}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		conn.WriteJSON(map[string]interface{}{
			"type":       "response",
			"request_id": requestID,
			"status":     502,
			"error":      err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	conn.WriteJSON(map[string]interface{}{
		"type":       "response",
		"request_id": requestID,
		"status":     resp.StatusCode,
		"headers":    resp.Header,
		"body":       body,
	})

	log.Printf("%s %s -> localhost:%d [%d]", method, path, localPort, resp.StatusCode)
}
