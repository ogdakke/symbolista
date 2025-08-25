package cmd

import "fmt"

type HelpTopic struct {
	Name        string
	Aliases     []string
	Description string
	Content     string
}

var helpTopics = []HelpTopic{
	{
		Name:        "ignore-glob",
		Aliases:     []string{"ignore", "glob", "patterns"},
		Description: "Help with --ignore-glob patterns",
		Content: `Ignore Glob Patterns Help

The --ignore-glob flag allows you to specify additional patterns to ignore files
beyond what's in .gitignore

BASIC SYNTAX:
  *          Matches any characters except path separator
  **         Matches any characters including path separators (recursive)

EXAMPLES:

Simple file patterns:
  --ignore-glob "*.log"              # Ignore all .log files
  --ignore-glob "*.tmp"              # Ignore all .tmp files

Directory patterns:
  --ignore-glob "temp/**"            # Ignore everything in temp/ directories
  --ignore-glob "**/node_modules/**" # Ignore all node_modules directories
  --ignore-glob "build/**"           # Ignore everything in build/ directory

Specific file patterns:
  --ignore-glob "**/config.local.*"  # Ignore config.local.* files anywhere
  --ignore-glob "test_*.go"          # Ignore test files starting with test_

Multiple patterns:
  --ignore-glob "*.log" --ignore-glob "temp/**" --ignore-glob "*.tmp"

NOTE: Patterns are checked against both full file paths and just filenames,
so "*.log" will match "debug.log" even in subdirectories.`,
	},
}

func findHelpTopic(topic string) *HelpTopic {
	for i := range helpTopics {
		if helpTopics[i].Name == topic {
			return &helpTopics[i]
		}
		for _, alias := range helpTopics[i].Aliases {
			if alias == topic {
				return &helpTopics[i]
			}
		}
	}
	return nil
}

func showTopicHelp(topic string) {
	helpTopic := findHelpTopic(topic)
	if helpTopic != nil {
		fmt.Println(helpTopic.Content)
		return
	}

	fmt.Printf("Unknown help topic: %s\n", topic)
	showAvailableTopics()
}

func showAvailableTopics() {
	fmt.Println("Available topics:")
	for _, topic := range helpTopics {
		fmt.Printf("  %-12s %s\n", topic.Name, topic.Description)
	}
}
