//go:build integration

package plugin

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/krupickm/mqttpublish-datasource/pkg/mqtt"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const publishTimeoutMs = 2000

// freePort picks a host port up front so the broker address survives stop/start.
func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}

// startBroker runs an anonymous Mosquitto bound to a fixed host port.
func startBroker(t *testing.T) (uri string, c testcontainers.Container) {
	t.Helper()
	conf, err := filepath.Abs("testdata/mosquitto-anon.conf")
	if err != nil {
		t.Fatal(err)
	}
	port := freePort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c, err = testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "eclipse-mosquitto:2.0.20",
			ExposedPorts: []string{"1883/tcp"},
			Files: []testcontainers.ContainerFile{{
				HostFilePath:      conf,
				ContainerFilePath: "/mosquitto/config/mosquitto.conf",
				FileMode:          0o644,
			}},
			HostConfigModifier: func(hc *container.HostConfig) {
				hc.PortBindings = network.PortMap{network.MustParsePort("1883/tcp"): {{HostIP: netip.MustParseAddr("127.0.0.1"), HostPort: fmt.Sprint(port)}}}
			},
			WaitingFor: wait.ForLog("mosquitto version"),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start broker: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		unpause(ctx, c)
		_ = c.Terminate(ctx)
	})
	return fmt.Sprintf("tcp://127.0.0.1:%d", port), c
}

func unpause(ctx context.Context, c testcontainers.Container) {
	p, err := testcontainers.NewDockerProvider()
	if err != nil {
		return
	}
	defer func() { _ = p.Close() }()
	_, _ = p.Client().ContainerUnpause(ctx, c.GetContainerID(), client.ContainerUnpauseOptions{}) // errors if not paused; harmless
}

func pause(t *testing.T, c testcontainers.Container) {
	t.Helper()
	p, err := testcontainers.NewDockerProvider()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = p.Close() }()
	if _, err := p.Client().ContainerPause(context.Background(), c.GetContainerID(), client.ContainerPauseOptions{}); err != nil {
		t.Fatalf("pause: %v", err)
	}
}

