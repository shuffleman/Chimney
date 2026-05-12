package transport

// SessionMode represents the current mode of a relay session.
type SessionMode int

const (
	// ModePassthrough is the default mode: bidirectional TCP byte relay.
	ModePassthrough SessionMode = iota
	// ModeCovert is active after successful authentication.
	// Covert data is carried within TLS Records.
	ModeCovert
)

// SessionState tracks the state machine for a single relay connection.
type SessionState struct {
	mode          SessionMode
	authVerified  bool
}

func NewSessionState() *SessionState {
	return &SessionState{
		mode: ModePassthrough,
	}
}

// Mode returns the current session mode.
func (s *SessionState) Mode() SessionMode {
	return s.mode
}

// AuthVerified returns whether authentication has been verified.
func (s *SessionState) AuthVerified() bool {
	return s.authVerified
}

// TransitionToCovert switches to covert mode after successful authentication.
func (s *SessionState) TransitionToCovert() {
	s.authVerified = true
	s.mode = ModeCovert
}

// StayPassthrough keeps the session in passthrough mode (auth failure).
func (s *SessionState) StayPassthrough() {
	s.authVerified = false
	// mode remains ModePassthrough
}
