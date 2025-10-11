package app

import (
	"fmt"

	"golang.org/x/crypto/ssh"
)

func sshConnect(user string, password string, host string, port int) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Not recommended for production
	}

	return ssh.Dial("tcp", fmt.Sprintf("%s:%d", host, port), config)
}
