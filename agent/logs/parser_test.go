package logs

import "testing"

func TestParseSSHMessage(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		isLogin   bool
		isSuccess bool
		username  string
		sourceIp  string
	}{
		{"accepted", "Accepted password for barbisan from 127.0.0.1 port 41870 ssh2", true, true, "barbisan", "127.0.0.1"},
		{"invalid user", "Failed password for invalid user admin from 203.0.113.5 port 51234 ssh2", true, false, "admin", "203.0.113.5"},
		{"injection", "Failed password for invalid user a from 1.1.1.1 port 1 ssh2 from 203.0.113.5 port 2 ssh2", true, false, "a from 1.1.1.1 port 1 ssh2", "203.0.113.5"},
		{"session noise", "pam_unix(sshd:session): session closed for user barbisan", false, false, "", ""},
	}

	for _, test := range tests {
		event, isLogin := ParseSSHMessage(test.message)
		if isLogin != test.isLogin || event.IsSuccess != test.isSuccess ||
			event.Username != test.username || event.SourceIp != test.sourceIp {
			t.Errorf("%s: unexpected result %+v (isLogin=%v)", test.name, event, isLogin)
		}
	}
}
