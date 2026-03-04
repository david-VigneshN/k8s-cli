package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	ctx := context.Background()
	clientset, err := buildClientset()
	if err != nil {
		exitWithError(err)
	}

	runInteractiveMenu(ctx, clientset)
}

func runInteractiveMenu(ctx context.Context, clientset *kubernetes.Clientset) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== k8s-cli production debugging ===")
		fmt.Println("1) List pods that are not Running")
		fmt.Println("2) Show Warning events in namespaces with non-running pods")
		fmt.Println("3) Show events for a specific namespace")
		fmt.Println("4) Exit")
		fmt.Print("Choose an option [1-4]: ")

		choice, err := reader.ReadString('\n')
		if err != nil {
			exitWithError(fmt.Errorf("read input: %w", err))
		}

		switch strings.TrimSpace(choice) {
		case "1":
			nonRunningPods, err := getNonRunningPods(ctx, clientset)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			printNonRunningPods(nonRunningPods)
		case "2":
			nonRunningPods, err := getNonRunningPods(ctx, clientset)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			if len(nonRunningPods) == 0 {
				fmt.Println("No non-running pods found. Nothing to inspect.")
				continue
			}
			printNonRunningPods(nonRunningPods)
			if err := printWarningEventsForNamespaces(ctx, clientset, namespacesFromPods(nonRunningPods)); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "3":
			fmt.Print("Enter namespace: ")
			ns, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			namespace := strings.TrimSpace(ns)
			if namespace == "" {
				fmt.Println("Namespace cannot be empty.")
				continue
			}
			if err := printEventsForNamespace(ctx, clientset, namespace, false); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "4":
			fmt.Println("Bye.")
			return
		default:
			fmt.Println("Invalid option. Please choose 1, 2, 3, or 4.")
		}
	}
}

func buildClientset() (*kubernetes.Clientset, error) {
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		kubeconfig = filepath.Join(homeDir(), ".kube", "config")
	}

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("build kubeconfig from %q: %w", kubeconfig, err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("create kubernetes client: %w", err)
	}

	return clientset, nil
}

func getNonRunningPods(ctx context.Context, clientset *kubernetes.Clientset) ([]corev1.Pod, error) {
	pods, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list pods: %w", err)
	}

	nonRunningPods := make([]corev1.Pod, 0)
	for _, pod := range pods.Items {
		if pod.Status.Phase != corev1.PodRunning {
			nonRunningPods = append(nonRunningPods, pod)
		}
	}

	sort.Slice(nonRunningPods, func(i, j int) bool {
		if nonRunningPods[i].Namespace == nonRunningPods[j].Namespace {
			return nonRunningPods[i].Name < nonRunningPods[j].Name
		}
		return nonRunningPods[i].Namespace < nonRunningPods[j].Namespace
	})

	return nonRunningPods, nil
}

func printNonRunningPods(nonRunningPods []corev1.Pod) {
	if len(nonRunningPods) == 0 {
		fmt.Println("No non-running pods found.")
		return
	}

	fmt.Printf("\nFound %d non-running pod(s):\n", len(nonRunningPods))
	fmt.Printf("%-20s %-40s %-12s %-25s\n", "NAMESPACE", "POD", "PHASE", "ISSUE")
	for _, pod := range nonRunningPods {
		fmt.Printf("%-20s %-40s %-12s %-25s\n", pod.Namespace, pod.Name, string(pod.Status.Phase), podIssueSummary(pod))
	}
}

func podIssueSummary(pod corev1.Pod) string {
	for _, status := range pod.Status.ContainerStatuses {
		if status.State.Waiting != nil && status.State.Waiting.Reason != "" {
			return status.State.Waiting.Reason
		}
		if status.State.Terminated != nil && status.State.Terminated.Reason != "" {
			return status.State.Terminated.Reason
		}
	}
	if pod.Status.Reason != "" {
		return pod.Status.Reason
	}
	return "n/a"
}

func namespacesFromPods(pods []corev1.Pod) []string {
	nsSet := make(map[string]struct{})
	for _, pod := range pods {
		nsSet[pod.Namespace] = struct{}{}
	}

	namespaces := make([]string, 0, len(nsSet))
	for namespace := range nsSet {
		namespaces = append(namespaces, namespace)
	}
	sort.Strings(namespaces)
	return namespaces
}

func printWarningEventsForNamespaces(ctx context.Context, clientset *kubernetes.Clientset, namespaces []string) error {
	for _, namespace := range namespaces {
		fmt.Printf("\n--- Namespace: %s (Warning events) ---\n", namespace)
		if err := printEventsForNamespace(ctx, clientset, namespace, true); err != nil {
			return err
		}
	}
	return nil
}

func printEventsForNamespace(ctx context.Context, clientset *kubernetes.Clientset, namespace string, warningOnly bool) error {
	listOptions := metav1.ListOptions{}
	if warningOnly {
		listOptions.FieldSelector = "type=Warning"
	}

	events, err := clientset.CoreV1().Events(namespace).List(ctx, listOptions)
	if err != nil {
		return fmt.Errorf("list events for namespace %q: %w", namespace, err)
	}

	if len(events.Items) == 0 {
		if warningOnly {
			fmt.Println("No warning events found.")
		} else {
			fmt.Println("No events found.")
		}
		return nil
	}

	sort.Slice(events.Items, func(i, j int) bool {
		return eventTimestamp(events.Items[i]).After(eventTimestamp(events.Items[j]))
	})

	fmt.Printf("%-20s %-8s %-24s %-20s %-30s %s\n", "TIME", "TYPE", "OBJECT", "REASON", "SOURCE", "MESSAGE")
	for _, event := range events.Items {
		t := eventTimestamp(event)
		obj := fmt.Sprintf("%s/%s", event.InvolvedObject.Kind, event.InvolvedObject.Name)
		source := event.Source.Component
		if source == "" {
			source = "n/a"
		}
		fmt.Printf("%-20s %-8s %-24s %-20s %-30s %s\n",
			t.Format("2006-01-02 15:04:05"),
			event.Type,
			truncate(obj, 24),
			truncate(event.Reason, 20),
			truncate(source, 30),
			event.Message,
		)
	}

	return nil
}

func eventTimestamp(event corev1.Event) time.Time {
	if !event.LastTimestamp.IsZero() {
		return event.LastTimestamp.Time
	}
	if !event.EventTime.IsZero() {
		return event.EventTime.Time
	}
	if !event.FirstTimestamp.IsZero() {
		return event.FirstTimestamp.Time
	}
	return time.Time{}
}

func truncate(value string, maxLen int) string {
	if len(value) <= maxLen {
		return value
	}
	if maxLen <= 3 {
		return value[:maxLen]
	}
	return value[:maxLen-3] + "..."
}

func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		exitWithError(fmt.Errorf("resolve user home: %w", err))
	}
	return home
}
