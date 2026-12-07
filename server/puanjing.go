package main

import (
    "flag"
    "net/http"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/rest"

    "puanjing-travel/server/internal/config"
    "puanjing-travel/server/internal/handler"
    "puanjing-travel/server/internal/middleware"
    "puanjing-travel/server/internal/svc"
)

var configFile = flag.String("f", "etc/puanjing.yaml", "配置文件路径")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)

    ctx := svc.NewServiceContext(c)
    h := handler.NewHandler(ctx)

    server := rest.MustNewServer(c.RestConf)
    defer server.Stop()

    server.Use(middleware.NewRateLimiter(100, 200).Handle)

    server.AddRoutes([]rest.Route{
        {Method: http.MethodGet, Path: "/api/v1/health", Handler: h.Health},
        {Method: http.MethodPost, Path: "/api/v1/auth/register", Handler: h.Register},
        {Method: http.MethodPost, Path: "/api/v1/auth/login", Handler: h.Login},
        {Method: http.MethodGet, Path: "/api/v1/scenery", Handler: h.ListScenery},
        {Method: http.MethodGet, Path: "/api/v1/scenery/detail", Handler: h.GetScenery},
        {Method: http.MethodGet, Path: "/api/v1/news", Handler: h.ListNews},
        {Method: http.MethodGet, Path: "/api/v1/news/detail", Handler: h.GetNews},
        {Method: http.MethodGet, Path: "/api/v1/flights", Handler: h.ListFlights},
        {Method: http.MethodGet, Path: "/api/v1/search", Handler: h.Search},
        {Method: http.MethodGet, Path: "/api/v1/feedback", Handler: h.ListFeedback},
        {Method: http.MethodPost, Path: "/api/v1/feedback", Handler: h.SubmitFeedback},
        {Method: http.MethodPost, Path: "/api/v1/orders", Handler: h.CreateOrder},
        {Method: http.MethodGet, Path: "/api/v1/orders", Handler: h.ListOrders},
        {Method: http.MethodGet, Path: "/api/v1/orders/detail", Handler: h.GetOrder},
        {Method: http.MethodPost, Path: "/api/v1/orders/cancel", Handler: h.CancelOrder},
    })

    server.Start()
}