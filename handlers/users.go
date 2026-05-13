package handlers

import "net/http"

// @group 用户管理
// @route GET /users/:id
// @summary 获取用户详情
// @param id path string true '用户ID'
// @response 200 {id: string, name: string, age: int}
// @response 404 {error: string}
func GetUser(w http.ResponseWriter, r *http.Request) {
}

// @group 用户管理
// @route POST /users
// @summary 创建用户
// @body {name: string, age: int}
// @response 201 {id: string, name: string}
// @response 400 {error: string}
func CreateUser(w http.ResponseWriter, r *http.Request) {
}

// @group 用户管理
// @route GET /users
// @summary 获取用户列表
// @param page query int false 页码
// @param size query int false 每页数量
// @response 200 [{id: string, name: string}]
func ListUsers(w http.ResponseWriter, r *http.Request) {
}
