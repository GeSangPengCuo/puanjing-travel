package response

import (
    "encoding/json"
    "net/http"
)

type Body struct {
    Code int         `json:"code"`
    Msg  string      `json:"msg"`
    Data interface{} `json:"data,omitempty"`
}

// JSON 统一写出 JSON 响应
func JSON(w http.ResponseWriter, httpStatus, bizCode int, msg string, data interface{}) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(httpStatus)
    _ = json.NewEncoder(w).Encode(Body{Code: bizCode, Msg: msg, Data: data})
}

func OK(w http.ResponseWriter, data interface{}) {
    JSON(w, http.StatusOK, 0, "ok", data)
}

// Fail 业务失败，HTTP 状态仍为 200，错误码在 body 中
func Fail(w http.ResponseWriter, bizCode int, msg string) {
    JSON(w, http.StatusOK, bizCode, msg, nil)
}

// FailHTTP 带 HTTP 状态码的失败（如 401 / 429）
func FailHTTP(w http.ResponseWriter, httpStatus, bizCode int, msg string) {
    JSON(w, httpStatus, bizCode, msg, nil)
}