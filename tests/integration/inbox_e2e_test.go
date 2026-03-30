package integration

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	"sdk_learn/client"
	"sdk_learn/contracts/common"
	publicinbox "sdk_learn/contracts/public/inbox"
)

func TestInboxE2E(t *testing.T) {
	env := requireEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	root := projectRoot(t)
	workerCmd := exec.CommandContext(ctx, "go", "run", "./cmd/inbox-worker")
	workerCmd.Dir = root
	workerCmd.Env = append(os.Environ(),
		"NATS_URL="+env.NATSURL,
		"MONGO_URI="+env.MongoURI,
		"MONGO_DB="+env.MongoDB,
	)
	if err := workerCmd.Start(); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	defer func() { _ = workerCmd.Process.Kill() }()

	time.Sleep(2 * time.Second)

	nc, err := nats.Connect(env.NATSURL)
	if err != nil {
		t.Fatalf("connect nats: %v", err)
	}
	defer nc.Close()

	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}
	_ = js.PurgeStream("INBOX_EVENTS")

	cli, err := client.New(client.Config{
		NATSURL:          env.NATSURL,
		MongoURI:         env.MongoURI,
		MongoDatabase:    env.MongoDB,
		RequestTimeout:   5 * time.Second,
		WaitPollInterval: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	defer cli.Close()

	msgID := "m-e2e-1"
	accepted, err := cli.Inbox.SendMessageAsync(ctx, publicinbox.SendMessageRequest{
		MessageID: msgID,
		Sender:    "sender@test.com",
		Recipient: "recipient@test.com",
		Subject:   "hello",
		Body:      "world",
	})
	if err != nil {
		t.Fatalf("send async: %v", err)
	}
	if accepted.Status != common.OperationAccepted {
		t.Fatalf("expected accepted, got %s", accepted.Status)
	}

	final, err := cli.Operations.Wait(ctx, accepted.OperationID)
	if err != nil {
		t.Fatalf("wait operation: %v", err)
	}
	if final.Status != common.OperationCompleted {
		t.Fatalf("expected completed, got %s", final.Status)
	}

	msg, err := cli.Inbox.GetMessage(ctx, publicinbox.GetMessageRequest{MessageID: msgID})
	if err != nil {
		t.Fatalf("get message: %v", err)
	}
	if msg.Status != publicinbox.MessageDelivered {
		t.Fatalf("expected delivered, got %s", msg.Status)
	}

	sub, err := js.SubscribeSync("evt.inbox.delivered", nats.DeliverLast())
	if err != nil {
		t.Fatalf("subscribe sync: %v", err)
	}
	defer sub.Unsubscribe()

	evtMsg, err := sub.NextMsg(3 * time.Second)
	if err != nil {
		t.Fatalf("read event: %v", err)
	}
	var evt map[string]string
	if err := json.Unmarshal(evtMsg.Data, &evt); err != nil {
		t.Fatalf("decode event: %v", err)
	}
	if evt["operation_id"] != accepted.OperationID {
		t.Fatalf("unexpected event op id: %s", evt["operation_id"])
	}
}

func projectRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(dir, "..", ".."))
}
