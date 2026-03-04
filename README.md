# k8s-cli

A simple Go CLI that connects to your Kubernetes cluster using your local kubeconfig and lists all pods across namespaces.

## Features

- Uses `client-go` to connect to Kubernetes
- Reads kubeconfig from `~/.kube/config`
- Lists all pods in the cluster with namespace and pod name

## Prerequisites

- Go 1.25+
- Access to a Kubernetes cluster
- Valid kubeconfig at `~/.kube/config`

## Run

From the project root:

```bash
go run .
```

Example output:

```text
Found 12 pods
default my-app-7d9f7b8c5d-abcde
kube-system coredns-7f89b7bc75-xyz12
```

## Build

```bash
go build -o k8s-cli .
```

## Current Project Structure

```text
k8s-cli/
├── go.mod
├── go.sum
└── main.go
```

This is a proper minimal structure for a small single-command Go CLI.

## Suggested Next Structure (When the CLI Grows)

```text
k8s-cli/
├── cmd/
│   └── k8s-cli/
│       └── main.go
├── internal/
│   └── kubernetes/
├── pkg/
├── go.mod
└── README.md
```

You can keep the current layout until you add more commands or reusable packages.
