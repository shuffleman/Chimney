package tlsparse

// HandshakeDetector tracks the state of TLS handshake progress by observing
// TLS record headers. It determines when the handshake is complete and the
// connection has transitioned to application data.
type HandshakeDetector struct {
	seenChangeCipherSpec bool
	seenFinished         bool
	handshakeComplete    bool
}

func NewHandshakeDetector() *HandshakeDetector {
	return &HandshakeDetector{}
}

// Feed processes a TLS record header and updates the handshake state.
// Returns true if the record is part of the handshake phase.
// Returns false once application data records appear (handshake complete).
func (d *HandshakeDetector) Feed(h RecordHeader) bool {
	if d.handshakeComplete {
		return false
	}

	switch h.ContentType {
	case ContentTypeHandshake:
		return true
	case ContentTypeChangeCipherSpec:
		d.seenChangeCipherSpec = true
		return true
	case ContentTypeApplicationData:
		d.handshakeComplete = true
		return false
	case ContentTypeAlert:
		// Alerts during handshake are expected (e.g., warning for close_notify)
		return true
	default:
		return true
	}
}

// IsComplete returns true if the handshake has been determined complete.
func (d *HandshakeDetector) IsComplete() bool {
	return d.handshakeComplete
}
