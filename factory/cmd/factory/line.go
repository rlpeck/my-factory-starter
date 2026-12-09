package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"go.awalterschulze.org/gographviz"
)

type edge struct {
	to, field string
	negative  bool
}

type assemblyLine struct {
	edges   map[string][]edge
	nodes   []string
	planner string
}

func dotString(value string) string {
	if unquoted, err := strconv.Unquote(value); err == nil {
		return unquoted
	}
	return value
}

func readLine(dir string) (assemblyLine, error) {
	line := assemblyLine{edges: map[string][]edge{}}
	data, err := os.ReadFile(filepath.Join(dir, "assembly-line.dot"))
	if err != nil {
		return line, err
	}
	graph, err := gographviz.Read(data)
	if err != nil {
		return line, fmt.Errorf("invalid assembly line: %w", err)
	}
	if !graph.Directed {
		return line, fmt.Errorf("assembly line must be a directed graph")
	}
	for _, node := range graph.Nodes.Nodes {
		name := dotString(node.Name)
		line.nodes = append(line.nodes, name)
		if name != "start" && name != "finish" {
			if _, err := os.Stat(filepath.Join(dir, "machines", name, "AGENTS.md")); err != nil {
				return line, fmt.Errorf("no machine called %q: %w", name, err)
			}
		}
	}
	sort.Strings(line.nodes)
	for _, item := range graph.Edges.Edges {
		from, to := dotString(item.Src), dotString(item.Dst)
		label := strings.TrimSpace(dotString(string(item.Attrs["label"])))
		field, negative := strings.CutPrefix(label, "not ")
		line.edges[from] = append(line.edges[from], edge{to: to, field: strings.TrimSpace(field), negative: negative})
		if to == "finish" {
			if from == "start" || (line.planner != "" && line.planner != from) {
				return line, fmt.Errorf("only the planner may route to finish")
			}
			line.planner = from
		}
	}
	if len(line.edges["start"]) != 1 || line.edges["start"][0].field != "" {
		return line, fmt.Errorf("start must have one unlabelled edge")
	}
	if len(line.edges["finish"]) != 0 || line.planner == "" {
		return line, fmt.Errorf("assembly line needs a finish reached only from its planner")
	}
	for _, node := range line.nodes {
		branches, _ := line.fanOut(node)
		if len(branches) == 0 {
			continue
		}
		meeting := ""
		for _, branch := range branches {
			edges := line.edges[branch]
			if len(edges) != 1 || edges[0].field != "" || edges[0].to == node || edges[0].to == branch || edges[0].to == "start" || edges[0].to == "finish" {
				return line, fmt.Errorf("branches from %s do not meet", node)
			}
			if meeting != "" && edges[0].to != meeting {
				return line, fmt.Errorf("branches from %s do not meet", node)
			}
			meeting = edges[0].to
		}
	}
	var unreachable []error
	for _, node := range line.nodes {
		seen := map[string]bool{}
		var reachesFinish func(string) bool
		reachesFinish = func(name string) bool {
			if name == "finish" {
				return true
			}
			if seen[name] {
				return false
			}
			seen[name] = true
			for _, edge := range line.edges[name] {
				if reachesFinish(edge.to) {
					return true
				}
			}
			return false
		}
		if !reachesFinish(node) {
			unreachable = append(unreachable, fmt.Errorf("finish cannot be reached from %s", node))
		}
	}
	return line, errors.Join(unreachable...)
}

func (line assemblyLine) fields(name string) []string {
	fields := []string{}
	for _, edge := range line.edges[name] {
		if edge.field != "" && !contains(fields, edge.field) {
			fields = append(fields, edge.field)
		}
	}
	return fields
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func (line assemblyLine) next(name string, result map[string]json.RawMessage) (string, error) {
	for _, field := range line.fields(name) {
		value, ok := result[field]
		if !ok {
			return "", fmt.Errorf("result of %s has no field %q", name, field)
		}
		if string(value) != "true" && string(value) != "false" {
			return "", fmt.Errorf("result of %s field %q must be a boolean", name, field)
		}
	}
	var next string
	for _, edge := range line.edges[name] {
		if edge.field == "" || (string(result[edge.field]) == "true") != edge.negative {
			if next != "" {
				return "", fmt.Errorf("result of %s matches multiple edges", name)
			}
			next = edge.to
		}
	}
	if next == "" {
		return "", fmt.Errorf("result of %s matches no edge", name)
	}
	return next, nil
}

// Multiple unconditional edges are the graph's fan-out operation.
func (line assemblyLine) fanOut(name string) ([]string, string) {
	edges := line.edges[name]
	if len(edges) < 2 {
		return nil, ""
	}
	var branches []string
	for _, edge := range edges {
		if edge.field != "" {
			return nil, ""
		}
		branches = append(branches, edge.to)
	}
	if len(line.edges[branches[0]]) == 0 {
		return branches, ""
	}
	return branches, line.edges[branches[0]][0].to
}
