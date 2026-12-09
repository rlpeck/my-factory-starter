package steps

import (
	"net"
	"path/filepath"
)

// The test releases the reviewers only after all three have reached the gate.
// There are no sleeps or timing-dependent overlap assertions.
func (s *scenario) reviewerGate() (string, func(), error) {
	path := filepath.Join(s.root, "reviewers.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		return "", nil, err
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		var peers []net.Conn
		defer func() {
			for _, peer := range peers {
				_ = peer.Close()
			}
		}()
		for range reviewers {
			peer, err := listener.Accept()
			if err != nil {
				return
			}
			peers = append(peers, peer)
		}
		for _, peer := range peers {
			_, _ = peer.Write([]byte("go"))
		}
	}()
	return path, func() { _ = listener.Close(); <-done }, nil
}
