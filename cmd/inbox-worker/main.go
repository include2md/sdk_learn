package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"

	"sdk_learn/internal/bus"
	"sdk_learn/internal/repository"
	"sdk_learn/internal/subject"
	"sdk_learn/internal/transport"
)

func main() {
	natsURL := getenv("NATS_URL", nats.DefaultURL)
	mongoURI := getenv("MONGO_URI", "mongodb://localhost:27017")
	mongoDB := getenv("MONGO_DB", "sdk_learn")

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("connect nats: %v", err)
	}
	defer nc.Close()

	core := transport.NewNATSCore(nc, 5*time.Second)
	js, err := transport.NewJetStream(nc)
	if err != nil {
		log.Fatalf("jetstream: %v", err)
	}
	if err := js.EnsureStream("INBOX_EVENTS", []string{"evt.inbox.*"}); err != nil {
		log.Fatalf("ensure stream: %v", err)
	}

	b := bus.New(core, js)
	opRepo, opCleanup, err := repository.NewOperationRepository(context.Background(), mongoURI, mongoDB)
	if err != nil {
		log.Fatalf("operation repo: %v", err)
	}
	defer opCleanup(context.Background())
	msgRepo, msgCleanup, err := repository.NewMessageRepository(context.Background(), mongoURI, mongoDB)
	if err != nil {
		log.Fatalf("message repo: %v", err)
	}
	defer msgCleanup(context.Background())

	worker := NewWorker(opRepo, msgRepo, b)
	if err := b.HandleCommand(subject.CmdInboxSend, worker.HandleSendCommand); err != nil {
		log.Fatalf("register command handler: %v", err)
	}

	log.Printf("inbox worker running")
	waitForSignal()
}

func waitForSignal() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}

func getenv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}
