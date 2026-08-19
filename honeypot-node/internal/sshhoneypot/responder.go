package sshhoneypot

import "strings"

// StubResponder is a placeholder ResponseFunc used until the node is wired
// up to the Manager's LLM service. It handles just enough common commands
// to make local testing of the SSH plumbing feel real, and falls back to a
// generic "command not found" for anything else.
//
// This will be replaced (not extended) once the Manager client exists —
// real command emulation should come from the LLM, not a growing switch
// statement here.
func StubResponder(sess Session, command string) string {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return ""
	}

	switch fields[0] {
	case "whoami":
		return sess.User
	case "id":
		return "uid=1000(" + sess.User + ") gid=1000(" + sess.User + ") groups=1000(" + sess.User + "),27(sudo)"
	case "pwd":
		return "/home/" + sess.User
	case "ls", "ll":
		return "app  backups  logs  scripts"
	case "uname":
		return "Linux prod-web-01 5.15.0-105-generic x86_64 GNU/Linux"
	case "hostname":
		return "prod-web-01"
	case "cat":
		if len(fields) > 1 && fields[1] == "/etc/passwd" {
			return "root:x:0:0:root:/root:/bin/bash\n" + sess.User + ":x:1000:1000::/home/" + sess.User + ":/bin/bash"
		}
		return "cat: " + strings.Join(fields[1:], " ") + ": No such file or directory"
	default:
		return fields[0] + ": command not found"
	}
}
