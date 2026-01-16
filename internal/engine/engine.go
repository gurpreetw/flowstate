package engine

import (
	"fmt"
	"net/http"
	"os/exec"
	"time"

	"github.com/gurpreet/flowstate/internal/config"
)

type EventType string

const (
	EventNodeStarted  EventType = "NODE_STARTED"
	EventNodeFinished EventType = "NODE_FINISHED"
	EventNodeError    EventType = "NODE_ERROR"
	EventWorkflowDone EventType = "WORKFLOW_DONE"
)

type Event struct {
	Type      EventType
	NodeID    string
	Message   string
	Timestamp time.Time
}

type Engine struct {
	workflow *config.Workflow
	nodes    map[string]config.Node
	edges    map[string][]string // from -> [to]
}

func NewEngine(wf *config.Workflow) *Engine {
	nodes := make(map[string]config.Node)
	edges := make(map[string][]string)

	for _, n := range wf.Nodes {
		nodes[n.ID] = n
	}

	for _, c := range wf.Connections {
		edges[c.From] = append(edges[c.From], c.To)
	}

	return &Engine{
		workflow: wf,
		nodes:    nodes,
		edges:    edges,
	}
}

func (e *Engine) Run(eventChan chan<- Event) {
	// Find start nodes (nodes not in 'To' of any connection, or just the first node for simplicity if no connections)
	// For this MVP, let's assume we start with the node defined first in YAML, or specifically look for one.
	// A better way is In-Degree calculation.

	inDegree := make(map[string]int)
	for id := range e.nodes {
		inDegree[id] = 0
	}
	for _, c := range e.workflow.Connections {
		inDegree[c.To]++
	}

	var queue []string
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	for len(queue) > 0 {
		currID := queue[0]
		queue = queue[1:]

		node, exists := e.nodes[currID]
		if !exists {
			continue
		}

		// Execute Node
		eventChan <- Event{Type: EventNodeStarted, NodeID: currID, Timestamp: time.Now()}
		err := e.executeNode(node, eventChan)
		if err != nil {
			eventChan <- Event{Type: EventNodeError, NodeID: currID, Message: err.Error(), Timestamp: time.Now()}
			return // Stop on error for now
		}
		eventChan <- Event{Type: EventNodeFinished, NodeID: currID, Timestamp: time.Now()}

		// Add neighbors
		for _, neighbor := range e.edges[currID] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	eventChan <- Event{Type: EventWorkflowDone, Timestamp: time.Now()}
	close(eventChan)
}

func (e *Engine) executeNode(node config.Node, eventChan chan<- Event) error {
	// simulate processing time
	time.Sleep(500 * time.Millisecond)

	switch node.Type {
	case "log":
		msg, _ := node.Params["message"].(string)
		eventChan <- Event{Type: EventNodeFinished, NodeID: node.ID, Message: fmt.Sprintf("Log: %s", msg), Timestamp: time.Now()}
		return nil
	case "http":
		url, _ := node.Params["url"].(string)
		method, _ := node.Params["method"].(string)
		if method == "" {
			method = "GET"
		}

		req, err := http.NewRequest(method, url, nil)
		if err != nil {
			return err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		eventChan <- Event{Type: EventNodeFinished, NodeID: node.ID, Message: fmt.Sprintf("HTTP %s %s -> %s", method, url, resp.Status), Timestamp: time.Now()}
		return nil
	case "exec":
		cmdStr, _ := node.Params["command"].(string)
		args, _ := node.Params["args"].([]interface{})

		var argStrings []string
		for _, arg := range args {
			argStrings = append(argStrings, fmt.Sprintf("%v", arg))
		}

		cmd := exec.Command(cmdStr, argStrings...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("command execution failed: %v, output: %s", err, string(out))
		}

		eventChan <- Event{Type: EventNodeFinished, NodeID: node.ID, Message: fmt.Sprintf("Exec: %s (Output len: %d)", cmdStr, len(out)), Timestamp: time.Now()}
		return nil
	default:
		return fmt.Errorf("unknown node type: %s", node.Type)
	}
}
