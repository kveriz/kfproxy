package storage

import (
	"fmt"
	"log"
	"sync"
)

type InMemory struct {
	topicContent map[string]map[string]map[string]interface{}
	mu           sync.Mutex
}

func New() *InMemory {
	return &InMemory{
		topicContent: make(map[string]map[string]map[string]interface{}),
	}
}

func (m *InMemory) Flush() {
	m.mu.Lock()
	defer m.mu.Unlock()

	clear(m.topicContent)
}

func (m *InMemory) AddOrReplace(t *string, uuid string, v map[string]interface{}) []InMemory {
	m.mu.Lock()
	defer m.mu.Unlock()

	// tmp := make(map[string]interface{}, 0)
	// if val, exists := m.topicContent[t]; exists {
	// 	tmp = val
	// 	tmp = append(tmp, v)
	// 	m.topicContent[t] = tmp
	// } else {
	// 	tmp = append(tmp, v)
	// 	m.topicContent[t] = tmp
	// }

	// log.Println(t)
	// log.Println(&t)
	//
	// log.Println(v)
	//
	// log.Println(m.String())

	if _, ok := m.topicContent[*t]; !ok {
		m.topicContent[*t] = make(map[string]map[string]interface{})
		m.topicContent[*t][uuid] = v
	} else {
		m.topicContent[*t][uuid] = v
	}

	// log.Println(m.String())
	return nil
}

func (m *InMemory) GetMessageFromTopicByKey(t, id string) map[string]interface{} {
	var res map[string]interface{}

	if val, ok := m.topicContent[t][id]; !ok {
		log.Printf("Message with id %s was not found in %s topic's storage", id, t)
		return nil
	} else {
		res = val
	}

	return res
}

func (m *InMemory) String() string {
	return fmt.Sprintf("%v", m.topicContent)
}
