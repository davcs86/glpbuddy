package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/webpush"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// Notifications is what this server offers: Web Push when VAPIDPublicKey is set, ntfy when NtfyTopicPrefix is.
type Notifications struct{ VAPIDPublicKey, NtfyServer, NtfyTopicPrefix string }

// WithNotifications sets what the server offers; without it neither channel is.
func WithNotifications(n Notifications) Option { return func(s *Service) { s.notifications = n } }

// SetNotifications sets what the server offers; call it before any listener serves.
func (s *Service) SetNotifications(n Notifications) { s.notifications = n }

const topicAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// newTopic is the prefix, a hyphen and NtfyTopicRandomLen characters of topicAlphabet, uniform by rejection sampling.
func newTopic(prefix string) (string, error) {
	const limit = 256 / len(topicAlphabet) * len(topicAlphabet)
	out := make([]byte, 0, constants.NtfyTopicRandomLen)
	buf := make([]byte, constants.NtfyTopicRandomLen)
	for len(out) < constants.NtfyTopicRandomLen {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, b := range buf {
			if int(b) < limit && len(out) < constants.NtfyTopicRandomLen {
				out = append(out, topicAlphabet[int(b)%len(topicAlphabet)])
			}
		}
	}
	return prefix + "-" + string(out), nil
}

func pushDeviceMsg(d store.PushDevice) *apiv1.PushDevice {
	return &apiv1.PushDevice{Id: d.ID, Label: d.Label, AddedAt: instant(d.CreatedAt)}
}

func (s *Service) GetNotificationSettings(ctx context.Context, _ *connect.Request[apiv1.GetNotificationSettingsRequest]) (*connect.Response[apiv1.GetNotificationSettingsResponse], error) {
	res := &apiv1.GetNotificationSettingsResponse{}
	if s.notifications.VAPIDPublicKey != "" {
		res.PushAvailable, res.VapidPublicKey = true, s.notifications.VAPIDPublicKey
	}
	devices, err := store.ListPushDevices(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "list push devices", err)
	}
	for _, d := range devices {
		res.Devices = append(res.Devices, pushDeviceMsg(d))
	}
	if s.notifications.NtfyTopicPrefix != "" {
		res.NtfyAvailable, res.NtfyServer = true, s.notifications.NtfyServer
		if res.NtfyTopic, err = store.NtfyTopic(ctx, s.db, caller(ctx)); err != nil {
			return nil, s.internal(ctx, "read ntfy topic", err)
		}
	}
	return connect.NewResponse(res), nil
}

func (s *Service) RegisterPushDevice(ctx context.Context, req *connect.Request[apiv1.RegisterPushDeviceRequest]) (*connect.Response[apiv1.RegisterPushDeviceResponse], error) {
	if s.notifications.VAPIDPublicKey == "" {
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "push_unavailable")
	}
	m := req.Msg
	if !webpush.ValidEndpoint(m.GetEndpoint()) {
		return nil, invalid("push_endpoint")
	}
	if _, _, err := webpush.ParseKeys(m.GetP256Dh(), m.GetAuth()); err != nil {
		return nil, invalid("push_keys")
	}
	d, err := store.PutPushDevice(ctx, s.db, caller(ctx), store.PushDevice{Label: m.GetLabel(), Endpoint: m.GetEndpoint(),
		P256dh: m.GetP256Dh(), Auth: m.GetAuth()}, constants.MaxPushDevices, s.now())
	switch {
	case errors.Is(err, store.ErrTooManyDevices):
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "too_many_devices")
	case err != nil:
		return nil, s.internal(ctx, "register push device", err)
	}
	return connect.NewResponse(&apiv1.RegisterPushDeviceResponse{Device: pushDeviceMsg(d)}), nil
}

func (s *Service) RemovePushDevice(ctx context.Context, req *connect.Request[apiv1.RemovePushDeviceRequest]) (*connect.Response[apiv1.RemovePushDeviceResponse], error) {
	switch err := store.DeletePushDevice(ctx, s.db, caller(ctx), req.Msg.GetId()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "remove push device", err)
	}
	return connect.NewResponse(&apiv1.RemovePushDeviceResponse{}), nil
}

func (s *Service) EnableNtfy(ctx context.Context, _ *connect.Request[apiv1.EnableNtfyRequest]) (*connect.Response[apiv1.EnableNtfyResponse], error) {
	if s.notifications.NtfyTopicPrefix == "" {
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "ntfy_unavailable")
	}
	topic, err := store.NtfyTopic(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "read ntfy topic", err)
	}
	if topic == "" {
		if topic, err = s.putNewTopic(ctx); err != nil {
			return nil, err
		}
	}
	return connect.NewResponse(&apiv1.EnableNtfyResponse{Topic: topic}), nil
}

func (s *Service) RegenerateNtfyTopic(ctx context.Context, _ *connect.Request[apiv1.RegenerateNtfyTopicRequest]) (*connect.Response[apiv1.RegenerateNtfyTopicResponse], error) {
	if s.notifications.NtfyTopicPrefix == "" {
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "ntfy_unavailable")
	}
	current, err := store.NtfyTopic(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "read ntfy topic", err)
	}
	if current == "" {
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "ntfy_off")
	}
	topic, err := s.putNewTopic(ctx)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.RegenerateNtfyTopicResponse{Topic: topic}), nil
}

func (s *Service) DisableNtfy(ctx context.Context, _ *connect.Request[apiv1.DisableNtfyRequest]) (*connect.Response[apiv1.DisableNtfyResponse], error) {
	if err := store.DeleteNtfyTopic(ctx, s.db, caller(ctx)); err != nil {
		return nil, s.internal(ctx, "disable ntfy", err)
	}
	return connect.NewResponse(&apiv1.DisableNtfyResponse{}), nil
}

// putNewTopic makes a topic and stores it as the caller's, replacing any.
func (s *Service) putNewTopic(ctx context.Context) (string, error) {
	topic, err := newTopic(s.notifications.NtfyTopicPrefix)
	if err != nil {
		return "", s.internal(ctx, "make ntfy topic", err)
	}
	if err := store.PutNtfyTopic(ctx, s.db, caller(ctx), topic, s.now()); err != nil {
		return "", s.internal(ctx, "store ntfy topic", err)
	}
	return topic, nil
}
