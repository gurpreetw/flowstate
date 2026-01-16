package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gurpreet/flowstate/internal/tui"
	"github.com/spf13/cobra"
)

const defaultWorkflow = `name: "My First Workflow"
trigger: manual
nodes:
  - id: "hello"
    type: "log"
    params:
      message: "Welcome to Flowstate!"

connections: []
`

var rootCmd = &cobra.Command{
	Use:   "flowstate",
	Short: "A CLI workflow automation tool",
	Long:  `Flowstate is a CLI tool for defining and running task workflows defined in YAML.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Check if flowstate.yaml exists in current directory
		if _, err := os.Stat("flowstate.yaml"); err == nil {
			// File exists, run it
			runWorkflow("flowstate.yaml")
		} else {
			// File does not exist, ask user to create it
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("flowstate.yaml not found. Do you want to initialize it? (y/n): ")
			response, _ := reader.ReadString('\n')
			response = strings.TrimSpace(strings.ToLower(response))

			if response == "y" || response == "yes" {
				err := os.WriteFile("flowstate.yaml", []byte(defaultWorkflow), 0644)
				if err != nil {
					fmt.Printf("Error creating flowstate.yaml: %v\n", err)
					os.Exit(1)
				}
				fmt.Println("Created flowstate.yaml")
				fmt.Println("Run 'flowstate' again to execute it, or 'flowstate run <file>' for other files.")
			} else {
				fmt.Println("Aborted.")
			}
		}
	},
}

var runCmd = &cobra.Command{
	Use:   "run [workflow_file]",
	Short: "Run a workflow defined in a YAML file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runWorkflow(args[0])
	},
}

func runWorkflow(filename string) {
	model, err := tui.InitialModel(filename)
	if err != nil {
		fmt.Printf("Error loading workflow: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(model)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func main() {
	rootCmd.AddCommand(runCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
