package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Message is one delivery from the queue.
type Message struct {
	ID       string          `json:"id"`
	Attempts int             `json:"attempts"` // How often the queue has delivered it, this time included.
	Body     json.RawMessage `json:"body"`
}

// Subscription is the queue client.
type Subscription struct {
	url, queue string
}

// Receive pulls messages and hands each one to handle, up to eight at a time.
// It does not return.
func (s *Subscription) Receive(handle func(*Message)) {
	slots := make(chan struct{}, 8)
	for {
		var reply struct{ Messages []*Message }
		if err := s.call(s.queue, "pull", map[string]any{"max": 8}, &reply); err != nil {
			log.Printf("queue: %v", err)
		}
		for _, m := range reply.Messages {
			slots <- struct{}{}
			go func() {
				defer func() { <-slots }()
				handle(m)
			}()
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Ack tells the queue that a message has been handled.
func (s *Subscription) Ack(id string) error {
	return s.call(s.queue, "ack", map[string]any{"id": id}, nil)
}

// Nack asks the queue to deliver a message again shortly.
func (s *Subscription) Nack(id string) error {
	return s.call(s.queue, "nack", map[string]any{"id": id}, nil)
}

func (s *Subscription) call(queue, action string, request, reply any) error {
	body, err := json.Marshal(request)
	if err != nil {
		return err
	}
	response, err := http.Post(s.url+"/queues/"+queue+"/"+action, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: %s", action, queue, response.Status)
	}
	if reply == nil {
		return nil
	}
	return json.NewDecoder(response.Body).Decode(reply)
}

// A message is tried this many times before it is set aside.
const maxAttempts = 4

const failedQueue = "orders.failed"

func consume(sub *Subscription, receipts Receipts) {
	sub.Receive(func(m *Message) {
		err := handle(m, receipts)
		if err == nil {
			_ = sub.Ack(m.ID)
			return
		}
		log.Printf("order %s, attempt %d: %v", m.ID, m.Attempts, err)
		if m.Attempts < maxAttempts {
			_ = sub.Nack(m.ID)
			return
		}
		if err := sub.SetAside(m); err != nil {
			log.Printf("order %s: could not move it to %s: %v", m.ID, failedQueue, err)
			return // It stays in the queue and comes back, so nothing is lost.
		}
		log.Printf("order %s moved to %s", m.ID, failedQueue)
		_ = sub.Ack(m.ID)
	})
}

// handle turns a panic into an error. It has to be here: each message runs in a
// goroutine of its own, and a recover only catches panics of its own goroutine.
func handle(m *Message, receipts Receipts) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return process(m, receipts)
}

// SetAside copies a message, unchanged, to the queue for failed ones.
func (s *Subscription) SetAside(m *Message) error {
	return s.call(failedQueue, "publish", map[string]any{"id": m.ID, "body": m.Body}, nil)
}

// SetAsideCount asks the queue, so the answer survives a restart of the app.
func (s *Subscription) SetAsideCount() (int, error) {
	response, err := http.Get(s.url + "/queues/" + failedQueue)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	var list struct{ Messages []*Message }
	err = json.NewDecoder(response.Body).Decode(&list)
	return len(list.Messages), err
}

// Order is what the shop publishes when a customer places one.
type Order struct {
	Order    string `json:"order"`
	Customer string `json:"customer"`
	Items    []struct {
		SKU string `json:"sku"`
		Qty int    `json:"qty"`
	} `json:"items"`
	Delivery struct {
		Type    string `json:"type"`
		Address *struct {
			Street string `json:"street"`
			City   string `json:"city"`
		} `json:"address"`
	} `json:"delivery"`
}

// Dish is one thing on the menu.
type Dish struct {
	Name  string `json:"name"`
	Pence int    `json:"pence"`
}

var catalogue = map[string]*Dish{
	"miso-ramen":       {"Miso ramen", 950},
	"lemon-risotto":    {"Lemon risotto", 875},
	"black-bean-tacos": {"Black bean tacos", 790},
	"green-curry":      {"Green curry", 910},
}

// Receipt is what the customer gets.
type Receipt struct {
	Order string `json:"order"`
	Pence int    `json:"pence"`
	Lines string `json:"lines"`
	Box   string `json:"box"`
	Label string `json:"label"`
}

func process(m *Message, receipts Receipts) error {
	var order Order
	if err := json.Unmarshal(m.Body, &order); err != nil {
		return fmt.Errorf("not an order: %w", err)
	}
	total := 0
	var lines []string
	for _, item := range order.Items {
		dish := catalogue[item.SKU]
		total += dish.Pence * item.Qty
		lines = append(lines, fmt.Sprintf("%d x %s", item.Qty, dish.Name))
	}
	return receipts.save(Receipt{
		Order: order.Order,
		Pence: total,
		Lines: strings.Join(lines, ", "),
		Box:   catalogue[order.Items[0].SKU].Name,
		Label: order.Customer + ", " + order.Delivery.Address.Street + ", " + order.Delivery.Address.City,
	})
}

// Receipts keeps one file for each order.
type Receipts string

func openReceipts(dir string) (Receipts, error) {
	path := filepath.Join(dir, "receipts")
	return Receipts(path), os.MkdirAll(path, 0o755)
}

func (r Receipts) save(receipt Receipt) error {
	data, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	path := filepath.Join(string(r), filepath.Base(receipt.Order)+".json")
	if err := os.WriteFile(path+".new", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

func (r Receipts) read(order string) (receipt Receipt, err error) {
	data, err := os.ReadFile(filepath.Join(string(r), filepath.Base(order)+".json"))
	if err != nil {
		return receipt, err
	}
	return receipt, json.Unmarshal(data, &receipt)
}
