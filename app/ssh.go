package app

import (
	"fmt"
	"os"
	"strings"
)

func RunSsh(password string, url string, port int, code string) error {
	urlSplit := strings.Split(url, "@")
	user := urlSplit[0]
	host := urlSplit[1]

	client, err := sshConnect(user, password, host, port)
	if err != nil {
		return fmt.Errorf("failed to dial: %w", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	session.Stdout = os.Stdout
	session.Stderr = os.Stderr

	err = session.Run(code) // Replace with your desired command
	if err != nil {
		return fmt.Errorf("failed to run command: %w", err)
	}
	return nil
}
