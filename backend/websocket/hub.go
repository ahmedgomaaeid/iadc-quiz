package websocket

type Hub struct {
	clients            map[*Client]bool
	Register           chan *Client
	unregister         chan *Client
	broadcast          chan []byte
	rooms              map[string]map[*Client]bool
	participantClients map[string]*Client
}

func NewHub() *Hub {
	return &Hub{
		clients:            make(map[*Client]bool),
		Register:           make(chan *Client),
		unregister:         make(chan *Client),
		broadcast:          make(chan []byte),
		rooms:              make(map[string]map[*Client]bool),
		participantClients: make(map[string]*Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.clients[client] = true
			h.participantClients[client.ParticipantID] = client
			if _, ok := h.rooms[client.quizID]; !ok {
				h.rooms[client.quizID] = make(map[*Client]bool)
			}
			h.rooms[client.quizID][client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.participantClients, client.ParticipantID)
				close(client.send)
				for quizID, clients := range h.rooms {
					if _, ok := clients[client]; ok {
						delete(h.rooms[quizID], client)
					}
				}
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}

func (h *Hub) SendToParticipant(participantID string, message []byte) {
	if client, ok := h.participantClients[participantID]; ok {
		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(h.clients, client)
			delete(h.participantClients, participantID)
		}
	}
}

func (h *Hub) BroadcastToRoom(roomID string, message []byte) {
	if room, ok := h.rooms[roomID]; ok {
		for client := range room {
			select {
			case client.send <- message:
			default:
				close(client.send)
				delete(h.clients, client)
				delete(room, client)
			}
		}
	}
}
