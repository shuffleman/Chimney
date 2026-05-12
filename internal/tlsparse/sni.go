package tlsparse

import (
	"errors"
)

var (
	ErrNotClientHello      = errors.New("not a ClientHello message")
	ErrNoSNI               = errors.New("no SNI extension found")
	ErrMalformedClientHello = errors.New("malformed ClientHello")
)

// ExtractSNI parses a TLS ClientHello message body (after the 5-byte record header
// and 4-byte handshake header) and extracts the Server Name Indication value.
// The input should be the raw handshake message bytes starting from the handshake
// message type byte.
func ExtractSNI(handshakeMsg []byte) (string, error) {
	if len(handshakeMsg) < 6 {
		return "", ErrMalformedClientHello
	}

	// Handshake type: 1 = ClientHello
	if handshakeMsg[0] != 1 {
		return "", ErrNotClientHello
	}

	// Skip handshake header (1 byte type + 3 bytes length)
	offset := 4

	// ClientHello: 2 bytes protocol version
	if offset+2 > len(handshakeMsg) {
		return "", ErrMalformedClientHello
	}
	offset += 2

	// 32 bytes random
	if offset+32 > len(handshakeMsg) {
		return "", ErrMalformedClientHello
	}
	offset += 32

	// Session ID: 1 byte length + data
	if offset+1 > len(handshakeMsg) {
		return "", ErrMalformedClientHello
	}
	sessionIDLen := int(handshakeMsg[offset])
	offset += 1 + sessionIDLen

	// Cipher suites: 2 bytes length + data
	if offset+2 > len(handshakeMsg) {
		return "", ErrMalformedClientHello
	}
	cipherSuitesLen := int(handshakeMsg[offset])<<8 | int(handshakeMsg[offset+1])
	offset += 2 + cipherSuitesLen

	// Compression methods: 1 byte length + data
	if offset+1 > len(handshakeMsg) {
		return "", ErrMalformedClientHello
	}
	compressionLen := int(handshakeMsg[offset])
	offset += 1 + compressionLen

	// Extensions: 2 bytes total length
	if offset+2 > len(handshakeMsg) {
		return "", ErrNoSNI
	}
	extensionsLen := int(handshakeMsg[offset])<<8 | int(handshakeMsg[offset+1])
	offset += 2

	extensionsEnd := offset + extensionsLen
	if extensionsEnd > len(handshakeMsg) {
		extensionsEnd = len(handshakeMsg)
	}

	// Iterate extensions looking for SNI (type 0x0000)
	for offset+4 <= extensionsEnd {
		extType := int(handshakeMsg[offset])<<8 | int(handshakeMsg[offset+1])
		extLen := int(handshakeMsg[offset+2])<<8 | int(handshakeMsg[offset+3])
		offset += 4

		if extType == 0x0000 {
			// SNI extension
			// 2 bytes server name list length
			if offset+2 > extensionsEnd {
				return "", ErrMalformedClientHello
			}
			// server name list length
			offset += 2

			// 1 byte name type (0 = hostname)
			if offset+1 > extensionsEnd {
				return "", ErrMalformedClientHello
			}
			nameType := handshakeMsg[offset]
			offset += 1

			if nameType != 0 {
				return "", ErrNoSNI
			}

			// 2 bytes name length
			if offset+2 > extensionsEnd {
				return "", ErrMalformedClientHello
			}
			nameLen := int(handshakeMsg[offset])<<8 | int(handshakeMsg[offset+1])
			offset += 2

			if offset+nameLen > extensionsEnd {
				return "", ErrMalformedClientHello
			}

			return string(handshakeMsg[offset : offset+nameLen]), nil
		}

		offset += extLen
	}

	return "", ErrNoSNI
}
