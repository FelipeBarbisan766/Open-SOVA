package logs

import "regexp"

var (
	// The command itself is not captured: it may contain passwords or tokens.
	sudoCommandPattern = regexp.MustCompile(
		`^\s*(\S+) : (?:TTY=\S+ ; )?PWD=.*? ; USER=(\S+) ; (?:.*? ; )?COMMAND=`)

	// ruser is who ran sudo and typed the wrong password.
	sudoFailurePattern = regexp.MustCompile(
		`^pam_unix\(sudo:auth\): authentication failure; .*\bruser=(\S+) `)
)

// ParseSudoMessage recognizes allowed commands and authentication failures.
func ParseSudoMessage(message string) (LoginEvent, bool) {
	if groups := sudoCommandPattern.FindStringSubmatch(message); groups != nil {
		return LoginEvent{
			Service:    "sudo",
			IsSuccess:  true,
			Username:   groups[1],
			TargetUser: groups[2],
		}, true
	}

	if groups := sudoFailurePattern.FindStringSubmatch(message); groups != nil {
		return LoginEvent{
			Service:    "sudo",
			AuthMethod: "password",
			Username:   groups[1],
		}, true
	}

	return LoginEvent{}, false
}