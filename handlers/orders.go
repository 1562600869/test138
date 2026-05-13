package handlers

import "net/http"

// @group 订单管理
// @route GET /orders/:id
// @summary 获取订单详情
// @param id path string true '订单ID'
// @response 200 {id: string, userId: string, total: float}
// @response 404 {error: string}
func GetOrder(w http.ResponseWriter, r *http.Request) {
}

// @group 订单管理
// @route POST /orders
// @summary 创建订单
// @body {userId: string, items: [{productId: string, quantity: int}]}
// @response 201 {id: string}
// @response 400 {error: string}
func CreateOrder(w http.ResponseWriter, r *http.Request) {
}