func waitUntil(t *testing.T, what string, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func newDS(t *testing.T, uri string, qos byte) *Datasource {
	t.Helper()
	cl, err := mqtt.NewClient(context.Background(), mqtt.Options{URI: uri}, backend.DataSourceInstanceSettings{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cl.Dispose)
	waitUntil(t, "client connected", 15*time.Second, cl.IsConnected)
	return &Datasource{UID: "test-uid", Client: cl, Settings: PublishSettings{
		QoS: qos, TopicFilters: []string{"#"}, MinRole: RoleViewer,
		MaxPayloadBytes: 1 << 20, PublishTimeoutMs: publishTimeoutMs,
	}}
}

func publish(d *Datasource, topic string, payload []byte) *backend.CallResourceResponse {
	return d.runPublish(context.Background(), &backend.User{Login: "tester", Role: "Admin"},
		d.Settings, strings.Split(topic, "/"), "", payload, "")
}

// subscribe starts a plain paho subscriber that resubscribes on every
// (re)connect and forwards payloads to the returned channel.
func subscribe(t *testing.T, uri, filter string) (<-chan string, <-chan struct{}) {
	t.Helper()
	msgs := make(chan string, 100)
	ready := make(chan struct{}, 10)
	opts := paho.NewClientOptions().AddBroker(uri).SetClientID("test-sub").
		SetAutoReconnect(true).SetConnectRetry(true).SetConnectRetryInterval(time.Second).
		SetMaxReconnectInterval(2 * time.Second).SetCleanSession(true)
	opts.SetOnConnectHandler(func(c paho.Client) {
		if tok := c.Subscribe(filter, 1, func(_ paho.Client, m paho.Message) { msgs <- string(m.Payload()) }); tok.Wait() && tok.Error() == nil {
			ready <- struct{}{}
		}
	})
	sub := paho.NewClient(opts)
	sub.Connect()
	t.Cleanup(func() { sub.Disconnect(100) })
	waitReady(t, ready)
	return msgs, ready
}

func waitReady(t *testing.T, ready <-chan struct{}) {
	t.Helper()
	select {
	case <-ready:
	case <-time.After(60 * time.Second):
		t.Fatal("subscriber not (re)subscribed")
	}
}

func expectMsg(t *testing.T, msgs <-chan string, want string) {
	t.Helper()
	select {
	case got := <-msgs:
		if got != want {
			t.Fatalf("got payload %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("no message received, want %q", want)
	}
}

func TestIntegrationQoSRoundTrip(t *testing.T) {
	uri, _ := startBroker(t)
	msgs, _ := subscribe(t, uri, "reactor1/#")
	for _, qos := range []byte{0, 1} {
		d := newDS(t, uri, qos)
		payload := fmt.Sprintf("{\"v\":%d,\"bin\":\"\\u00e9\"}", qos)
		resp := publish(d, fmt.Sprintf("reactor1/jacket/q%d", qos), []byte(payload))
		if resp.Status != http.StatusAccepted {
			t.Fatalf("qos %d: status %d body %s", qos, resp.Status, resp.Body)
		}
		expectMsg(t, msgs, payload)
	}
}

func TestIntegrationPausedBrokerTimesOut(t *testing.T) {
	uri, c := startBroker(t)
	d := newDS(t, uri, 1)
	// Pause freezes the broker: TCP stays open but no PUBACK ever comes.
	pause(t, c)
	start := time.Now()
	resp := publish(d, "reactor1/jacket/set", []byte("x"))
	elapsed := time.Since(start)
	if resp.Status != http.StatusGatewayTimeout || !strings.Contains(string(resp.Body), errCodeBrokerTimeout) {
		t.Fatalf("status %d body %s", resp.Status, resp.Body)
	}
	timeout := publishTimeoutMs * time.Millisecond
	if elapsed < timeout/2 || elapsed > timeout+2*time.Second {
		t.Fatalf("elapsed %v, want about %v", elapsed, timeout)
	}
}

func TestIntegrationBrokerDownFailsFast(t *testing.T) {
	uri, c := startBroker(t)
	d := newDS(t, uri, 1)
	stop(t, c)
	waitUntil(t, "client disconnected", 15*time.Second, func() bool { return !d.Client.IsConnected() })
	start := time.Now()
	resp := publish(d, "reactor1/jacket/set", []byte("x"))
	elapsed := time.Since(start)
	if resp.Status != http.StatusBadGateway || !strings.Contains(string(resp.Body), errCodeBrokerUnavailable) {
		t.Fatalf("status %d body %s", resp.Status, resp.Body)
	}
	if elapsed > publishTimeoutMs*time.Millisecond/2 {
		t.Fatalf("not fail-fast: %v", elapsed)
	}
}

func TestIntegrationNoOfflineQueueAcrossReconnect(t *testing.T) {
	uri, c := startBroker(t)
	d := newDS(t, uri, 1)
	msgs, ready := subscribe(t, uri, "reactor1/#")

	stop(t, c)
	waitUntil(t, "client disconnected", 15*time.Second, func() bool { return !d.Client.IsConnected() })
	for i := 0; i < 3; i++ {
		resp := publish(d, "reactor1/jacket/set", []byte(fmt.Sprintf("offline-%d", i)))
		if resp.Status != http.StatusBadGateway {
			t.Fatalf("offline publish %d: status %d", i, resp.Status)
		}
	}

	// Same container and fixed host port, so the address is unchanged.
	if err := c.Start(context.Background()); err != nil {
		t.Fatalf("restart: %v", err)
	}
	waitUntil(t, "client reconnected", 60*time.Second, d.Client.IsConnected)
	// The subscriber must be resubscribed too, or it would miss the sentinel.
	waitReady(t, ready)
	resp := publish(d, "reactor1/jacket/set", []byte("sentinel"))
	if resp.Status != http.StatusAccepted {
		t.Fatalf("sentinel: status %d body %s", resp.Status, resp.Body)
	}
	expectMsg(t, msgs, "sentinel")
	select {
	case extra := <-msgs:
		t.Fatalf("unexpected extra message %q", extra)
	case <-time.After(1 * time.Second):
	}
}

func stop(t *testing.T, c testcontainers.Container) {
	t.Helper()
	d := 5 * time.Second
	if err := c.Stop(context.Background(), &d); err != nil {
		t.Fatalf("stop: %v", err)
	}
}

func TestIntegrationRetainOverride(t *testing.T) {
	uri, _ := startBroker(t)
	d := newDS(t, uri, 1) // instance default: retain=false
	d.Settings.Retain = false
	resp := d.runPublish(context.Background(), &backend.User{Login: "tester", Role: "Admin"}, d.Settings,
		[]string{"reactor1", "jacket", "kept"}, "retain=true", []byte("kept"), "")
	if resp.Status != http.StatusAccepted {
		t.Fatalf("status %d body %s", resp.Status, resp.Body)
	}
	// A subscriber connecting after the publish only sees it if it was retained.
	msgs, _ := subscribe(t, uri, "reactor1/#")
	expectMsg(t, msgs, "kept")
}
