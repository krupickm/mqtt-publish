//go:build integration

package plugin

import (
	"context"
	"fmt"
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
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	aclUser     = "grafana-write"
	aclPassword = "testpass" // matches the hash in testdata/passwd (throwaway broker)
)

// startACLBroker runs Mosquitto with a hashed password file and an ACL that
// only allows grafana-write to publish to +/+/+/set.
func startACLBroker(t *testing.T) string {
	t.Helper()
	var files []testcontainers.ContainerFile
	for host, dest := range map[string]string{
		"testdata/mosquitto-acl.conf": "/mosquitto/config/mosquitto.conf",
		"testdata/passwd":             "/mosquitto/config/passwd",
		"testdata/aclfile":            "/mosquitto/config/aclfile",
	} {
		abs, err := filepath.Abs(host)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, testcontainers.ContainerFile{HostFilePath: abs, ContainerFilePath: dest, FileMode: 0o644})
	}
	port := freePort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "eclipse-mosquitto:2.0.20",
			ExposedPorts: []string{"1883/tcp"},
			Files:        files,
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
		_ = c.Terminate(ctx)
	})
	return fmt.Sprintf("tcp://127.0.0.1:%d", port)
}

// newAuthDS is newDS with credentials; it does not wait for the connection.
func newAuthDS(t *testing.T, uri, user, pass string) *Datasource {
	t.Helper()
	cl, err := mqtt.NewClient(context.Background(), mqtt.Options{URI: uri, Username: user, Password: pass}, backend.DataSourceInstanceSettings{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cl.Dispose)
	return &Datasource{UID: "test-uid", Client: cl, Settings: PublishSettings{
		QoS: 1, TopicFilters: []string{"#"}, MinRole: RoleViewer,
		MaxPayloadBytes: 1 << 20, PublishTimeoutMs: publishTimeoutMs,
	}}
}

func subscribeAuth(t *testing.T, uri, filter string) <-chan string {
	t.Helper()
	msgs := make(chan string, 100)
	ready := make(chan struct{}, 10)
	opts := paho.NewClientOptions().AddBroker(uri).SetClientID("test-acl-sub").
		SetUsername(aclUser).SetPassword(aclPassword).
		SetConnectRetry(true).SetConnectRetryInterval(time.Second).SetCleanSession(true)
	opts.SetOnConnectHandler(func(c paho.Client) {
		if tok := c.Subscribe(filter, 1, func(_ paho.Client, m paho.Message) { msgs <- string(m.Payload()) }); tok.Wait() && tok.Error() == nil {
			ready <- struct{}{}
		}
	})
	sub := paho.NewClient(opts)
	sub.Connect()
	t.Cleanup(func() { sub.Disconnect(100) })
	waitReady(t, ready)
	return msgs
}

func TestIntegrationBadCredentialsSurfaceAsError(t *testing.T) {
	uri := startACLBroker(t)
	d := newAuthDS(t, uri, aclUser, "wrong-password")
	// The client retries in the background; it must never become connected.
	time.Sleep(3 * time.Second)
	if d.Client.IsConnected() {
		t.Fatal("client with bad credentials connected")
	}
	resp := publish(d, "reactor1/jacket/temp/set", []byte("x"))
	if resp.Status != http.StatusBadGateway || !strings.Contains(string(resp.Body), errCodeBrokerUnavailable) {
		t.Fatalf("status %d body %s", resp.Status, resp.Body)
	}
}

func TestIntegrationACLAllowsOnlySetTopics(t *testing.T) {
	uri := startACLBroker(t)
	d := newAuthDS(t, uri, aclUser, aclPassword)
	waitUntil(t, "client connected", 15*time.Second, d.Client.IsConnected)
	msgs := subscribeAuth(t, uri, "#")

	// Allowed by the ACL.
	resp := publish(d, "reactor1/jacket/temp/set", []byte("allowed"))
	if resp.Status != http.StatusAccepted {
		t.Fatalf("allowed: status %d body %s", resp.Status, resp.Body)
	}
	expectMsg(t, msgs, "allowed")

	// Denied by the ACL: 3 levels, wrong last level, 5 levels. In MQTT v3.1.1 the
	// broker drops an ACL-denied publish silently (QoS 1 is still PUBACKed), so
	// the denial shows up as non-delivery, not as a client error. Our own
	// filters are "#", so only the broker ACL is in play.
	for _, topic := range []string{"reactor1/jacket/set", "reactor1/jacket/temp/get", "reactor1/a/b/c/set"} {
		if r := publish(d, topic, []byte("denied-"+topic)); r.Status != http.StatusAccepted {
			t.Fatalf("denied %s: status %d (observed silent drop => 202)", topic, r.Status)
		}
	}
	// Sentinel on an allowed topic: once it arrives, any earlier denied message
	// would already have been delivered (same session, ordered).
	if resp := publish(d, "reactor1/jacket/temp/set", []byte("sentinel")); resp.Status != http.StatusAccepted {
		t.Fatalf("sentinel: status %d body %s", resp.Status, resp.Body)
	}
	expectMsg(t, msgs, "sentinel")
	select {
	case extra := <-msgs:
		t.Fatalf("disallowed message delivered: %q", extra)
	case <-time.After(1 * time.Second):
	}
}
