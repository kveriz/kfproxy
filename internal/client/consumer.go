package client

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"

	inmem "github.com/kveriz/kfproxy/internal/storage"
)

type Consumer struct {
	consumer *kafka.Consumer
	storage  inmem.InMemory
}

func NewConsumer(c KFConfig) *Consumer {
	consumer, err := kafka.NewConsumer(c.CFG)

	if err != nil {
		log.Fatal(err)
	}

	return &Consumer{
		consumer: consumer,
		storage:  *inmem.New(),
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
		log.Println(v.Topic)
		topics = append(topics, v.Topic)
	}

	// log.Println(topics)

	if err := c.consume(topics); err != nil {
		log.Fatal(err)
	}
}

func (c *Consumer) consume(t []string) error {
	err := c.consumer.SubscribeTopics(t, nil)
	// defer c.consumer.Close()

	if err != nil {
		log.Printf("Subscription error: %v", err)
	}

	go func() {
		run := true
		for run == true {
			e := c.consumer.Poll(250)
			switch ev := e.(type) {
			case *kafka.Message:
				// application-specific processing
				// log.Println(ev.String())
				// log.Println(ev.Key, string(ev.Value))
				message := make(map[string]interface{})

				err := json.Unmarshal(ev.Value, &message)

				if err != nil {
					log.Println(err)
				}

				// log.Println(message)

				hdr, err := json.Marshal(message["header"])

				if err != nil {
					log.Println(err)
				}

				header := make(map[string]interface{})
				err = json.Unmarshal(hdr, &header)

				if err != nil {
					log.Println(err)
				}

				if _, ok := header["requestId"]; ok {
					// log.Println(message)
					_ = c.storage.AddOrReplace(ev.TopicPartition.Topic, string(ev.Key), message)
				} else if _, ok := message["requestId"]; ok {
					_ = c.storage.AddOrReplace(ev.TopicPartition.Topic, string(ev.Key), message)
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
