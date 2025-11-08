package sse

import (
	"log"
	"sync"
)

type Manager struct {
	clients map[int]chan []byte
	mu      sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		clients: make(map[int]chan []byte),
	}
}

func (m *Manager) AddClient(userID int) chan []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	ch, ok := m.clients[userID]
	if !ok {
		ch = make(chan []byte, 10000)
		m.clients[userID] = ch
	}
	return ch
}

func (m *Manager) RemoveClient(userID int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.clients, userID)
}

func (m *Manager) Send(userID int, msg []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ch, ok := m.clients[userID]

	if !ok {
		log.Print("User not registered")
	}

	select {
	case ch <- msg:
	default:
		log.Print("Channel full for this user")
	}
}
