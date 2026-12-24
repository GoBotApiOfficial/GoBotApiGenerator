package utils

import (
	"slices"
	"strings"
)

// IsChatIDWithUsername reports whether the field is a chat identifier, such as
// chat_id or from_chat_id, that also accepts a username in the format @username.
func IsChatIDWithUsername(name string, types []string) bool {
	return strings.HasSuffix(name, "chat_id") && slices.Contains(types, "Integer") && slices.Contains(types, "String")
}
