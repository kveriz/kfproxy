package client

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"

	inmem "github.com/kveriz/kfproxy/internal/storage"
)

type Consumer struct {
	consumer *kafka.Consumer
	storage  inmem.InMemory
	filters  []string
}

func NewConsumer(c KFConfig) *Consumer {
	consumer, err := kafka.NewConsumer(c.CFG)

	if err != nil {
		log.Fatal(err)
	}

	check, ok := os.LookupEnv("FILTER_BY")
	if !ok {
		log.Fatal("Can't parse filters list")
	}

	filters := strings.Split(check, ",")

	log.Println("filter by:", filters)

	return &Consumer{
		consumer: consumer,
		storage:  *inmem.New(),
		filters:  filters,
	}
}

func (c *Consumer) GetMessageByKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}

	key := r.URL.Query().Get("messageKey")
	topic := r.URL.Query().Get("topic")

	res := c.storage.GetMessageFromTopicByKey(topic, key)

	var response []byte
	var err error

	if res != nil {
		if response, err = json.Marshal(res); err != nil {
			log.Println("marshaling error:", err)
			w.WriteHeader(http.StatusInternalServerError)
		}
		w.Write(response)
	} else {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("Message with key %s does not exist", key)))
	}

}

func (c *Consumer) GetMessageByMdmId(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}

	if err := r.ParseForm(); err != nil {
		log.Println(err)
	}

	mdmId := r.PostForm.Get("mdmId")
	topic := r.PostForm.Get("topic")

	log.Println(topic)
	log.Println(mdmId)

	var response []byte
	var err error

	res := c.storage.GetMessageByMdmId(topic, mdmId, c.filters)

	if res != nil {
		if response, err = json.Marshal(res); err != nil {
			log.Println("marshaling error:", err)
			w.WriteHeader(http.StatusInternalServerError)
		}
		w.Write(response)
	} else {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("Message with mdmId %s does not exist", mdmId)))
	}
}
func (c *Consumer) Show(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}

	w.Write([]byte(c.storage.String()))
}

func (c *Consumer) Flush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(405)
		return
	}

	c.storage.Flush()
}

func (c *Consumer) GetTopics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}

	w.Write([]byte("I am working!"))
}

func (c *Consumer) Consume() {
	//var topics []string
	//
	//if tl, ok := os.LookupEnv("TOPIC_LIST"); ok {
	//	topics = strings.Split(tl, ",")
	//} else {
	//	log.Printf("topics list parsing error. Make shure TOPIC_LIST env variable exists")
	//}

	topicMask := ""

	// log.Println(c.consumer.String())

	list, err := c.consumer.GetMetadata(&topicMask, true, 1500)

	if err != nil {
		log.Printf("Get topics metadata error: %v", err)
	}

	var topics []string

	for _, v := range list.Topics {
		// log.Println(v.Topic)
		topics = append(topics, v.Topic)
	}

	// log.Println(topics)

	if err := c.consume(topics); err != nil {
		log.Fatal(err)
	}
}

// func (c *Consumer) isFiltered(message map[string]interface{}) (string, bool) {
// 	// log.Println("processing incoming message:", message)
// 	if message == nil {
// 		log.Println("args is nil. skip")
// 		return "", false
// 	}
//
// 	for _, filter := range c.filters {
// 		log.Println("processing incoming message:", message)
// 		for key := range message {
// 			log.Printf("try to apply %s filter to key: %v\n", filter, key)
// 			if key == filter {
// 				return fmt.Sprint(message[key]), true
// 			} else {
// 				var nest map[string]interface{}
//
// 				value, err := json.Marshal(message[key])
// 				if err != nil {
// 					log.Println("nested map marshaling error:", err)
// 					continue
// 				}
//
// 				log.Println(nest)
//
// 				err = json.Unmarshal(value, &nest)
//
// 				if err != nil {
// 					log.Println("nested map unmarshaling error:", err)
// 					continue
// 				}
//
// 				c.isFiltered(nest)
// 			}
// 		}
// 	}
//
// 	return "", false
// }

