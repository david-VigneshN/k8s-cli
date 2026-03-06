# k8s-cli

An interactive Go CLI for production Kubernetes debugging. It connects to your cluster using local kubeconfig and helps inspect non-running pods and related events.

## Features

- Interactive menu-driven workflow
- Lists pods across all namespaces that are not in `Running` phase
- Shows warning events for namespaces that contain non-running pods
- Shows all events for a namespace you choose
- Uses `client-go` with kubeconfig from `KUBECONFIG` or fallback `~/.kube/config`

## Menu Options

When you run the CLI, you get:

```text
=== k8s-cli production debugging ===
1) List pods that are not Running
2) Show Warning events in namespaces with non-running pods
3) Show events for a specific namespace
4) Exit
```

## Prerequisites

- Go 1.25+
- Access to a Kubernetes cluster
- A valid kubeconfig, provided by:
	- `KUBECONFIG` (if set), or
	- `~/.kube/config`

## Run

From the project root:

```bash
go run .
```

## Build

```bash
go build -o k8s-cli .
```

## Example Output

Non-running pod summary:

```text
Found 2 non-running pod(s):
NAMESPACE            POD                                      PHASE        ISSUE
payments             worker-6b5f7b88f8-abc12                 Pending      Unschedulable
orders               api-7c9f4d6f5f-xyz34                    Failed       Error
```

Events view:

```text
TIME                 TYPE     OBJECT                   REASON               SOURCE                         MESSAGE
2026-03-06 11:04:22  Warning  Pod/worker-6b5f7b88...   FailedScheduling     default-scheduler              0/3 nodes are available...
```

## Project Structure

```text
k8s-cli/
├── go.mod
├── go.sum
├── main.go
└── README.md
```
