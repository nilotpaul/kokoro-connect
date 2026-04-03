package tcpserver

import "io"

func showStartupMessage(w io.Writer) error {
	_, err := w.Write([]byte(
		"Welcome to Kokoro Connect 💙\n" +
			"Available commands:\n" +
			"/nick <name>   - change your name\n" +
			"/rooms <id>    - join a chat room\n" +
			"/quit          - disconnect\n\n",
	))
	return err
}
