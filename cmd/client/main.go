package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	serverPath := flag.String("server", "", "path to MCP server executable")
	maxResults := flag.Int("max-results", 10, "maximum number of meetings to return")
	daysAhead := flag.Int("days-ahead", 7, "how many days ahead to search")
	flag.Parse()

	ctx := context.Background()

	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v1.0.0"}, nil)

	transport := &mcp.CommandTransport{Command: serverCommand(*serverPath)}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	params := &mcp.CallToolParams{
		Name: "list_meetings",
		Arguments: map[string]any{
			"max_results": *maxResults,
			"days_ahead":  *daysAhead,
		},
	}
	res, err := session.CallTool(ctx, params)
	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}
	if res.IsError {
		for _, c := range res.Content {
			log.Print(c.(*mcp.TextContent).Text)
		}
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res.StructuredContent); err != nil {
		log.Fatalf("encode response: %v", err)
	}
}

func serverCommand(path string) *exec.Cmd {
	if path != "" {
		return exec.Command(path)
	}
	if path := os.Getenv("MCP_SERVER"); path != "" {
		return exec.Command(path)
	}
	if exe, err := os.Executable(); err == nil {
		sibling := filepath.Join(filepath.Dir(exe), "server")
		if _, err := os.Stat(sibling); err == nil {
			return exec.Command(sibling)
		}
	}
	if path, err := exec.LookPath("mcp-server"); err == nil {
		return exec.Command(path)
	}
	if _, err := os.Stat("go.mod"); err == nil {
		return exec.Command("go", "run", "./cmd/server")
	}

	log.Fatal("server executable not found: use -server, set MCP_SERVER, install mcp-server to PATH, or run from module root")
	return nil
}
