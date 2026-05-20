package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/05sec/ulogo"
)

// RunMessages prints logged string messages.
func RunMessages(w io.Writer, filename string) error {
	log, err := ulogo.Load(filename, ulogo.WithMessageFilter([]string{"event"}))
	if err != nil {
		return err
	}
	messages := make([]messageLine, 0, len(log.LoggedMessages))
	if log.Info["sys_name"].String() == "PX4" {
		events, err := ulogo.LoggedPX4Events(log)
		if err == nil {
			for _, event := range events {
				messages = append(messages, messageLine{
					timestamp: event.Timestamp,
					level:     event.LogLevel,
					message:   event.Message,
				})
			}
			for _, message := range log.LoggedMessages {
				if strings.HasSuffix(message.Message, "\t") {
					continue
				}
				messages = append(messages, messageLine{
					timestamp: message.Timestamp,
					level:     message.LogLevelString(),
					message:   message.Message,
				})
			}
		}
	}
	if len(messages) == 0 {
		for _, message := range log.LoggedMessages {
			messages = append(messages, messageLine{
				timestamp: message.Timestamp,
				level:     message.LogLevelString(),
				message:   message.Message,
			})
		}
	}

	sort.SliceStable(messages, func(i, j int) bool {
		return messages[i].timestamp < messages[j].timestamp
	})
	for _, message := range messages {
		h, m, s := hms(int(message.timestamp / 1_000_000))
		fmt.Fprintf(w, "%d:%02d:%02d %s: %s\n", h, m, s, message.level, message.message)
	}
	return nil
}

type messageLine struct {
	timestamp uint64
	level     string
	message   string
}