// func (c *Consumer) isFiltered(message map[string]interface{}) (string, bool) {
// 	if message == nil {
// 		return "", false
// 	}
//
// 	for _, filter := range c.filters {
// 		for key, value := range message {
// 			// Проверка прямого совпадения ключа
// 			if key == filter {
// 				return fmt.Sprint(value), true
// 			}
//
// 			// Обработка вложенных map
// 			if nested, ok := value.(map[string]interface{}); ok {
// 				if result, found := c.isFiltered(nested); found {
// 					return result, true // Возврат при нахождении вложенного совпадения
// 				}
// 			}
//
// 			// Дополнительно: обработка вложенных структур в массивах
// 			if arr, ok := value.([]interface{}); ok {
// 				for _, item := range arr {
// 					if nested, ok := item.(map[string]interface{}); ok {
// 						if result, found := c.isFiltered(nested); found {
// 							return result, true
// 						}
// 					}
// 				}
// 			}
// 		}
// 	}
// 	return "", false
// }
//

func (c *Consumer) isFiltered(message map[string]interface{}) (string, bool) {
	if message == nil {
		return "", false
	}

	// Сначала проверим прямые совпадения на текущем уровне
	for _, filter := range c.filters {
		if val, exists := message[filter]; exists {
			log.Printf("filtered message by: %s, using value %s as message key", filter, fmt.Sprintf("%s-%s", filter, val))
			return fmt.Sprintf("%s-%s", filter, val), true
		}
	}

	// Затем проверим вложенные структуры
	for _, value := range message {
		switch v := value.(type) {
		case map[string]interface{}:
			if result, found := c.isFiltered(v); found {
				return result, true
			}

		case []interface{}:
			for _, item := range v {
				if nestedMap, ok := item.(map[string]interface{}); ok {
					if result, found := c.isFiltered(nestedMap); found {
						return result, true
					}
				}
			}
		}
	}

	return "", false
}

// func (c *Consumer) isFilteredBytes(event []byte) (string, bool) {
// 	// log.Println("processing incoming message:", message)
// 	if len(event) == 0 {
// 		return "", false
// 	}
//
// 	var message map[string]interface{}
//
// 	err := json.Unmarshal(event, &message)
//
// 	if err != nil {
// 		log.Println("outer map unmarshaling error:", err)
// 		return "", false
// 	}
//
// 	for _, filter := range c.filters {
// 		log.Println("processing incoming message:", message)
// 		for key := range message {
// 			log.Printf("try to apply %s filter to key: %v\n", filter, key)
// 			if key == filter {
// 				return fmt.Sprint(message[key]), true
// 			} else {
// 				value, err := json.Marshal(message[key])
// 				if err != nil {
// 					log.Println("nested map marshaling error:", err)
// 					continue
// 				}
//
// 				c.isFilteredBytes(value)
// 			}
// 		}
// 	}
//
// 	return "", false
// }

func (c *Consumer) consume(t []string) error {
	err := c.consumer.SubscribeTopics(t, nil)
	// defer c.consumer.Close()

	if err != nil {
		log.Printf("Subscription error: %v", err)
	}

	go func() {
		run := true
		log.Println("consuming messages from queue")
		for run == true {
			e := c.consumer.Poll(100)
			switch ev := e.(type) {
			case *kafka.Message:
				// application-specific processing
				// log.Println(ev.String())
				// log.Println(ev.Key, string(ev.Value))
				message := make(map[string]interface{})

				if err := json.Unmarshal(ev.Value, &message); err != nil {
					log.Println("message parsing error:", err)
				}

				keyToString := func(i interface{}) string {
					return fmt.Sprintf("%v", i)
				}

				//if key, ok := c.isFilteredBytes(ev.Value); ok {
				//	var message map[string]interface{}
				//
				//	err := json.Unmarshal(ev.Value, &message)
				//
				//	if err != nil {
				//		log.Println("outer map unmarshaling error:", err)
				//	}
				//	log.Println("catch:", message)
				//	log.Printf("using value %v as message key:", key)
				//	_ = c.storage.AddOrReplace(ev.TopicPartition.Topic, keyToString(key), message)
				//}

				if key, filtered := c.isFiltered(message); filtered {
					// log.Println("catch:", message)
					// log.Printf("using value %v as message key", key)
					_ = c.storage.AddOrReplace(ev.TopicPartition.Topic, keyToString(key), message)
				}
			case kafka.Error:
				fmt.Fprintf(os.Stderr, "%% Error: %v\n", e)
				run = false
				// default:
				// 	continue
			}
		}
	}()

	return nil
}
