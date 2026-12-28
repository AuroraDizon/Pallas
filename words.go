package main

// Tidying what was heard.

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// "new paragraph" and "new line" as commands, unless they are part of a sentence ("a new line")
	command = regexp.MustCompile(`(?i)(^|[^\pL])(new paragraph|new line|newline)\b[.,!?;:]*\s*`)
	article = regexp.MustCompile(`(?i)\b(a|an|the|this|that|each|every|one|another|his|her|their|my|your|our|its|first|next|last|whole|brand)\s*$`)
)

func commands(s string) string {
	var out strings.Builder
	for {
		m := command.FindStringSubmatchIndex(s)
		if m == nil {
			break
		}
		if article.MatchString(s[:m[4]]) {
			out.WriteString(s[:m[5]])
			s = s[m[5]:]
			continue
		}
		before := strings.TrimRight(s[:m[4]], " ,;:")
		out.WriteString(before)
		if strings.EqualFold(s[m[4]:m[5]], "new paragraph") {
			out.WriteString("\n\n")
		} else {
			out.WriteString("\n")
		}
		s = capital(s[m[1]:])
	}
	out.WriteString(s)
	return out.String()
}

func capital(s string) string {
	for i, r := range s {
		return s[:i] + string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

func join(a, b string) string {
	if a == "" || b == "" || strings.HasSuffix(a, "\n") || strings.HasPrefix(b, "\n") {
		return a + b
	}
	return a + " " + b
}

func ends(s string) bool {
	s = strings.TrimRight(s, `"'”’)`)
	return s != "" && strings.ContainsRune(".!?…", []rune(s)[len([]rune(s))-1])
}
