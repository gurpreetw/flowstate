<p align="center">
  <img src="logo.svg" alt="Flowstate Logo" width="800">
</p>

# Flowstate

Flowstate is a powerful, interactive CLI workflow automation tool written in Go.
It allows you to define workflows in YAML and execute them with a rich terminal user interface (TUI).

## Features

- **YAML-based Configuration**: Define your workflows, nodes, and connections in a simple YAML file.
- **Interactive TUI**: Visual feedback on workflow execution using Bubbletea.
- **Extensible Architecture**: Easy to add new node types (currently supports `log`, `http`, `exec`).
- **Graph Execution**: Executes nodes based on dependencies defined in `connections`.

## Installation

```bash
git clone https://github.com/gurpreet/flowstate.git
cd flowstate
go mod tidy
go build -o flowstate cmd/flowstate/main.go
```

## Usage

Run a workflow:

```bash
./flowstate run examples/workflow.yaml
```

## Configuration (workflow.yaml)

```yaml
name: "My Workflow"
trigger: manual
nodes:
  - id: "node1"
    type: "log"
    params:
      message: "Hello World"
      
  - id: "node2"
    type: "http"
    params:
      method: "GET"
      url: "https://api.example.com"

  - id: "node3"
    type: "exec"
    params:
      command: "ls"
      args: ["-la"]

connections:
  - from: "node1"
    to: "node2"
  - from: "node2"
    to: "node3"
```

## Node Types

- `log`: detailed logging. Params: `message`.
- `http`: Make HTTP requests. Params: `method`, `url`.
- `exec`: Run shell commands. Params: `command`, `args` (list).

## License

MIT
