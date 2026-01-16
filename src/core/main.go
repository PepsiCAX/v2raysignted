package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/v2raysignted/src/core/abstraction"
	"github.com/v2raysignted/src/core/config"
	"github.com/v2raysignted/src/core/network"
)

type App struct {
	configManager *config.Manager
	engineFactory *abstraction.EngineFactory
	currentEngine abstraction.Engine
	server        *http.Server
	upgrader      websocket.Upgrader
	clients       map[*websocket.Conn]bool
	clientsMutex  sync.RWMutex
	isConnected   bool
	connectionMutex sync.RWMutex
}

func NewApp() *App {
	configManager := config.NewManager()
	engineFactory := &abstraction.EngineFactory{}

	app := &App{
		configManager: configManager,
		engineFactory: engineFactory,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow connections from any origin in development
			},
		},
		clients:     make(map[*websocket.Conn]bool),
		isConnected: false,
	}

	return app
}

func (a *App) Start() error {
	// Initialize configuration
	if err := a.configManager.Load(); err != nil {
		log.Printf("Warning: Could not load configuration: %v", err)
	}

	// Setup routes
	router := mux.NewRouter()
	router.HandleFunc("/api/connect", a.handleConnect).Methods("POST")
	router.HandleFunc("/api/disconnect", a.handleDisconnect).Methods("POST")
	router.HandleFunc("/api/status", a.handleStatus).Methods("GET")
	router.HandleFunc("/api/servers", a.handleServers).Methods("GET")
	router.HandleFunc("/api/config", a.handleConfig).Methods("GET", "POST")
	router.HandleFunc("/api/stats", a.handleStats).Methods("GET")
	router.HandleFunc("/ws", a.handleWebSocket)

	// Start HTTP server
	a.server = &http.Server{
		Addr:    "127.0.0.1:3001",
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Println("Starting V2raySignted core server on 127.0.0.1:3001")
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Setup graceful shutdown
	a.setupGracefulShutdown()

	return nil
}

func (a *App) setupGracefulShutdown() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Shutting down gracefully...")

		// Disconnect if connected
		if a.isConnected {
			a.disconnect()
		}

		// Close WebSocket connections
		a.clientsMutex.Lock()
		for client := range a.clients {
			client.Close()
		}
		a.clientsMutex.Unlock()

		// Shutdown server
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := a.server.Shutdown(ctx); err != nil {
			log.Printf("Server forced to shutdown: %v", err)
		}

		log.Println("Shutdown complete")
		os.Exit(0)
	}()
}

func (a *App) handleConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServerID string `json:"serverId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := a.connect(req.ServerID); err != nil {
		http.Error(w, fmt.Sprintf("Failed to connect: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "connected"})
}

func (a *App) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if err := a.disconnect(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to disconnect: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "disconnected"})
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	a.connectionMutex.RLock()
	status := map[string]interface{}{
		"isConnected": a.isConnected,
		"server":      nil,
	}
	a.connectionMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (a *App) handleServers(w http.ResponseWriter, r *http.Request) {
	servers := []map[string]interface{}{
		{
			"id":       "server1",
			"name":     "US West",
			"location": "Los Angeles, CA",
			"protocol": "v2ray",
			"ping":     45,
			"load":     30,
		},
		{
			"id":       "server2",
			"name":     "EU Central",
			"location": "Frankfurt, DE",
			"protocol": "xray",
			"ping":     25,
			"load":     45,
		},
		{
			"id":       "server3",
			"name":     "Asia Pacific",
			"location": "Tokyo, JP",
			"protocol": "wireguard",
			"ping":     120,
			"load":     20,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servers)
}

func (a *App) handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		config := a.configManager.GetConfig()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(config)
	} else if r.Method == "POST" {
		var newConfig map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&newConfig); err != nil {
			http.Error(w, "Invalid config", http.StatusBadRequest)
			return
		}

		if err := a.configManager.SaveConfig(newConfig); err != nil {
			http.Error(w, "Failed to save config", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "saved"})
	}
}

func (a *App) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]interface{}{
		"upload":   "1.2 MB/s",
		"download": "2.4 MB/s",
		"latency":  35,
		"uptime":   "2h 15m",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (a *App) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	a.clientsMutex.Lock()
	a.clients[conn] = true
	a.clientsMutex.Unlock()

	defer func() {
		a.clientsMutex.Lock()
		delete(a.clients, conn)
		a.clientsMutex.Unlock()
		conn.Close()
	}()

	// Send initial status
	a.sendStatusUpdate()

	// Keep connection alive and handle messages
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (a *App) connect(serverID string) error {
	a.connectionMutex.Lock()
	defer a.connectionMutex.Unlock()

	if a.isConnected {
		return fmt.Errorf("already connected")
	}

	// Create engine based on server configuration
	engine, err := a.engineFactory.NewEngine(abstraction.V2Ray) // Default to V2Ray for now
	if err != nil {
		return err
	}

	config := abstraction.EngineConfig{
		Type:   abstraction.V2Ray,
		Server: "example.v2ray.server.com",
		Port:   443,
	}

	if err := engine.Connect(config); err != nil {
		return err
	}

	a.currentEngine = engine
	a.isConnected = true

	a.sendStatusUpdate()
	return nil
}

func (a *App) disconnect() error {
	a.connectionMutex.Lock()
	defer a.connectionMutex.Unlock()

	if !a.isConnected || a.currentEngine == nil {
		return nil
	}

	if err := a.currentEngine.Disconnect(); err != nil {
		return err
	}

	a.currentEngine = nil
	a.isConnected = false

	a.sendStatusUpdate()
	return nil
}

func (a *App) sendStatusUpdate() {
	a.clientsMutex.RLock()
	defer a.clientsMutex.RUnlock()

	a.connectionMutex.RLock()
	status := map[string]interface{}{
		"type":        "status_update",
		"isConnected": a.isConnected,
		"timestamp":   time.Now().Unix(),
	}
	a.connectionMutex.RUnlock()

	message, _ := json.Marshal(status)

	for client := range a.clients {
		if err := client.WriteMessage(websocket.TextMessage, message); err != nil {
			log.Printf("Failed to send status update: %v", err)
			client.Close()
			delete(a.clients, client)
		}
	}
}

func main() {
	app := NewApp()
	if err := app.Start(); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}

	// Keep the main goroutine alive
	select {}
}