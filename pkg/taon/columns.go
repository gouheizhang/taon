package taon

import (
	"fmt"
	"sort"
	"strings"
)

// Columns allows to parse comma separated list of columns
type Columns []string

// Set is a setter for Columns
func (c *Columns) Set(value string) error {
	parts := strings.Split(value, ",")
	*c = append(*c, parts...)
	return nil
}

func (c *Columns) String() string {
	if c == nil {
		return "[]"
	}
	return fmt.Sprintf("[%s]", strings.Join(*c, " "))
}

// expand resolves column selectors against flattened paths. Exact keys win,
// including keys that happen to contain a literal '*'.
func (c Columns) expand(available map[string]bool) ([]string, error) {
	var result []string
	seen := make(map[string]bool)
	add := func(key string) {
		if !seen[key] {
			result = append(result, key)
			seen[key] = true
		}
	}

	for _, selector := range c {
		if available[selector] {
			add(selector)
			continue
		}
		var matches []string
		switch {
		case strings.HasSuffix(selector, ".*"):
			prefix := strings.TrimSuffix(selector, "*")
			for key := range available {
				if strings.HasPrefix(key, prefix) {
					matches = append(matches, key)
				}
			}
		case strings.HasPrefix(selector, "*."), !strings.Contains(selector, "."):
			suffix := "." + strings.TrimPrefix(selector, "*.")
			for key := range available {
				if strings.HasSuffix(key, suffix) {
					matches = append(matches, key)
				}
			}
		}
		if len(matches) == 0 {
			if strings.HasPrefix(selector, "*.") || strings.HasSuffix(selector, ".*") {
				return nil, fmt.Errorf("no columns match %q", selector)
			}
			// Keep the existing blank column for a missing literal key.
			add(selector)
			continue
		}
		sort.Strings(matches)
		for _, match := range matches {
			add(match)
		}
	}
	return result, nil
}
