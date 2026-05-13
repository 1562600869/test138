package main

import (
	"go/ast"
	"testing"
)

func TestParseCommentLine_Route(t *testing.T) {
	ep := &APIEndpoint{}
	parseCommentLine("@route GET /users/:id", ep)
	
	if ep.Method != "GET" {
		t.Errorf("Expected method GET, got %s", ep.Method)
	}
	if ep.Path != "/users/:id" {
		t.Errorf("Expected path /users/:id, got %s", ep.Path)
	}
}

func TestParseCommentLine_Summary(t *testing.T) {
	ep := &APIEndpoint{}
	parseCommentLine("@summary 获取用户详情", ep)
	
	if ep.Summary != "获取用户详情" {
		t.Errorf("Expected summary '获取用户详情', got '%s'", ep.Summary)
	}
}

func TestParseCommentLine_Group(t *testing.T) {
	ep := &APIEndpoint{}
	parseCommentLine("@group 用户管理", ep)
	
	if ep.Group != "用户管理" {
		t.Errorf("Expected group '用户管理', got '%s'", ep.Group)
	}
}

func TestParseCommentLine_Param(t *testing.T) {
	ep := &APIEndpoint{}
	parseCommentLine("@param id path string true '用户ID'", ep)
	
	if len(ep.Params) != 1 {
		t.Fatalf("Expected 1 param, got %d", len(ep.Params))
	}
	
	param := ep.Params[0]
	if param.Name != "id" {
		t.Errorf("Expected param name 'id', got '%s'", param.Name)
	}
	if param.In != "path" {
		t.Errorf("Expected param in 'path', got '%s'", param.In)
	}
	if param.Type != "string" {
		t.Errorf("Expected param type 'string', got '%s'", param.Type)
	}
	if !param.Required {
		t.Error("Expected param required true, got false")
	}
	if param.Desc != "用户ID" {
		t.Errorf("Expected param desc '用户ID', got '%s'", param.Desc)
	}
}

func TestParseCommentLine_Body(t *testing.T) {
	ep := &APIEndpoint{}
	parseCommentLine("@body {name: string, age: int}", ep)
	
	if ep.Body != "{name: string, age: int}" {
		t.Errorf("Expected body schema, got '%s'", ep.Body)
	}
}

func TestParseCommentLine_Response(t *testing.T) {
	ep := &APIEndpoint{}
	parseCommentLine("@response 200 {id: string, name: string}", ep)
	
	if len(ep.Response) != 1 {
		t.Fatalf("Expected 1 response, got %d", len(ep.Response))
	}
	
	resp := ep.Response[0]
	if resp.Code != "200" {
		t.Errorf("Expected response code 200, got %s", resp.Code)
	}
	if resp.Schema != "{id: string, name: string}" {
		t.Errorf("Expected response schema, got '%s'", resp.Schema)
	}
}

func TestParseComments_MultipleLines(t *testing.T) {
	comments := []*ast.Comment{
		{Text: "// @group 用户管理"},
		{Text: "// @route GET /users/:id"},
		{Text: "// @summary 获取用户详情"},
		{Text: "// @param id path string true '用户ID'"},
		{Text: "// @response 200 {id: string, name: string}"},
		{Text: "// @response 404 {error: string}"},
	}
	
	ep := parseComments(comments)
	
	if ep.Group != "用户管理" {
		t.Errorf("Expected group '用户管理', got '%s'", ep.Group)
	}
	if ep.Method != "GET" {
		t.Errorf("Expected method GET, got %s", ep.Method)
	}
	if ep.Summary != "获取用户详情" {
		t.Errorf("Expected summary '获取用户详情', got '%s'", ep.Summary)
	}
	if len(ep.Params) != 1 {
		t.Errorf("Expected 1 param, got %d", len(ep.Params))
	}
	if len(ep.Response) != 2 {
		t.Errorf("Expected 2 responses, got %d", len(ep.Response))
	}
}

func TestParseCommentLine_ParamWithoutQuotes(t *testing.T) {
	ep := &APIEndpoint{}
	parseCommentLine("@param page query int false 页码", ep)
	
	if len(ep.Params) != 1 {
		t.Fatalf("Expected 1 param, got %d", len(ep.Params))
	}
	
	param := ep.Params[0]
	if param.Name != "page" {
		t.Errorf("Expected param name 'page', got '%s'", param.Name)
	}
	if param.Desc != "页码" {
		t.Errorf("Expected param desc '页码', got '%s'", param.Desc)
	}
}
