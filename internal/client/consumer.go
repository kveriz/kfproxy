package client

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"

	"github.com/kveriz/kfproxy/internal/server"
	inmem "github.com/kveriz/kfproxy/internal/storage"

	i "github.com/kveriz/kfproxy/internal/init"
)

type Consumer struct {
	consumer *kafka.Consumer
	storage  inmem.InMemory
	filters  []string
}

func NewConsumer(c i.KFConfig) *Consumer {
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

// TODO think about making topic as path part instead of query parameter
func (c *Consumer) GetMessageByKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}

	key := r.URL.Query().Get("messageKey")
	topic := r.URL.Query().Get("topic")

	var response []byte
	var err error

	t := &server.Response{
		Resp: make(map[string]any),
	}

	res := c.storage.GetMessageFromTopicByKey(topic, key)

	if res != nil {
		t.Resp = res
		if response, err = json.Marshal(t.Resp); err != nil {
			log.Println("marshaling error:", err)
			w.WriteHeader(http.StatusInternalServerError)
		}
		w.Header().Set("Content-Type", "application/json")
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

	t := &server.Response{
		Resp: make(map[string]any),
	}

	res := c.storage.GetMessageByMdmId(topic, mdmId, c.filters)

	if res != nil {
		t.Resp = res
		if response, err = json.Marshal(t.Resp); err != nil {
			log.Println("marshaling error:", err)
			w.WriteHeader(http.StatusInternalServerError)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(response)
	} else {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, (fmt.Sprintf("Message with mdmId %s does not exist", mdmId)))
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

func (c *Consumer) Consume(mask string) {
	list, err := c.consumer.GetMetadata(&mask, true, 1500)

	if err != nil {
		log.Printf("get topics metadata error: %v", err)
	}

	var topics []string

	for _, v := range list.Topics {
		// log.Println(v.Topic)
		topics = append(topics, v.Topic)
	}

	log.Println("subscibed to topics:", topics)

	if err := c.consume(topics); err != nil {
		log.Fatal(err)
	}
}

func (c *Consumer) isFiltered(message map[string]interface{}) (string, bool) {
	if message == nil {
		return "", false
	}

	for _, filter := range c.filters {
		if val, exists := message[filter]; exists {
			log.Printf("filtered message by: %s, using value %s as message key", filter, fmt.Sprintf("%s-%s", filter, val))
			return fmt.Sprintf("%s-%s", filter, val), true
		}
	}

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

func (c *Consumer) consume(t []string) error {
	err := c.consumer.SubscribeTopics(t, nil)
	// defer c.consumer.Close()

	if err != nil {
		log.Printf("subscription error: %v", err)
	}

	go func() {
		run := true
		log.Println("consuming messages from queue")
		for run == true {
			e := c.consumer.Poll(100)
			switch ev := e.(type) {
			case *kafka.Message:
				message := make(map[string]interface{})

				if err := json.Unmarshal(ev.Value, &message); err != nil {
					log.Println("message parsing error:", err)
				}

				keyToString := func(i interface{}) string {
					return fmt.Sprintf("%v", i)
				}

				if key, filtered := c.isFiltered(message); filtered {
					_ = c.storage.AddOrReplace(ev.TopicPartition.Topic, keyToString(key), message)
				}
			case kafka.Error:
				fmt.Fprintf(os.Stderr, "%% Error: %v\n", e)
				run = false
			}
		}
	}()

	return nil
}
