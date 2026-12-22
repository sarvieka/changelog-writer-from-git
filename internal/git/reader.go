package git

// reader.go converts that history into Commit objects.

import (
	"bufio"
	"fmt"
	"strings"
)

// Cut() function comes as an inbuilt function with "strings" pacakge in go.
// ** func Cut(s string, sep string) (before, after string, found bool) ; s -> string, sep -> separator

// ParseGitLog parses the tab-separated output produced by RunGitLog.
// raw: the raw git output returned by RunGitLog.
// output: a slice of Commit objects, each representing a commit in the Git history.
// Commit object was a type created in types.go (Slice: []Type)

func ParseGitLog(raw string) ([]Commit, error) {
	scanner := bufio.NewScanner(strings.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 64*1024), len(raw)+1)
	commits := make([]Commit, 0) // make is an inbuilt function in go to intilaise / create slices, maps, channels
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		// **
		hash, subject, ok := strings.Cut(line, "\t") // "\t" is a tab character. (which is the separator)
		if !ok || hash == "" || subject == "" {
			return nil, fmt.Errorf("malformed Git log record on line %d", lineNumber)
		}

		commits = append(commits, Commit{Hash: hash, Subject: subject})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read Git log output: %w", err)
	}

	return commits, nil
}
