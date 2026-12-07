package handler

import (
    "encoding/json"
    "net/http"
    "strconv"

    "puanjing-travel/server/internal/logic"
    "puanjing-travel/server/internal/middleware"
    "puanjing-travel/server/internal/response"
    "puanjing-travel/server/internal/svc"
)

type Handler struct {
    logic *logic.Logic
    svc   *svc.ServiceContext
}

func NewHandler(ctx *svc.ServiceContext) *Handler {
    return &Handler{logic: logic.NewLogic(ctx), svc: ctx}
}

func decode(r *http.Request, v interface{}) error {
    return json.NewDecoder(r.Body).Decode(v)
}

func queryInt(r *http.Request, key string, def int) int {
    v := r.URL.Query().Get(key)
    if v == "" {
        return def
    }
    n, err := strconv.Atoi(v)
    if err != nil {
        return def
    }
    return n
}

func queryUint64(r *http.Request, key string) uint64 {
    n, _ := strconv.ParseUint(r.URL.Query().Get(key), 10, 64)
    return n
}

func (h *Handler) authUser(r *http.Request) (uint64, bool) {
    uid, _, ok := middleware.ParseToken(r, h.svc.Config.Auth.AccessSecret)
    return uid, ok
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
    response.OK(w, map[string]interface{}{"service": "puanjing-api", "status": "up"})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
    var req logic.RegisterReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.Register(req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
    var req logic.LoginReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.Login(req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) ListScenery(w http.ResponseWriter, r *http.Request) {
    code, msg, data := h.logic.ListScenery(queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) GetScenery(w http.ResponseWriter, r *http.Request) {
    code, msg, data := h.logic.GetScenery(queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) ListNews(w http.ResponseWriter, r *http.Request) {
    code, msg, data := h.logic.ListNews(queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) GetNews(w http.ResponseWriter, r *http.Request) {
    code, msg, data := h.logic.GetNews(queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) ListFlights(w http.ResponseWriter, r *http.Request) {
    code, msg, data := h.logic.ListFlights(r.URL.Query().Get("route"), queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
    kw := r.URL.Query().Get("kw")
    if kw == "" {
        response.Fail(w, 1001, "请输入搜索关键词")
        return
    }
    code, msg, data := h.logic.Search(kw)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) ListFeedback(w http.ResponseWriter, r *http.Request) {
    code, msg, data := h.logic.ListFeedback(queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) SubmitFeedback(w http.ResponseWriter, r *http.Request) {
    var req logic.FeedbackReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    uid, _ := h.authUser(r)
    code, msg, data := h.logic.SubmitFeedback(req, uid)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    uid, ok := h.authUser(r)
    if !ok {
        response.FailHTTP(w, http.StatusUnauthorized, 1002, "未登录或凭证失效")
        return
    }
    var req logic.OrderCreateReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.CreateOrder(uid, req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
    uid, ok := h.authUser(r)
    if !ok {
        response.FailHTTP(w, http.StatusUnauthorized, 1002, "未登录或凭证失效")
        return
    }
    code, msg, data := h.logic.ListOrders(uid, queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
    uid, ok := h.authUser(r)
    if !ok {
        response.FailHTTP(w, http.StatusUnauthorized, 1002, "未登录或凭证失效")
        return
    }
    code, msg, data := h.logic.GetOrder(uid, queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
    uid, ok := h.authUser(r)
    if !ok {
        response.FailHTTP(w, http.StatusUnauthorized, 1002, "未登录或凭证失效")
        return
    }
    code, msg, data := h.logic.CancelOrder(uid, queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}
// authAdmin 校验管理员身份，返回管理员用户 ID
func (h *Handler) authAdmin(r *http.Request) (uint64, bool) {
    uid, role, ok := middleware.ParseToken(r, h.svc.Config.Auth.AccessSecret)
    return uid, ok && role == 1
}

func (h *Handler) requireAdmin(w http.ResponseWriter, r *http.Request) (uint64, bool) {
    uid, ok := h.authAdmin(r)
    if !ok {
        response.FailHTTP(w, http.StatusForbidden, 1003, "无管理员权限")
        return 0, false
    }
    return uid, true
}

// AdminCreateNews 新增资讯
func (h *Handler) AdminCreateNews(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    var req logic.NewsReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.CreateNews(req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminUpdateNews 编辑资讯
func (h *Handler) AdminUpdateNews(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    var req logic.NewsReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.UpdateNews(queryUint64(r, "id"), req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminDeleteNews 删除资讯
func (h *Handler) AdminDeleteNews(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.DeleteNews(queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminCreateScenery 新增景点
func (h *Handler) AdminCreateScenery(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    var req logic.SceneryReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.CreateScenery(req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminUpdateScenery 编辑景点
func (h *Handler) AdminUpdateScenery(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    var req logic.SceneryReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.UpdateScenery(queryUint64(r, "id"), req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminDeleteScenery 删除景点
func (h *Handler) AdminDeleteScenery(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.DeleteScenery(queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminCreateFlight 新增机票
func (h *Handler) AdminCreateFlight(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    var req logic.FlightReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.CreateFlight(req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminUpdateFlight 编辑机票
func (h *Handler) AdminUpdateFlight(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    var req logic.FlightReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.UpdateFlight(queryUint64(r, "id"), req)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminDeleteFlight 删除机票
func (h *Handler) AdminDeleteFlight(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.DeleteFlight(queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminListOrders 管理员订单列表
func (h *Handler) AdminListOrders(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    status := int8(queryInt(r, "status", 0))
    code, msg, data := h.logic.ListAllOrders(status, queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminUpdateOrderStatus 管理员修改订单状态
func (h *Handler) AdminUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    var req logic.OrderStatusReq
    if err := decode(r, &req); err != nil {
        response.Fail(w, 1001, "参数错误")
        return
    }
    code, msg, data := h.logic.UpdateOrderStatus(queryUint64(r, "id"), req.Status)
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminListFeedback 管理员留言列表
func (h *Handler) AdminListFeedback(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.ListFeedback(queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminDeleteFeedback 删除留言
func (h *Handler) AdminDeleteFeedback(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.DeleteFeedback(queryUint64(r, "id"))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}
// AdminListScenery 管理员景点列表
func (h *Handler) AdminListScenery(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.AdminListScenery(queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminListNews 管理员资讯列表
func (h *Handler) AdminListNews(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.AdminListNews(queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}

// AdminListFlights 管理员机票列表
func (h *Handler) AdminListFlights(w http.ResponseWriter, r *http.Request) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }
    code, msg, data := h.logic.AdminListFlights(r.URL.Query().Get("route"), queryInt(r, "page", 1), queryInt(r, "size", 10))
    if code != 0 {
        response.Fail(w, code, msg)
        return
    }
    response.OK(w, data)
}