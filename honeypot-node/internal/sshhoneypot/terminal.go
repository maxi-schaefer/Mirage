package sshhoneypot

import (
	"fmt"

	"github.com/gliderlabs/ssh"
)

// fakeTerminal renders a believable shell prompt/MOTD so the session looks
// like a real Linux box rather than an obvious trap.
type fakeTerminal struct {
	sess     ssh.Session
	hostname string
	user     string
	cwd      string
}

func newFakeTerminal(sess ssh.Session, hostname, user string) *fakeTerminal {
	if hostname == "" {
		hostname = "prod-web-01"
	}
	return &fakeTerminal{
		sess:     sess,
		hostname: hostname,
		user:     user,
		cwd:      "~",
	}
}

func (t *fakeTerminal) writeMOTD() {
	motd := fmt.Sprintf(
		"Welcome to Ubuntu 22.04.4 LTS (GNU/Linux 5.15.0-105-generic x86_64)\n\n"+
			" * Documentation:  https://help.ubuntu.com\n"+
			" * Management:     https://landscape.canonical.com\n"+
			" * Support:        https://ubuntu.com/pro\n\n"+
			"Last login: from 10.0.%d.%d\n",
		crc8(t.user)%255, crc8(t.hostname)%255,
	)
	fmt.Fprint(t.sess, motd)
}

func (t *fakeTerminal) writePrompt() {
	prompt := fmt.Sprintf("%s@%s:%s$ ", t.user, t.hostname, t.cwd)
	fmt.Fprint(t.sess, prompt)
}

// crc8 is a tiny, dependency-free way to derive stable-looking pseudo-random
// octets from a string, just so repeated logins from the same user show a
// consistent (but fake) "last login" IP instead of a new random one each time.
func crc8(s string) int {
	sum := 0
	for _, c := range s {
		sum = (sum*31 + int(c)) % 256
	}
	if sum < 0 {
		sum = -sum
	}
	return sum
}
