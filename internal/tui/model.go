package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gurpreet/flowstate/internal/config"
	"github.com/gurpreet/flowstate/internal/engine"
)

type NodeStatus int

const (
	StatusPending NodeStatus = iota
	StatusRunning
	StatusDone
	StatusError
)

type NodeState struct {
	Config config.Node
	Status NodeStatus
	Info   string
}

type Model struct {
	Workflow *config.Workflow
	Nodes    []*NodeState
	Engine   *engine.Engine
	Events   chan engine.Event
	Quitting bool
	Width    int
	Height   int
}

type EngineEventMsg engine.Event

func waitForEvent(c chan engine.Event) tea.Cmd {
	return func() tea.Msg {
		e, ok := <-c
		if !ok {
			return nil // Channel closed
		}
		return EngineEventMsg(e)
	}
}

func InitialModel(filename string) (*Model, error) {
	wf, err := config.LoadConfig(filename)
	if err != nil {
		return nil, err
	}

	eng := engine.NewEngine(wf)
	events := make(chan engine.Event)

	// Prepare UI state for nodes
	nodeStates := make([]*NodeState, len(wf.Nodes))
	for i, n := range wf.Nodes {
		nodeStates[i] = &NodeState{
			Config: n,
			Status: StatusPending,
		}
	}

	return &Model{
		Workflow: wf,
		Nodes:    nodeStates,
		Engine:   eng,
		Events:   events,
	}, nil
}

func (m *Model) Init() tea.Cmd {
	// Start engine in background
	go m.Engine.Run(m.Events)
	return waitForEvent(m.Events)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			m.Quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

	case EngineEventMsg:
		// Update node state based on event
		for _, ns := range m.Nodes {
			if ns.Config.ID == msg.NodeID {
				switch msg.Type {
				case engine.EventNodeStarted:
					ns.Status = StatusRunning
				case engine.EventNodeFinished:
					ns.Status = StatusDone
					if msg.Message != "" {
						ns.Info = msg.Message
					}
				case engine.EventNodeError:
					ns.Status = StatusError
					ns.Info = msg.Message
				}
			}
		}

		if msg.Type == engine.EventWorkflowDone {
			return m, tea.Quit
		}

		return m, waitForEvent(m.Events)
	}

	return m, nil
}

func (m *Model) View() string {
	if m.Quitting {
		return "Exiting...\n"
	}

	s := fmt.Sprintf("Workflow: %s\n\n", m.Workflow.Name)

	for _, ns := range m.Nodes {
		icon := " "
		color := lipgloss.Color("240") // grey

		switch ns.Status {
		case StatusPending:
			icon = "○"
			color = lipgloss.Color("240")
		case StatusRunning:
			icon = "●"
			color = lipgloss.Color("208") // orange
		case StatusDone:
			icon = "✔"
			color = lipgloss.Color("42") // green
		case StatusError:
			icon = "✖"
			color = lipgloss.Color("196") // red
		}

		style := lipgloss.NewStyle().Foreground(color)
		line := fmt.Sprintf("%s %s", style.Render(icon), ns.Config.ID)

		if ns.Info != "" {
			infoStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Italic(true)
			line += fmt.Sprintf("  %s", infoStyle.Render(ns.Info))
		}

		s += line + "\n"
	}

	s += "\nPress 'q' to quit.\n"
	return s
}
