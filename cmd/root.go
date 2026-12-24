package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/ogdakke/symbolista/internal/counter"
	"github.com/ogdakke/symbolista/internal/logger"
	"github.com/ogdakke/symbolista/internal/output"
	"github.com/ogdakke/symbolista/internal/tui"
	"github.com/spf13/cobra"
)

const Version = "v0.2.2"

var (
	outputFormat    string
	showPercentages bool
	verboseCount    int
	workerCount     int
	includeDotfiles bool
	asciiOnly       bool
	useTUI          bool
	showVersion     bool
	includeMetadata bool
	jsonFile        string
	topNSeq         int
	countSequences  bool
	ignoreGlob      []string
)

var rootCmd = &cobra.Command{
	Use:   "symbolista [directory]",
	Short: "Count symbols and characters in a codebase",
	Long: `Symbolista recursively counts symbols and characters in a codebase,
respecting gitignore rules and outputting the most used characters with counts and percentages.

Use 'symbolista help [topic]' for detailed help on specific features.`,
	Args: cobra.ArbitraryArgs,
	Run: func(cmd *cobra.Command, args []string) {
		// Handle help command
		if len(args) == 1 && args[0] == "help" {
			cmd.Help()
			fmt.Println()
			showAvailableTopics()
			fmt.Println("\nUse 'symbolista help [topic]' for detailed information.")
			return
		}

		// Handle help with topic
		if len(args) >= 2 && args[0] == "help" {
			showTopicHelp(args[1])
			return
		}

		// Check for invalid arguments
		if len(args) > 1 && args[0] != "help" {
			fmt.Printf("Error: too many arguments. Expected at most 1 directory argument or 'help [topic]'\n")
			os.Exit(1)
		}

		if showVersion {
			fmt.Println(Version)
			return
		}

		if jsonFile != "" && !useTUI {
			fmt.Println("Error: --from-json flag requires --tui flag")
			os.Exit(1)
		}

		if jsonFile == "" && len(args) == 0 {
			cmd.Help()
			return
		}
		if showVersion {
			fmt.Println(Version)
			return
		}

		if jsonFile == "" && len(args) == 0 {
			cmd.Help()
			return
		}

		startTime := time.Now()
		logger.SetVerbosity(verboseCount)

		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}

		if useTUI {
			if jsonFile != "" {
				logger.Info("Starting TUI mode from JSON file", "file", jsonFile)
				err := tui.RunTUIFromJSON(jsonFile)
				if err != nil {
					fmt.Printf("TUI error: %v\n", err)
					os.Exit(1)
				}
				return
			}
			logger.Info("Starting TUI mode", "directory", dir, "verbosity", verboseCount, "workers", workerCount, "includeDotfiles", includeDotfiles, "asciiOnly", asciiOnly, "topNSeq", topNSeq)
			err := tui.RunTUI(dir, showPercentages, workerCount, includeDotfiles, asciiOnly, topNSeq, countSequences, ignoreGlob)
			if err != nil {
				fmt.Printf("TUI error: %v\n", err)
				os.Exit(1)
			}
			return
		}

		logger.Info("Starting symbol analysis", "directory", dir, "format", outputFormat, "verbosity", verboseCount, "workers", workerCount, "includeDotfiles", includeDotfiles, "asciiOnly", asciiOnly, "topNSeq", topNSeq)

		outputter := output.NewOutputter()

		counter.CountSymbolsConcurrent(
			outputter,
			dir,
			outputFormat,
			showPercentages,
			workerCount,
			includeDotfiles,
			asciiOnly,
			includeMetadata,
			topNSeq,
			countSequences,
			ignoreGlob,
		)

		totalExecutionTime := time.Since(startTime)
		if verboseCount > 0 {
			logger.Info("Total execution time", "duration", totalExecutionTime)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVarP(&showVersion, "version", "v", false, "Show version and exit")
	rootCmd.Flags().StringVarP(&outputFormat, "format", "f", "table", "Output format (table, json, csv)")
	rootCmd.Flags().BoolVarP(&showPercentages, "percentages", "p", true, "Show percentages in output")
	rootCmd.Flags().CountVarP(&verboseCount, "verbose", "V", "Increase verbosity (-V info, -VV debug, -VVV trace)")
	rootCmd.Flags().IntVarP(&workerCount, "workers", "w", 0, "Number of worker goroutines (0 = auto-detect based on CPU cores)")
	rootCmd.Flags().BoolVar(&includeDotfiles, "include-dotfiles", false, "Include dotfiles in analysis (default false)")
	rootCmd.Flags().BoolVar(&asciiOnly, "ascii-only", true, "Count only ASCII characters. Use --ascii-only=false to include all Unicode characters")
	rootCmd.Flags().BoolVar(&useTUI, "tui", false, "Launch interactive TUI interface")
	rootCmd.Flags().BoolVarP(&includeMetadata, "metadata", "m", true, "Include metadata in JSON output (directory, file counts, timing info)")
	rootCmd.Flags().StringVarP(&jsonFile, "open", "o", "", "Load data from JSON file and launch TUI (requires --tui flag)")
	rootCmd.Flags().IntVarP(&topNSeq, "top-n-seq", "N", 100, "Maximum number of sequences to display")
	rootCmd.Flags().BoolVarP(&countSequences, "count-sequences", "c", true, "Count sequences")
	rootCmd.Flags().StringSliceVarP(&ignoreGlob, "ignore-glob", "i", []string{}, "Additional patterns to ignore (use 'symbolista help ignore-glob' for examples)")
}
