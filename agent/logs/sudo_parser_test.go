package logs

import "testing"

func TestParseSudoMessage(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		isLogin   bool
		isSuccess bool
		username  string
	}{
		{"command", "barbisan : TTY=/dev/pts/2 ; PWD=/home/barbisan ; USER=root ; COMMAND=/usr/bin/true", true, true, "barbisan"},
		{"failure", "pam_unix(sudo:auth): authentication failure; logname=barbisan uid=1000 euid=0 tty=/dev/pts/3 ruser=barbisan rhost=  user=barbisan", true, false, "barbisan"},
		{"session noise", "pam_unix(sudo:session): session closed for user root", false, false, ""},
	}

	for _, test := range tests {
		event, isLogin := ParseSudoMessage(test.message)
		if isLogin != test.isLogin || event.IsSuccess != test.isSuccess || event.Username != test.username {
			t.Errorf("%s: unexpected result %+v (isLogin=%v)", test.name, event, isLogin)
		}
	}
}