package client

import (
	"strconv"
	"strings"
)

// ContentAndPriority maps API record values into Terraform's presentation.
// MX has a separate preference attribute. SRV retains its full RDATA.
func (r Record) ContentAndPriority() (string, *int) {
	content, priority := r.Content, r.Priority
	switch r.Type {
	case "MX", "SRV":
		first, rest, ok := strings.Cut(content, " ")
		if p, err := strconv.ParseUint(first, 10, 16); ok && err == nil {
			if priority == nil {
				value := int(p)
				priority = &value
			}
			if r.Type == "MX" {
				content = rest
			}
		}
	case "TXT":
		if len(content) >= 2 && content[0] == content[len(content)-1] && (content[0] == '"' || content[0] == '\'') {
			content = content[1 : len(content)-1]
		}
	}
	return content, priority
}
