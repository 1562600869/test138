package main

import (
	"encoding/json"
	"html/template"
	"os"
	"path/filepath"
)

func generateJSON(docs *APIDocumentation, outDir string) error {
	data, err := json.MarshalIndent(docs, "", "  ")
	if err != nil {
		return err
	}

	filename := filepath.Join(outDir, "api.json")
	return os.WriteFile(filename, data, 0644)
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}} - API Documentation</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f7fa; color: #333; line-height: 1.6; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 40px 0; text-align: center; border-radius: 10px; margin-bottom: 30px; }
        header h1 { font-size: 2.5em; margin-bottom: 10px; }
        header .version { font-size: 1.2em; opacity: 0.9; }
        .group { background: white; border-radius: 10px; margin-bottom: 20px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); overflow: hidden; }
        .group-header { background: #4a5568; color: white; padding: 15px 20px; font-size: 1.3em; font-weight: 600; cursor: pointer; }
        .group-content { padding: 20px; }
        .endpoint { border: 1px solid #e2e8f0; border-radius: 8px; margin-bottom: 15px; overflow: hidden; }
        .endpoint-header { padding: 12px 15px; display: flex; align-items: center; gap: 12px; cursor: pointer; }
        .method { padding: 4px 12px; border-radius: 4px; font-weight: bold; font-size: 0.85em; text-transform: uppercase; }
        .method-GET { background: #68d391; color: #22543d; }
        .method-POST { background: #f6ad55; color: #744210; }
        .method-PUT { background: #63b3ed; color: #2a4365; }
        .method-DELETE { background: #fc8181; color: #742a2a; }
        .method-PATCH { background: #b794f4; color: #44337a; }
        .path { font-family: 'Monaco', 'Menlo', monospace; font-size: 1em; }
        .summary { color: #718096; margin-left: auto; }
        .endpoint-content { padding: 15px; border-top: 1px solid #e2e8f0; background: #f7fafc; }
        .section { margin-bottom: 15px; }
        .section-title { font-weight: 600; color: #2d3748; margin-bottom: 8px; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 8px 12px; text-align: left; border: 1px solid #e2e8f0; }
        th { background: #edf2f7; font-weight: 600; }
        code { background: #2d3748; color: #e2e8f0; padding: 10px 15px; border-radius: 6px; display: block; font-family: 'Monaco', 'Menlo', monospace; font-size: 0.9em; overflow-x: auto; }
        .hidden { display: none; }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>{{.Title}}</h1>
            <div class="version">Version {{.Version}}</div>
        </header>

        {{range $groupName, $endpoints := .Groups}}
        <div class="group" data-open="false">
            <div class="group-header" onclick="toggleGroup(this)">
                {{$groupName}} ({{len $endpoints}})
            </div>
            <div class="group-content hidden">
                {{range $endpoints}}
                <div class="endpoint" data-open="false">
                    <div class="endpoint-header" onclick="toggleEndpoint(this)">
                        <span class="method method-{{.Method}}">{{.Method}}</span>
                        <span class="path">{{.Path}}</span>
                        <span class="summary">{{.Summary}}</span>
                    </div>
                    <div class="endpoint-content hidden">
                        {{if .Params}}
                        <div class="section">
                            <div class="section-title">Parameters</div>
                            <table>
                                <tr>
                                    <th>Name</th>
                                    <th>In</th>
                                    <th>Type</th>
                                    <th>Required</th>
                                    <th>Description</th>
                                </tr>
                                {{range .Params}}
                                <tr>
                                    <td>{{.Name}}</td>
                                    <td>{{.In}}</td>
                                    <td>{{.Type}}</td>
                                    <td>{{if .Required}}Yes{{else}}No{{end}}</td>
                                    <td>{{.Desc}}</td>
                                </tr>
                                {{end}}
                            </table>
                        </div>
                        {{end}}

                        {{if .Body}}
                        <div class="section">
                            <div class="section-title">Request Body</div>
                            <code>{{.Body}}</code>
                        </div>
                        {{end}}

                        {{if .Response}}
                        <div class="section">
                            <div class="section-title">Responses</div>
                            {{range .Response}}
                            <div style="margin-bottom: 8px;">
                                <strong>{{.Code}}</strong>
                                <code>{{.Schema}}</code>
                            </div>
                            {{end}}
                        </div>
                        {{end}}
                    </div>
                </div>
                {{end}}
            </div>
        </div>
        {{end}}
    </div>

    <script>
        function toggleGroup(header) {
            const group = header.parentElement;
            const content = header.nextElementSibling;
            const isOpen = group.getAttribute('data-open') === 'true';
            group.setAttribute('data-open', (!isOpen).toString());
            content.classList.toggle('hidden');
        }

        function toggleEndpoint(header) {
            const endpoint = header.parentElement;
            const content = header.nextElementSibling;
            const isOpen = endpoint.getAttribute('data-open') === 'true';
            endpoint.setAttribute('data-open', (!isOpen).toString());
            content.classList.toggle('hidden');
        }
    </script>
</body>
</html>
`

func generateHTML(docs *APIDocumentation, outDir string) error {
	tmpl, err := template.New("api").Parse(htmlTemplate)
	if err != nil {
		return err
	}

	filename := filepath.Join(outDir, "index.html")
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return tmpl.Execute(file, docs)
}
