package collector

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"whyflaky/internal/types"
)

type GitAnalyzer struct {
}

func NewGitAnalyzer() *GitAnalyzer {
	return &GitAnalyzer{}
}

func (g *GitAnalyzer) AnalyzeFile(filePath string) (*types.GitHistory, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	commits, err := g.getFileHistory(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file history: %w", err)
	}

	blameInfo, err := g.getBlameInfo(absPath)
	if err != nil {
		blameInfo = make(map[int]types.GitCommit)
	}

	recentChanges := commits
	if len(commits) > 10 {
		recentChanges = commits[:10]
	}

	return &types.GitHistory{
		Commits:       commits,
		BlameInfo:     blameInfo,
		RecentChanges: recentChanges,
	}, nil
}

func (g *GitAnalyzer) getFileHistory(filePath string) ([]types.GitCommit, error) {
	cmd := exec.Command("git", "log", "--follow",
		"--pretty=format:%H|%an|%at|%s",
		"--", filePath)

	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	return g.parseGitLog(out.String())
}

func (g *GitAnalyzer) parseGitLog(output string) ([]types.GitCommit, error) {
	var commits []types.GitCommit

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 4)
		if len(parts) != 4 {
			continue
		}

		var timestamp int64
		_, _ = fmt.Sscanf(parts[2], "%d", &timestamp)

		commit := types.GitCommit{
			Hash:    parts[0],
			Author:  parts[1],
			Date:    time.Unix(timestamp, 0),
			Message: parts[3],
		}

		commits = append(commits, commit)
	}

	return commits, scanner.Err()
}

func (g *GitAnalyzer) getBlameInfo(filePath string) (map[int]types.GitCommit, error) {
	cmd := exec.Command("git", "blame", "--line-porcelain", filePath)

	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git blame failed: %w", err)
	}

	return g.parseGitBlame(out.String())
}

func (g *GitAnalyzer) parseGitBlame(output string) (map[int]types.GitCommit, error) {
	blameInfo := make(map[int]types.GitCommit)

	var currentCommit types.GitCommit
	var currentLine int

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()

		if len(line) > 40 && line[0] != '\t' {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				currentCommit.Hash = parts[0]
				_, _ = fmt.Sscanf(parts[2], "%d", &currentLine)
			}
		}

		if strings.HasPrefix(line, "author ") {
			currentCommit.Author = strings.TrimPrefix(line, "author ")
		}

		if strings.HasPrefix(line, "author-time ") {
			var timestamp int64
			_, _ = fmt.Sscanf(strings.TrimPrefix(line, "author-time "), "%d", &timestamp)
			currentCommit.Date = time.Unix(timestamp, 0)
		}

		if strings.HasPrefix(line, "summary ") {
			currentCommit.Message = strings.TrimPrefix(line, "summary ")
		}

		if strings.HasPrefix(line, "\t") {
			blameInfo[currentLine] = currentCommit
			currentCommit = types.GitCommit{}
		}
	}

	return blameInfo, scanner.Err()
}
