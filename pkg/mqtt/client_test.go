package mqtt

import (
	"errors"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type fakeToken struct {
	paho.Token
	done bool
	err  error
}

func (t *fakeToken) WaitTimeout(time.Duration) bool { return t.done }
func (t *fakeToken) Error() error                   { return t.err }

type fakePaho struct {
	paho.Client
	open    bool
	token   *fakeToken
	calls   int
	topic   string
	qos     byte
	retain  bool
	payload interface{}
}

func (f *fakePaho) IsConnectionOpen() bool { return f.open }
func (f *fakePaho) Publish(topic string, qos byte, retain bool, payload interface{}) paho.Token {
	f.calls++
	f.topic, f.qos, f.retain, f.payload = topic, qos, retain, payload
	return f.token
}

func TestPublishNotConnected(t *testing.T) {
	f := &fakePaho{open: false, token: &fakeToken{done: true}}
	err := (&client{client: f}).Publish("a/b", []byte("x"), 1, false, time.Second)
	if !errors.Is(err, ErrNotConnected) {
		t.Fatalf("want ErrNotConnected, got %v", err)
	}
	if f.calls != 0 {
		t.Fatalf("paho.Publish called %d times while down", f.calls)
	}
}

func TestPublishSuccess(t *testing.T) {
	f := &fakePaho{open: true, token: &fakeToken{done: true}}
	if err := (&client{client: f}).Publish("a/b", []byte("x"), 1, true, time.Second); err != nil {
		t.Fatal(err)
	}
	if f.calls != 1 || f.topic != "a/b" || f.qos != 1 || !f.retain || string(f.payload.([]byte)) != "x" {
		t.Fatalf("unexpected paho call: %+v", f)
	}
}

func TestPublishTimeout(t *testing.T) {
	f := &fakePaho{open: true, token: &fakeToken{done: false}}
	err := (&client{client: f}).Publish("a/b", nil, 0, false, time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("want ErrTimeout, got %v", err)
	}
}

func TestPublishTokenError(t *testing.T) {
	boom := errors.New("boom")
	f := &fakePaho{open: true, token: &fakeToken{done: true, err: boom}}
	err := (&client{client: f}).Publish("a/b", nil, 0, false, time.Second)
	if !errors.Is(err, boom) {
		t.Fatalf("want wrapped boom, got %v", err)
	}
}
