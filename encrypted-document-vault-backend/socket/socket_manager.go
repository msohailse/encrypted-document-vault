package socket

import (
	"encoding/json"
	"ev/repositories"
	"ev/services"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Message structure for named events
type Message struct {
	Name string      `json:"name"`
	Data interface{} `json:"data"`
}

// ShareLinkAccessData structure for share-link-access event
type ShareLinkAccessData struct {
	IP              string  `json:"ip"`
	Fingerprint     string  `json:"fingerprint"`
	ShareLink       *string `json:"shareLink,omitempty"`
	ExpiryTimeInMin *string `json:"expiryTimeInMin"`
	UserId          *string `json:"userId,omitempty"`
	ShareId         string  `json:"shareId"`
}

// WebSocketManager manages WebSocket connections
type WebSocketManager struct {
	connections map[string]map[*websocket.Conn]bool // shareID -> set of connections
	mutex       sync.RWMutex
}

// NewWebSocketManager creates a new WebSocket manager
func NewWebSocketManager() *WebSocketManager {
	return &WebSocketManager{
		connections: make(map[string]map[*websocket.Conn]bool),
	}
}

// AddConnection adds a WebSocket connection for a specific share
func (wm *WebSocketManager) AddConnection(shareID string, conn *websocket.Conn) {
	wm.mutex.Lock()
	defer wm.mutex.Unlock()

	if _, exists := wm.connections[shareID]; !exists {
		wm.connections[shareID] = make(map[*websocket.Conn]bool)
	}
	wm.connections[shareID][conn] = true
	log.Printf("Added WebSocket connection for share: %s", shareID)
}

// RemoveConnection removes a WebSocket connection for a shareID
func (wm *WebSocketManager) RemoveConnection(shareID string, conn *websocket.Conn) {
	wm.mutex.Lock()
	defer wm.mutex.Unlock()

	if conns, exists := wm.connections[shareID]; exists {
		if _, ok := conns[conn]; ok {
			conn.Close()
			delete(conns, conn)
			if len(conns) == 0 {
				delete(wm.connections, shareID)
			}
			log.Printf("Removed WebSocket connection for share: %s", shareID)
		}
	}
}

// BroadcastToShare sends a message to all connections for a specific share
func (wm *WebSocketManager) BroadcastToShare(shareID string, message interface{}) {
	wm.mutex.RLock()
	defer wm.mutex.RUnlock()

	if conns, exists := wm.connections[shareID]; exists {
		for conn := range conns {
			err := conn.WriteJSON(message)
			if err != nil {
				log.Printf("Error broadcasting to share %s: %v", shareID, err)
				go wm.RemoveConnection(shareID, conn) // async removal of broken connection
			}
		}
	}
}

// BroadcastToAll sends a message to all active connections
func (wm *WebSocketManager) BroadcastToAll(message interface{}) {
	wm.mutex.RLock()
	defer wm.mutex.RUnlock()

	for shareID, conns := range wm.connections {
		for conn := range conns {
			err := conn.WriteJSON(message)
			if err != nil {
				log.Printf("Error broadcasting to share %s: %v", shareID, err)
				go wm.RemoveConnection(shareID, conn)
			}
		}
	}
}

// BroadcastToUser sends a message to all connections for a specific user
func (wm *WebSocketManager) BroadcastToUser(userID string, message interface{}) {
	wm.mutex.RLock()
	defer wm.mutex.RUnlock()

	if conns, exists := wm.connections[userID]; exists {
		for conn := range conns {
			err := conn.WriteJSON(message)
			if err != nil {
				log.Printf("Error broadcasting to user %s: %v", userID, err)
				go wm.RemoveConnection(userID, conn)
			}
		}
	}
}

// GetConnectionCount returns the number of active connections
func (wm *WebSocketManager) GetConnectionCount() int {
	wm.mutex.RLock()
	defer wm.mutex.RUnlock()
	return len(wm.connections)
}

var shareRepo repositories.ShareRepository
var wsManager *WebSocketManager
var rabbitMQService *services.RabbitMQService

func InitSharedFileService(collection *mongo.Collection, wsMgr *WebSocketManager, rmqService *services.RabbitMQService) {
	shareRepo = repositories.NewMongoShareRepository(collection)
	wsManager = wsMgr
	rabbitMQService = rmqService

	// Start consuming RabbitMQ events
	if rabbitMQService != nil {
		err := rabbitMQService.ConsumeShareDeletions(onShareDeleted)
		if err != nil {
			log.Printf("Failed to start RabbitMQ consumer: %v", err)
		}
	}
}

// onShareDeleted handles RabbitMQ share deletion events
func onShareDeleted(event services.ShareDeletionEvent) {
	log.Printf("Received share deletion event: %+v", event)

	if wsManager != nil {
		wsManager.BroadcastToShare(event.ShareID, Message{
			Name: "share-deleted",
			Data: map[string]interface{}{
				"shareId": event.ShareID,
				"message": "Share has been deleted by owner",
			},
		})
		wsManager.BroadcastToUser(event.UserID, Message{
			Name: "share-deleted",
			Data: map[string]interface{}{
				"shareId": event.ShareID,
				"message": "Share has been deleted by owner",
			},
		})
	}
}

// SendEvent sends a named event with data to a single client connection
func SendEvent(conn *websocket.Conn, eventName string, data interface{}) error {
	msg := Message{
		Name: eventName,
		Data: data,
	}
	return conn.WriteJSON(msg)
}

// SocketHandler handles websocket connections
func SocketHandler(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer func() {
		// Cleanup: remove this connection from all shareIDs if needed
		// (Optional: track reverse map for efficient removal)
		conn.Close()
	}()

	SendEvent(conn, "welcome", "Hello from server!")

	for {
		var msg Message
		if err := conn.ReadJSON(&msg); err != nil {
			log.Println("Read error:", err)
			break
		}
		log.Printf("Received: %s - %v\n", msg.Name, msg.Data)

		switch msg.Name {
		case "register":
			dataMap, ok := msg.Data.(map[string]interface{})
			if !ok {
				break
			}
			jsonBytes, _ := json.Marshal(dataMap)
			var accessData ShareLinkAccessData
			if err := json.Unmarshal(jsonBytes, &accessData); err == nil {
				if wsManager != nil {
					wsManager.AddConnection(*accessData.UserId, conn)
				}
			}

		case "delete-share":
			dataMap, ok := msg.Data.(map[string]interface{})
			if !ok {
				break
			}
			jsonBytes, _ := json.Marshal(dataMap)
			var accessData ShareLinkAccessData
			if err := json.Unmarshal(jsonBytes, &accessData); err == nil {
				if wsManager != nil {
					wsManager.RemoveConnection(accessData.ShareId, conn)
				}
			}
			//broadcast to all users that the share has been deleted
			if wsManager != nil {
				wsManager.BroadcastToShare(accessData.ShareId, Message{
					Name: "share-deleted",
					Data: map[string]interface{}{
						"shareId": accessData.ShareId,
						"message": "Share has been deleted by owner",
					},
				})
			}

		case "share-link-access":
			dataMap, ok := msg.Data.(map[string]interface{})
			if !ok {
				continue
			}
			jsonBytes, _ := json.Marshal(dataMap)
			fmt.Print("allowed going to start go routine to track it")
			var accessData ShareLinkAccessData
			if err := json.Unmarshal(jsonBytes, &accessData); err == nil {
				ctx := c.Request.Context()
				clientIP := c.ClientIP()
				hasVisited, _ := shareRepo.HasVisited(ctx, accessData.ShareId, clientIP, accessData.Fingerprint)
				handleShareLinkAccess(conn, c, accessData, clientIP, hasVisited)
			}

		case "check-if-is-allowed-to-access":
			var globalError error = nil
			var accessData ShareLinkAccessData
			var clientIP string

			dataMap, ok := msg.Data.(map[string]interface{})
			if !ok {
				fmt.Print("what the fuck is going on")
				continue
			}
			jsonBytes, err := json.Marshal(dataMap)
			if err != nil {
				globalError = err
			} else if err := json.Unmarshal(jsonBytes, &accessData); err != nil {
				globalError = err
			} else {
				ctx := c.Request.Context()
				clientIP = c.ClientIP()
				hasVisited, err := shareRepo.HasVisited(ctx, accessData.ShareId, clientIP, accessData.Fingerprint)
				if err != nil {
					globalError = err
				} else {
					allowed := !hasVisited
					SendEvent(conn, "is-allowed-to-access", map[string]interface{}{
						"allowed":     allowed,
						"fingerprint": accessData.Fingerprint,
						"shareId":     accessData.ShareId,
						"ip":          clientIP,
						"hasVisited":  hasVisited,
					})
				}
			}
			if globalError != nil {
				SendEvent(conn, "is-allowed-to-access", map[string]interface{}{
					"error":       globalError.Error(),
					"allowed":     false,
					"fingerprint": accessData.Fingerprint,
					"shareId":     accessData.ShareId,
					"ip":          clientIP,
				})
			}

		case "leave-share":
			dataMap, ok := msg.Data.(map[string]interface{})
			if !ok {
				break
			}
			shareId, _ := dataMap["shareId"].(string)
			fingerprint, _ := dataMap["fingerprint"].(string)
			ip, _ := dataMap["ip"].(string)
			idOfShareFile, err := primitive.ObjectIDFromHex(shareId)
			if err == nil {
				record, err := shareRepo.GetById(c, idOfShareFile)
				if err == nil && record.UserId != primitive.NilObjectID {
					ownerUserId := record.UserId.Hex()
					wsManager.BroadcastToUser(ownerUserId, Message{
						Name: "remove-eye",
						Data: map[string]interface{}{
							"shareId":     shareId,
							"fingerprint": fingerprint,
							"ip":          ip,
						},
					})
				}
			}
		}
	}
}

func handleShareLinkAccess(conn *websocket.Conn, c *gin.Context, accessData ShareLinkAccessData, clientIP string, hasVisited bool) {
	minutes := 1
	idOfShareFile, err := primitive.ObjectIDFromHex(accessData.ShareId)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid sharedId"})
		return
	}
	record, err := shareRepo.GetById(c, idOfShareFile)
	if err == nil {
		if len(record.ExpiryTimeInMin) > 0 {
			if m, err := strconv.Atoi(record.ExpiryTimeInMin); err == nil {
				minutes = m
			}
		}
		// Also broadcast to the userId if present
		if record.UserId != primitive.NilObjectID {
			ownerUserId := record.UserId.Hex()
			wsManager.BroadcastToUser(ownerUserId, Message{
				Name: "add-eye",
				Data: map[string]interface{}{
					"allowed":     true,
					"fingerprint": accessData.Fingerprint,
					"shareId":     accessData.ShareId,
					"ip":          clientIP,
					"hasVisited":  hasVisited,
				},
			})
		}
	}

	fmt.Println("minutes to expire", minutes)
	ctx := c.Request.Context()
	shareLink := ""
	if accessData.ShareLink != nil {
		shareLink = *accessData.ShareLink
	}

	// Register WebSocket connection for this share
	if wsManager != nil {
		wsManager.AddConnection(accessData.ShareId, conn)
	}

	startTimer(
		shareLink+fmt.Sprint(minutes),
		accessData.Fingerprint,
		accessData.ShareId,
		minutes,
		func(socketID, fingerprint, shareId string) {
			log.Printf("Timer expired for socketID: %s, fingerprint: %s, shareId: %s\n", socketID, fingerprint, shareId)
			wsManager.BroadcastToShare(shareId, Message{
				Name: "share-link-expired",
				Data: map[string]interface{}{
					"fingerprint": fingerprint,
					"shareId":     shareId,
				},
			})
			err := shareRepo.AddVisit(ctx, shareId, clientIP, fingerprint)
			if err != nil {
				log.Printf("Failed to update visited array: %v", err)
			}
			wsManager.RemoveConnection(shareId, conn)
		},
	)
	log.Printf("Fingerprint: %s, ShareLink: %v\n", accessData.Fingerprint, accessData.ShareLink)
	SendEvent(conn, "share-link-access-ack", "Share link access received!")

	// Notify the owner (userId) of the share if available
	if err == nil && record.UserId != primitive.NilObjectID {
		ownerUserId := record.UserId.Hex()
		wsManager.BroadcastToUser(ownerUserId, Message{
			Name: "add-eye",
			Data: map[string]interface{}{
				"allowed":     true,
				"fingerprint": accessData.Fingerprint,
				"shareId":     accessData.ShareId,
				"ip":          clientIP,
				"hasVisited":  hasVisited,
			},
		})
	}
}

func startTimer(socketID string, fingerprint string, shareId string, minutes int, onDone func(string, string, string)) {
	go func() {
		time.Sleep(time.Duration(minutes) * time.Minute)
		onDone(socketID, fingerprint, shareId)
	}()
}
