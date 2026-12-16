package service_test

import (
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/useradmin"
	"google.golang.org/protobuf/proto"

	"github.com/davcs86/glpbuddy/api/internal/hooks"
	"github.com/davcs86/glpbuddy/api/internal/service"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/webpush"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

const testNtfyServer = "https://ntfy.example"

// testNotifications turns both channels on, as a server with VAPID and ntfy set.
var testNotifications = func() service.Notifications {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	return service.Notifications{VAPIDPublicKey: webpush.PublicKey(k), NtfyServer: testNtfyServer, NtfyTopicPrefix: "glpb"}
}()

var b64url = base64.RawURLEncoding

// pushKeys returns a fresh subscription's p256dh and auth, and the browser's private key and auth bytes.
func pushKeys() (p256dh, auth string, key *ecdh.PrivateKey, authBytes []byte) {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	authBytes = make([]byte, 16)
	if _, err := rand.Read(authBytes); err != nil {
		panic(err)
	}
	return b64url.EncodeToString(key.PublicKey().Bytes()), b64url.EncodeToString(authBytes), key, authBytes
}

func pushEndpoint(n int) string { return fmt.Sprintf("https://push.example/s/%d", n) }

func registerReq(endpoint, label string) *apiv1.RegisterPushDeviceRequest {
	p256dh, auth, _, _ := pushKeys()
	return &apiv1.RegisterPushDeviceRequest{Endpoint: endpoint, P256Dh: p256dh, Auth: auth, Label: label}
}

// registerDevice registers endpoint https://push.example/s/<n> and returns the device, the pair's private key and auth.
func registerDevice(t *testing.T, e env, tk string, n int) (*apiv1.PushDevice, *ecdh.PrivateKey, []byte) {
	t.Helper()
	p256dh, auth, key, authBytes := pushKeys()
	res, err := e.client.RegisterPushDevice(context.Background(), as(tk, &apiv1.RegisterPushDeviceRequest{
		Endpoint: pushEndpoint(n), P256Dh: p256dh, Auth: auth, Label: "Chrome on Android"}))
	if err != nil {
		t.Fatalf("register device: %v", err)
	}
	return res.Msg.GetDevice(), key, authBytes
}

func notificationSettings(t *testing.T, e env, tk string) *apiv1.GetNotificationSettingsResponse {
	t.Helper()
	res, err := e.client.GetNotificationSettings(context.Background(), as(tk, &apiv1.GetNotificationSettingsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	return res.Msg
}

func wantNamedRefusal(t *testing.T, what string, err error, code connect.Code, name string) {
	t.Helper()
	var ce *connect.Error
	if !errors.As(err, &ce) || ce.Code() != code || ce.Message() != name {
		t.Errorf("%s: %v, want %v %s", what, err, code, name)
	}
}

func TestNotificationSettingsReflectConfig(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	got := notificationSettings(t, e, tk)
	if !got.GetPushAvailable() || got.GetVapidPublicKey() != testNotifications.VAPIDPublicKey || !got.GetNtfyAvailable() ||
		got.GetNtfyServer() != "https://ntfy.example" || got.GetNtfyTopic() != "" || len(got.GetDevices()) != 0 {
		t.Fatalf("settings with both on: %v", got)
	}
	off := newEnv(t, service.WithNotifications(service.Notifications{}))
	_, tk = off.signIn(t, "pat", "member")
	got = notificationSettings(t, off, tk)
	if got.GetPushAvailable() || got.GetVapidPublicKey() != "" || got.GetNtfyAvailable() || got.GetNtfyServer() != "" {
		t.Fatalf("settings with both off: %v", got)
	}
}

func TestPushDeviceRoundTrip(t *testing.T) {
	at := utc("2026-03-02 09:00")
	e, c, tk := scheduleEnv(t, at)
	ctx := context.Background()
	p256dh, auth, _, _ := pushKeys()
	first, err := e.client.RegisterPushDevice(ctx, as(tk, &apiv1.RegisterPushDeviceRequest{
		Endpoint: pushEndpoint(1), P256Dh: p256dh, Auth: auth, Label: "Chrome on Android"}))
	if err != nil {
		t.Fatal(err)
	}
	d := first.Msg.GetDevice()
	if d.GetId() == "" || d.GetLabel() != "Chrome on Android" || !d.GetAddedAt().AsTime().Equal(at) {
		t.Fatalf("registered %v, want id, label and added_at the clock", d)
	}
	if got := notificationSettings(t, e, tk).GetDevices(); len(got) != 1 || got[0].GetId() != d.GetId() {
		t.Fatalf("listed %v, want the device", got)
	}
	c.set(at.Add(time.Hour))
	p256dh2, auth2, _, _ := pushKeys()
	again, err := e.client.RegisterPushDevice(ctx, as(tk, &apiv1.RegisterPushDeviceRequest{
		Endpoint: pushEndpoint(1), P256Dh: p256dh2, Auth: auth2, Label: "Chrome on Linux"}))
	if err != nil {
		t.Fatal(err)
	}
	got := again.Msg.GetDevice()
	if got.GetId() != d.GetId() || !got.GetAddedAt().AsTime().Equal(at) || got.GetLabel() != "Chrome on Linux" {
		t.Fatalf("re-registered %v, want same id and added_at, new label", got)
	}
	devices, err := store.ListPushDevices(ctx, e.db, userNamed(t, e, "pat"))
	if err != nil || len(devices) != 1 || devices[0].P256dh != p256dh2 || devices[0].Auth != auth2 {
		t.Fatalf("stored %v, %v; want one device with the new keys", devices, err)
	}
	if _, err := e.client.RemovePushDevice(ctx, as(tk, &apiv1.RemovePushDeviceRequest{Id: d.GetId()})); err != nil {
		t.Fatal(err)
	}
	if got := notificationSettings(t, e, tk).GetDevices(); len(got) != 0 {
		t.Fatalf("after remove: %v, want none", got)
	}
	_, err = e.client.RemovePushDevice(ctx, as(tk, &apiv1.RemovePushDeviceRequest{Id: d.GetId()}))
	wantCode(t, "remove again", err, connect.CodeNotFound)
}

func TestRegisterPushDeviceRules(t *testing.T) {
	ctx := context.Background()
	off := newEnv(t, service.WithNotifications(service.Notifications{}))
	_, offTk := off.signIn(t, "pat", "member")
	_, err := off.client.RegisterPushDevice(ctx, as(offTk, registerReq(pushEndpoint(1), "Chrome on Android")))
	wantNamedRefusal(t, "push off", err, connect.CodeFailedPrecondition, "push_unavailable")

	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	register := func(r *apiv1.RegisterPushDeviceRequest) error {
		_, err := e.client.RegisterPushDevice(ctx, as(tk, r))
		return err
	}
	for name, endpoint := range map[string]string{"http": "http://push.example/x",
		"2049 characters": "https://push.example/" + strings.Repeat("a", 2049-len("https://push.example/"))} {
		wantCode(t, name, register(registerReq(endpoint, "x")), connect.CodeInvalidArgument)
	}
	for _, endpoint := range []string{"https://10.0.0.5/x", "https://localhost/x", "https://push.example:8443/x"} {
		wantNamedRefusal(t, endpoint, register(registerReq(endpoint, "x")), connect.CodeInvalidArgument, "push_endpoint")
	}
	good := registerReq(pushEndpoint(1), "x")
	short := proto.Clone(good).(*apiv1.RegisterPushDeviceRequest)
	short.P256Dh = b64url.EncodeToString(make([]byte, 64))
	offCurve := proto.Clone(good).(*apiv1.RegisterPushDeviceRequest)
	offCurve.P256Dh = b64url.EncodeToString(append([]byte{4}, strings.Repeat("\x01", 64)...))
	badAuth := proto.Clone(good).(*apiv1.RegisterPushDeviceRequest)
	badAuth.Auth = b64url.EncodeToString(make([]byte, 15))
	for name, r := range map[string]*apiv1.RegisterPushDeviceRequest{"64-byte p256dh": short, "off-curve p256dh": offCurve, "15-byte auth": badAuth} {
		wantNamedRefusal(t, name, register(r), connect.CodeInvalidArgument, "push_keys")
	}
	wantCode(t, "41-character label", register(registerReq(pushEndpoint(1), strings.Repeat("a", 41))), connect.CodeInvalidArgument)
	for n := 1; n <= 10; n++ {
		if err := register(registerReq(pushEndpoint(n), "x")); err != nil {
			t.Fatalf("device %d: %v", n, err)
		}
	}
	wantNamedRefusal(t, "the 11th device", register(registerReq(pushEndpoint(11), "x")), connect.CodeFailedPrecondition, "too_many_devices")
	if err := register(registerReq(pushEndpoint(3), "y")); err != nil {
		t.Fatalf("refreshing a device at the cap: %v", err)
	}
	if got := notificationSettings(t, e, tk).GetDevices(); len(got) != 10 {
		t.Fatalf("%d devices, want 10", len(got))
	}
}

func TestSameEndpointTwoPeople(t *testing.T) {
	e := newEnv(t)
	_, ana := e.signIn(t, "ana", "member")
	_, ben := e.signIn(t, "ben", "member")
	ctx := context.Background()
	anas, _, _ := registerDevice(t, e, ana, 1)
	bens, _, _ := registerDevice(t, e, ben, 1)
	if anas.GetId() == bens.GetId() {
		t.Fatal("two people share one device id")
	}
	for name, tk := range map[string]string{"ana": ana, "ben": ben} {
		if got := notificationSettings(t, e, tk).GetDevices(); len(got) != 1 {
			t.Fatalf("%s lists %v, want one device", name, got)
		}
	}
	before := notificationSettings(t, e, ana).GetDevices()[0]
	if _, err := e.client.RemovePushDevice(ctx, as(ben, &apiv1.RemovePushDeviceRequest{Id: bens.GetId()})); err != nil {
		t.Fatal(err)
	}
	after := notificationSettings(t, e, ana).GetDevices()
	if len(after) != 1 || after[0].GetId() != before.GetId() || after[0].GetLabel() != before.GetLabel() ||
		!after[0].GetAddedAt().AsTime().Equal(before.GetAddedAt().AsTime()) {
		t.Fatalf("ana's devices %v, want %v unchanged", after, before)
	}
	if got := notificationSettings(t, e, ben).GetDevices(); len(got) != 0 {
		t.Fatalf("ben still lists %v", got)
	}
}

func TestNtfyTopics(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	shape := regexp.MustCompile(`^glpb-[0-9A-Za-z]{22}$`)
	on, err := e.client.EnableNtfy(ctx, as(tk, &apiv1.EnableNtfyRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	topic := on.Msg.GetTopic()
	if !shape.MatchString(topic) || notificationSettings(t, e, tk).GetNtfyTopic() != topic {
		t.Fatalf("enabled topic %q, settings %q", topic, notificationSettings(t, e, tk).GetNtfyTopic())
	}
	again, err := e.client.EnableNtfy(ctx, as(tk, &apiv1.EnableNtfyRequest{}))
	if err != nil || again.Msg.GetTopic() != topic {
		t.Fatalf("enable again %v, %v; want the same topic", again, err)
	}
	next, err := e.client.RegenerateNtfyTopic(ctx, as(tk, &apiv1.RegenerateNtfyTopicRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if !shape.MatchString(next.Msg.GetTopic()) || next.Msg.GetTopic() == topic || notificationSettings(t, e, tk).GetNtfyTopic() != next.Msg.GetTopic() {
		t.Fatalf("regenerated %q after %q", next.Msg.GetTopic(), topic)
	}
	var n int
	if err := e.db.Reader().QueryRow(`SELECT count(*) FROM ntfy_topics WHERE topic = ?`, topic).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the old topic is held %d times, %v", n, err)
	}
	for i := 0; i < 2; i++ {
		if _, err := e.client.DisableNtfy(ctx, as(tk, &apiv1.DisableNtfyRequest{})); err != nil {
			t.Fatalf("disable %d: %v", i+1, err)
		}
	}
	if got := notificationSettings(t, e, tk).GetNtfyTopic(); got != "" {
		t.Fatalf("topic %q after disable", got)
	}
	_, err = e.client.RegenerateNtfyTopic(ctx, as(tk, &apiv1.RegenerateNtfyTopicRequest{}))
	wantNamedRefusal(t, "regenerate when off", err, connect.CodeFailedPrecondition, "ntfy_off")
	if err := e.db.Reader().QueryRow(`SELECT count(*) FROM ntfy_topics`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d topics after regenerate when off (%v), want none", n, err)
	}

	none := newEnv(t, service.WithNotifications(service.Notifications{}))
	_, tk = none.signIn(t, "pat", "member")
	_, err = none.client.EnableNtfy(ctx, as(tk, &apiv1.EnableNtfyRequest{}))
	wantNamedRefusal(t, "enable without ntfy", err, connect.CodeFailedPrecondition, "ntfy_unavailable")
	_, err = none.client.RegenerateNtfyTopic(ctx, as(tk, &apiv1.RegenerateNtfyTopicRequest{}))
	wantNamedRefusal(t, "regenerate without ntfy", err, connect.CodeFailedPrecondition, "ntfy_unavailable")
}

func TestNtfyTopicsAreDistinctPeople(t *testing.T) {
	e := newEnv(t)
	_, ana := e.signIn(t, "ana", "member")
	_, ben := e.signIn(t, "ben", "member")
	a, err := e.client.EnableNtfy(context.Background(), as(ana, &apiv1.EnableNtfyRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.client.EnableNtfy(context.Background(), as(ben, &apiv1.EnableNtfyRequest{}))
	if err != nil || a.Msg.GetTopic() == b.Msg.GetTopic() {
		t.Fatalf("topics %q and %q, %v; want two", a.Msg.GetTopic(), b.Msg.GetTopic(), err)
	}
}

// notificationRoleLoss populates a member, adds a second device, and returns the counts that must survive.
func notificationRoleLoss(t *testing.T, e env, tk, id string) map[string]int {
	t.Helper()
	populate(t, e, tk)
	registerDevice(t, e, tk, 2)
	before := rowsOf(t, e, id)
	if before["push_subscriptions"] != 2 || before["ntfy_topics"] != 1 || before["doses"] == 0 {
		t.Fatalf("rows before %v, want two devices, a topic and a dose", before)
	}
	return before
}

func checkNotificationsGone(t *testing.T, e env, id string, before map[string]int) {
	t.Helper()
	got := rowsOf(t, e, id)
	for table, n := range before {
		want := n
		if table == "push_subscriptions" || table == "ntfy_topics" {
			want = 0
		}
		if got[table] != want {
			t.Errorf("%s holds %d rows, want %d", table, got[table], want)
		}
	}
	again := func() error {
		tx, err := e.db.Writer().BeginTx(context.Background(), nil)
		if err != nil {
			return err
		}
		if err := hooks.RoleLoss(context.Background(), tx, id, []string{"member"}, nil); err != nil {
			_ = tx.Rollback()
			return err
		}
		return tx.Commit()
	}
	if err := again(); err != nil {
		t.Fatalf("hook run twice: %v", err)
	}
	if after := rowsOf(t, e, id); fmt.Sprint(after) != fmt.Sprint(got) {
		t.Fatalf("a second run changed %v to %v", got, after)
	}
}

func TestRoleLossRemovesNotifications(t *testing.T) {
	e := newEnv(t)
	e.signIn(t, "adm", "admin")
	id, tk := e.signIn(t, "mia", "member")
	before := notificationRoleLoss(t, e, tk, id)
	admin := useradmin.New(e.db, e.roles, nil, useradmin.WithRoleLossHook(hooks.RoleLoss))
	if err := admin.SetDisabled(context.Background(), useradmin.HostOperator, id, true); err != nil {
		t.Fatal(err)
	}
	checkNotificationsGone(t, e, id, before)
	if err := admin.SetDisabled(context.Background(), useradmin.HostOperator, id, false); err != nil {
		t.Fatal(err)
	}
	if devices, err := store.ListPushDevices(context.Background(), e.db, id); err != nil || len(devices) != 0 {
		t.Fatalf("devices after enabling again %v, %v; want none", devices, err)
	}
	if topic, err := store.NtfyTopic(context.Background(), e.db, id); err != nil || topic != "" {
		t.Fatalf("topic after enabling again %q, %v; want none", topic, err)
	}
}

func TestUnlinkRemovesNotifications(t *testing.T) {
	e := newEnv(t)
	e.signIn(t, "adm", "admin")
	id, tk := e.signIn(t, "mia", "member")
	const issuer = "https://auth.example"
	linkSSO(t, e, id, issuer, "sub-1")
	before := notificationRoleLoss(t, e, tk, id)
	admin := useradmin.New(e.db, e.roles, nil, useradmin.WithRoleLossHook(hooks.RoleLoss))
	if err := admin.Unlink(context.Background(), useradmin.HostOperator, id, issuer); err != nil {
		t.Fatal(err)
	}
	checkNotificationsGone(t, e, id, before)
}

func TestNotificationLogsCarryNoEndpoint(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	p256dh, auth, _, _ := pushKeys()
	endpoint := "https://push.example/secret-endpoint-path"
	dev, err := e.client.RegisterPushDevice(ctx, as(tk, &apiv1.RegisterPushDeviceRequest{Endpoint: endpoint, P256Dh: p256dh, Auth: auth, Label: "Chrome on Android"}))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = e.client.RegisterPushDevice(ctx, as(tk, &apiv1.RegisterPushDeviceRequest{Endpoint: "https://10.0.0.5/leak", P256Dh: p256dh, Auth: auth, Label: "x"}))
	if _, err := e.client.RemovePushDevice(ctx, as(tk, &apiv1.RemovePushDeviceRequest{Id: dev.Msg.GetDevice().GetId()})); err != nil {
		t.Fatal(err)
	}
	on, err := e.client.EnableNtfy(ctx, as(tk, &apiv1.EnableNtfyRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	next, err := e.client.RegenerateNtfyTopic(ctx, as(tk, &apiv1.RegenerateNtfyTopicRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	logs := e.log.String()
	for _, secret := range []string{endpoint, "10.0.0.5", p256dh, auth, on.Msg.GetTopic(), next.Msg.GetTopic(), "glpb-"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the log holds %q: %s", secret, logs)
		}
	}
}

// userNamed is the id of the person with username.
func userNamed(t *testing.T, e env, username string) string {
	t.Helper()
	var id string
	if err := e.db.Reader().QueryRow(`SELECT id FROM users WHERE username = ?`, username).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
