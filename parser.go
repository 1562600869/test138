package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type APIParam struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Desc     string `json:"description"`
}

type APIResponse struct {
	Code   string `json:"code"`
	Schema string `json:"schema"`
}

type APIEndpoint struct {
	Method   string       `json:"method"`
	Path     string       `json:"path"`
	Summary  string       `json:"summary"`
	Group    string       `json:"group"`
	Params   []APIParam   `json:"params"`
	Body     string       `json:"body"`
	Response []APIResponse `json:"responses"`
}

type APIDocumentation struct {
	Title   string                 `json:"title"`
	Version string                 `json:"version"`
	Groups  map[string][]APIEndpoint `json:"groups"`
}

func parseDirectory(dir string) (*APIDocumentation, error) {
	docs := &APIDocumentation{
		Title:   "API Documentation",
		Version: "1.0.0",
		Groups:  make(map[string][]APIEndpoint),
	}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			endpoints, err := parseFile(path)
			if err != nil {
				return err
			}
			for _, ep := range endpoints {
				group := ep.Group
				if group == "" {
					group = "default"
				}
				docs.Groups[group] = append(docs.Groups[group], ep)
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return docs, nil
}

func parseFile(filename string) ([]APIEndpoint, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var endpoints []APIEndpoint

	for _, decl := range node.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if fn.Doc != nil {
				ep := parseComments(fn.Doc.List)
				if ep != nil && ep.Method != "" && ep.Path != "" {
					endpoints = append(endpoints, *ep)
				}
			}
		}
	}

	return endpoints, nil
}

func parseComments(comments []*ast.Comment) *APIEndpoint {
	ep := &APIEndpoint{}
	for _, comment := range comments {
		text := strings.TrimPrefix(comment.Text, "//")
		text = strings.TrimSpace(text)
		parseCommentLine(text, ep)
	}
	return ep
}

func parseCommentLine(line string, ep *APIEndpoint) {
	routeRegex := regexp.MustCompile(`@route\s+(\w+)\s+(.+)`)
	summaryRegex := regexp.MustCompile(`@summary\s+(.+)`)
	groupRegex := regexp.MustCompile(`@group\s+(.+)`)
	bodyRegex := regexp.MustCompile(`@body\s+(.+)`)
	responseRegex := regexp.MustCompile(`@response\s+(\d+)\s+(.+)`)

	if matches := routeRegex.FindStringSubmatch(line); len(matches) == 3 {
		ep.Method = strings.ToUpper(matches[1])
		ep.Path = matches[2]
	} else if matches := summaryRegex.FindStringSubmatch(line); len(matches) == 2 {
		ep.Summary = matches[1]
	} else if matches := groupRegex.FindStringSubmatch(line); len(matches) == 2 {
		ep.Group = matches[1]
	} else if strings.HasPrefix(line, "@param ") {
		paramLine := strings.TrimPrefix(line, "@param ")
		parts := strings.Fields(paramLine)
		if len(parts) >= 4 {
			desc := strings.Join(parts[4:], " ")
			desc = strings.Trim(desc, "'\"")
			param := APIParam{
				Name:     parts[0],
				In:       parts[1],
				Type:     parts[2],
				Required: strings.ToLower(parts[3]) == "true",
				Desc:     desc,
			}
			ep.Params = append(ep.Params, param)
		}
	} else if matches := bodyRegex.FindStringSubmatch(line); len(matches) == 2 {
		ep.Body = matches[1]
	} else if matches := responseRegex.FindStringSubmatch(line); len(matches) == 3 {
		resp := APIResponse{
			Code:   matches[1],
			Schema: matches[2],
		}
		ep.Response = append(ep.Response, resp)
	}
}
