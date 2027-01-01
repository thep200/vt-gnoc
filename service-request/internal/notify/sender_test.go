package notify

import (
	"bufio"
	"context"
	"encoding/base64"
	"log/slog"
	"net"
	"net/mail"
	"strings"
	"testing"

	"service-request/config"
	"service-request/internal/org"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// serveSMTP accepts one message and returns it.
func serveSMTP(t *testing.T) (string, <-chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { l.Close() })
	received := make(chan string, 1)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		say := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		say("220 test")
		in := bufio.NewReader(conn)
		var data strings.Builder
		for inData := false; ; {
			line, err := in.ReadString('\n')
			if err != nil {
				return
			}
			switch {
			case inData && line == ".\r\n":
				inData = false
				received <- data.String()
				say("250 ok")
			case inData:
				data.WriteString(line)
			case strings.HasPrefix(line, "DATA"):
				inData = true
				say("354 go")
			case strings.HasPrefix(line, "QUIT"):
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	return l.Addr().String(), received
}

func TestSMTPSenderDelivers(t *testing.T) {
	addr, received := serveSMTP(t)
	sender := NewSender(config.SMTP{Addr: addr, From: "gnoc@example.org"}, slog.Default())
	err := sender.Send(context.Background(), Message{
		To: org.Employee{Email: "an@example.org"},
		// A title may contain line breaks; they must not become headers.
		Subject: "[SR-1] Đã duyệt\r\nBcc: other@example.org",
		Body:    "Yêu cầu đã được duyệt",
	})
	require.NoError(t, err)

	m, err := mail.ReadMessage(strings.NewReader(<-received))
	require.NoError(t, err)
	assert.Empty(t, m.Header.Get("Bcc"))
	assert.Equal(t, "an@example.org", m.Header.Get("To"))
	body, err := base64.StdEncoding.DecodeString(readAll(t, m))
	require.NoError(t, err)
	assert.Equal(t, "Yêu cầu đã được duyệt", string(body))
}

func readAll(t *testing.T, m *mail.Message) string {
	t.Helper()
	var b strings.Builder
	s := bufio.NewScanner(m.Body)
	for s.Scan() {
		b.WriteString(s.Text())
	}
	return b.String()
}
