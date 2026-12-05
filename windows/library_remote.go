package main

import (
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/egoist/mygo"
	"windows/internal/remoteworkspace"
)

// Set at build time for distributions that include a managed relay address.
var remoteRelayOrigin string

func (l *Library) openRemoteWorkspace(changed func()) bool {
	root, err := mygo.App.Path(mygo.PathUserData)
	if err == nil {
		name, _ := os.Hostname()
		if name == "" {
			name = "Kinpage · Windows"
		}
		l.remoteWorkspace, err = remoteworkspace.OpenHost(root, name, func() (string, error) {
			s, err := l.open()
			if err != nil {
				return "", err
			}
			id, _, err := s.PublishWorkspace()
			return id, err
		}, http.HandlerFunc(l.ensureAPIServer().ServePairedMobile), changed)
	}
	l.remoteWorkspaceErr = err
	return err == nil
}

func (l *Library) runRemoteWorkspace(ctx context.Context) { l.remoteWorkspace.Run(ctx) }

func (l *Library) RemoteWorkspaceStatus() (remoteworkspace.Status, error) {
	if l.remoteWorkspace == nil {
		return remoteworkspace.Status{}, l.remoteUnavailable()
	}
	return l.remoteWorkspace.Status(), nil
}

func (l *Library) DefaultRemoteRelay() string { return remoteRelayOrigin }

func (l *Library) ConfigureRemoteWorkspace(origin string) error {
	if l.remoteWorkspace == nil {
		return l.remoteUnavailable()
	}
	return l.remoteWorkspace.Configure(origin)
}

func (l *Library) NewRemotePairing() (remoteworkspace.Pairing, error) {
	if l.remoteWorkspace == nil {
		return remoteworkspace.Pairing{}, l.remoteUnavailable()
	}
	return l.remoteWorkspace.NewPairing()
}

func (l *Library) RevokeRemoteDevice(id string) error {
	if l.remoteWorkspace == nil {
		return l.remoteUnavailable()
	}
	return l.remoteWorkspace.Revoke(id)
}

func (l *Library) remoteUnavailable() error {
	if l.remoteWorkspaceErr != nil {
		return l.remoteWorkspaceErr
	}
	return errors.New("remote workspace is unavailable")
}
