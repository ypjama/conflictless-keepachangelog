package conflictless

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

const (
	minRegexMatches = 2
)

func readFile(filepath string) string {
	file, err := os.Open(filepath)
	if err != nil {
		return ""
	}

	defer file.Close()

	stats, statsErr := file.Stat()
	if statsErr != nil {
		return ""
	}

	fileBytes := make([]byte, stats.Size())
	bufr := bufio.NewReader(file)

	_, err = bufr.Read(fileBytes)
	if err != nil {
		return ""
	}

	return string(fileBytes)
}

// ParseRepositoryURL detects the repository URL from the git config file.
func ParseRepositoryURL(cfg *Config) string {
	gitConfig := readFile(cfg.RepositoryConfigFile)

	re := regexp.MustCompile(`\[remote "origin"\][^[]+url = (.+)`)
	matches := re.FindStringSubmatch(gitConfig)

	if len(matches) < minRegexMatches {
		return ""
	}

	return HTTPSURLFromGitRemoteOrigin(matches[1])
}

// ParseCurrentGitBranchAsFilename parses the current git branch name from the .git/HEAD file.
func ParseCurrentGitBranchAsFilename(cfg *Config) (string, error) {
	headFile := readFile(cfg.RepositoryHeadFile)
	extension := cfg.ChangeFileFormat

	re := regexp.MustCompile(`ref: refs/heads/(.+)`)
	matches := re.FindStringSubmatch(headFile)

	if len(matches) < minRegexMatches {
		return "", ErrFailedToParseBranch
	}

	nameWithoutExtention := Basename(matches[1])
	if nameWithoutExtention == "" {
		return "", ErrFailedToParseBranch
	}

	return fmt.Sprintf("%s.%s", nameWithoutExtention, Basename(extension)), nil
}

// Basename takes a string and converts it to valid basename.
func Basename(branch string) string {
	branch = norm.NFD.String(strings.TrimSpace(branch))

	for _, reg := range []struct {
		expression  string
		replacement string
	}{
		{`[\.\/_\\]+`, "-"},
		{`\p{Mn}+`, ""},
		{`[-]{2}`, "-"},
		{`[^a-zA-Z0-9\.\-]`, ""},
	} {
		re := regexp.MustCompile(reg.expression)
		branch = re.ReplaceAllString(branch, reg.replacement)
	}

	return branch
}

// HTTPSURLFromGitRemoteOrigin converts a git remote origin URL to an HTTPS URL.
//
// Supported forms are HTTP(S) URLs, ssh:// URLs and scp-like SSH remotes
// (e.g. git@gitlab.com:group/subgroup/project.git). An SSH port is dropped,
// as it is not the port of the web interface; an HTTP(S) port is kept.
func HTTPSURLFromGitRemoteOrigin(origin string) string {
	origin = strings.TrimSpace(origin)

	isHTTP := false

	for _, scheme := range []string{"https://", "http://"} {
		if rest, found := strings.CutPrefix(origin, scheme); found {
			origin = rest
			isHTTP = true
		}
	}

	origin = strings.TrimPrefix(origin, "ssh://")

	// Drop the user part, e.g. "git@".
	origin = regexp.MustCompile(`^[^@/]+@`).ReplaceAllString(origin, "")

	if !isHTTP {
		// "host:path" (scp-like) and "host:port/path" (ssh://) both become "host/path".
		origin = regexp.MustCompile(`^([^:/]+):(?:\d+/)?`).ReplaceAllString(origin, "$1/")
	}

	origin = strings.TrimSuffix(origin, "/")
	origin = strings.TrimSuffix(origin, ".git")

	return "https://" + origin
}

// ParseReleaseHeaders parses the release headers from a changelog file.
func ParseReleaseHeaders(data []byte) []string {
	headers := make([]string, 0)

	re := regexp.MustCompile(`##\s*\[(.+)]`)
	matches := re.FindAllStringSubmatch(string(data), -1)

	for _, match := range matches {
		headers = append(headers, strings.Trim(match[1], " v"))
	}

	return headers
}
