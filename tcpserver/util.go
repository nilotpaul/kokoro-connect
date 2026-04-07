package tcpserver

import (
	"fmt"
	"hash/fnv"
	"io"
)

func showStartupMessage(w io.Writer) error {
	_, err := w.Write([]byte(
		"Welcome to Kokoro Connect 🩷\n" +
			"Available commands:\n" +
			"/nick    <name>   - change your name\n" +
			"/create  <id>     - create a room\n" +
			"/join    <id>     - join a chat room\n" +
			"/stats            - get joined room stats\n" +
			"/eegg             - easter egg\n" +
			"/quit             - disconnect\n\n",
	))
	return err
}

func writeStringTo(w io.Writer, from string, data string) error {
	_, err := fmt.Fprintf(w, "[%s]: %v\n", from, data)
	return err
}

func randomID(s string) string {
	h := fnv.New32a()
	h.Write([]byte(s))
	return fmt.Sprintf("%d", h.Sum32()%10000)
}
