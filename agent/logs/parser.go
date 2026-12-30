package logs

import (
	"regexp"
	"strconv"
)

// Anchored at both ends: the username is attacker-controlled text.
var sshAuthPattern = regexp.MustCompile(
	`^(Accepted|Failed) (\S+) for (?:invalid user )?(.*) from (\S+) port (\d+) ssh2(?:: .*)?$`)

// ParseSSHMessage returns false when the message is not a login attempt.
func ParseSSHMessage(message string) (LoginEvent, bool) {
	groups := sshAuthPattern.FindStringSubmatch(message)
	if groups == nil {
		return LoginEvent{}, false
	}

	port, err := strconv.Atoi(groups[5])
	if err != nil {
		return LoginEvent{}, false
	}

	return LoginEvent{
		Service:    "ssh",
		IsSuccess:  groups[1] == "Accepted",
		AuthMethod: groups[2],
		Username:   groups[3],
		SourceIp:   groups[4],
		SourcePort: port,
	}, true
}
