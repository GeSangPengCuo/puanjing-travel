package logic

import (
    "context"
    "crypto/rand"
    "encoding/binary"
    "encoding/json"
    "errors"
    "fmt"
    "time"

    "github.com/bsm/redislock"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"

    "puanjing-travel/server/internal/middleware"
    "puanjing-travel/server/internal/model"
    "puanjing-travel/server/internal/svc"
)

var errStockInsufficient = errors.New("stock insufficient")
var errInvalidStatus = errors.New("invalid status")

type Logic struct {
    ctx *svc.ServiceContext
}

func NewLogic(ctx *svc.ServiceContext) *Logic { return &Logic{ctx: ctx} }

type RegisterReq struct {
    Username string `json:"username"`
    Password string `json:"password"`
    Phone    string `json:"phone"`
}

type LoginReq struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type OrderCreateReq struct {
    OrderType    int8   `json:"order_type"`
    ItemID       uint64 `json:"item_id"`
    ItemName     string `json:"item_name"`
    TravelerName string `json:"traveler_name"`
    IDCard       string `json:"id_card"`
    Phone        string `json:"phone"`
    TravelDate   string `json:"travel_date"`
    Remark       string `json:"remark"`
    OrderToken   string `json:"order_token"`
}

type FeedbackReq struct {
    Nickname string `json:"nickname"`
    Content  string `json:"content"`
}

func normalizePage(page, size int) (int, int) {
    if page < 1 {
        page = 1
    }
    if size < 1 || size > 100 {
        size = 10
    }
    return page, size
}

func (l *Logic) cacheTTL() time.Duration {
    ttl := l.ctx.Config.Cache.TTL
    if ttl <= 0 {
        ttl = 300
    }
    return time.Duration(ttl) * time.Second
}

func (l *Logic) cacheGet(key string, dest interface{}) bool {
    if l.ctx.Redis == nil {
        return false
    }
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    val, err := l.ctx.Redis.Get(ctx, key).Result()
    if err != nil {
        return false
    }
    return json.Unmarshal([]byte(val), dest) == nil
}

func (l *Logic) cacheSet(key string, val interface{}, ttl time.Duration) {
    if l.ctx.Redis == nil {
        return
    }
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    b, err := json.Marshal(val)
    if err != nil {
        return
    }
    _ = l.ctx.Redis.Set(ctx, key, b, ttl).Err()
}

func (l *Logic) cacheDel(keys ...string) {
    if l.ctx.Redis == nil {
        return
    }
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    _ = l.ctx.Redis.Del(ctx, keys...).Err()
}

// Register 注册
func (l *Logic) Register(req RegisterReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if req.Username == "" || len(req.Password) < 6 || len(req.Phone) != 11 {
        return 1001, "参数错误：用户名、密码（至少6位）、11位手机号均为必填", nil
    }
    var count int64
    l.ctx.DB.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
    if count > 0 {
        return 1001, "用户名已存在", nil
    }
    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return 2000, "服务器错误", nil
    }
    u := model.User{Username: req.Username, Password: string(hash), Phone: req.Phone, Nickname: req.Username, Role: 0, Status: 1}
    if err := l.ctx.DB.Create(&u).Error; err != nil {
        return 2000, "注册失败", nil
    }
    return 0, "ok", map[string]interface{}{"id": u.ID}
}

// Login 登录
func (l *Logic) Login(req LoginReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if req.Username == "" || req.Password == "" {
        return 1001, "请输入用户名和密码", nil
    }
    var u model.User
    if err := l.ctx.DB.Where("username = ?", req.Username).First(&u).Error; err != nil {
        return 1001, "用户名或密码错误", nil
    }
    if u.Status != 1 {
        return 1003, "账号已禁用", nil
    }
    if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)) != nil {
        return 1001, "用户名或密码错误", nil
    }
    token, err := middleware.GenerateToken(l.ctx.Config.Auth.AccessSecret, l.ctx.Config.Auth.AccessExpire, u.ID, u.Role)
    if err != nil {
        return 2000, "生成凭证失败", nil
    }
    return 0, "ok", map[string]interface{}{"token": token, "user": u}
}

// ListScenery 景点分页列表（带 Redis 缓存）
func (l *Logic) ListScenery(page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    key := fmt.Sprintf("cache:scenery:list:%d:%d", page, size)
    var cached map[string]interface{}
    if l.cacheGet(key, &cached) {
        return 0, "ok", cached
    }
    var total int64
    var list []model.Scenery
    q := l.ctx.DB.Model(&model.Scenery{}).Where("status = ?", 1)
    q.Count(&total)
    if err := q.Order("id ASC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    data := map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
    l.cacheSet(key, data, l.cacheTTL())
    return 0, "ok", data
}

// GetScenery 景点详情（带 Redis 缓存）
func (l *Logic) GetScenery(id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    key := fmt.Sprintf("cache:scenery:detail:%d", id)
    var cached model.Scenery
    if l.cacheGet(key, &cached) && cached.ID > 0 {
        return 0, "ok", cached
    }
    var s model.Scenery
    if err := l.ctx.DB.Where("id = ? AND status = 1", id).First(&s).Error; err != nil {
        return 1004, "景点不存在", nil
    }
    l.cacheSet(key, s, l.cacheTTL())
    return 0, "ok", s
}

// ListNews 资讯分页列表（带 Redis 缓存）
func (l *Logic) ListNews(page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    key := fmt.Sprintf("cache:news:list:%d:%d", page, size)
    var cached map[string]interface{}
    if l.cacheGet(key, &cached) {
        return 0, "ok", cached
    }
    var total int64
    var list []model.News
    q := l.ctx.DB.Model(&model.News{}).Where("status = ?", 1)
    q.Count(&total)
    if err := q.Order("publish_time DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    data := map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
    l.cacheSet(key, data, l.cacheTTL())
    return 0, "ok", data
}

// GetNews 资讯详情（带 Redis 缓存）
func (l *Logic) GetNews(id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    key := fmt.Sprintf("cache:news:detail:%d", id)
    var cached model.News
    if l.cacheGet(key, &cached) && cached.ID > 0 {
        return 0, "ok", cached
    }
    var n model.News
    if err := l.ctx.DB.Where("id = ? AND status = 1", id).First(&n).Error; err != nil {
        return 1004, "资讯不存在", nil
    }
    l.cacheSet(key, n, l.cacheTTL())
    return 0, "ok", n
}

// ListFlights 机票列表
func (l *Logic) ListFlights(route string, page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    var total int64
    var list []model.Flight
    q := l.ctx.DB.Model(&model.Flight{}).Where("status = ?", 1)
    if route != "" {
        q = q.Where("route LIKE ?", "%"+route+"%")
    }
    q.Count(&total)
    if err := q.Order("id ASC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    return 0, "ok", map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
}

// Search 搜索景点与资讯
func (l *Logic) Search(kw string) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    kw = "%" + kw + "%"
    var scenery []model.Scenery
    var news []model.News
    l.ctx.DB.Where("status = 1 AND (name LIKE ? OR location LIKE ?)", kw, kw).Limit(20).Find(&scenery)
    l.ctx.DB.Where("status = 1 AND title LIKE ?", kw).Order("publish_time DESC").Limit(20).Find(&news)
    return 0, "ok", map[string]interface{}{"scenery": scenery, "news": news}
}

// ListFeedback 留言列表
func (l *Logic) ListFeedback(page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    var total int64
    var list []model.Feedback
    q := l.ctx.DB.Model(&model.Feedback{})
    q.Count(&total)
    if err := q.Order("create_time DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    return 0, "ok", map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
}

// SubmitFeedback 提交留言
func (l *Logic) SubmitFeedback(req FeedbackReq, uid uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if req.Nickname == "" || req.Content == "" {
        return 1001, "昵称和留言内容不能为空", nil
    }
    if len([]rune(req.Content)) > 1000 {
        return 1001, "留言内容过长", nil
    }
    var userID *uint64
    if uid > 0 {
        userID = &uid
    }
    fb := model.Feedback{UserID: userID, Nickname: req.Nickname, Content: req.Content}
    if err := l.ctx.DB.Create(&fb).Error; err != nil {
        return 2000, "留言失败", nil
    }
    return 0, "ok", map[string]interface{}{"id": fb.ID}
}

func genOrderNo(uid uint64) string {
    b := make([]byte, 3)
    _, _ = rand.Read(b)
    b = append([]byte{0}, b...)
    return fmt.Sprintf("%d%04d%06d", time.Now().Unix(), uid%10000, binary.BigEndian.Uint32(b)%1000000)
}

// CreateOrder 创建订单：幂等防重 + Redis 分布式锁 + 库存原子扣减
func (l *Logic) CreateOrder(uid uint64, req OrderCreateReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if req.OrderType != 1 && req.OrderType != 2 {
        return 1001, "订单类型错误", nil
    }
    if req.ItemID == 0 || req.TravelerName == "" || len(req.Phone) != 11 || req.TravelDate == "" {
        return 1001, "请完整填写预订信息", nil
    }

    // 幂等：order_token 防重复提交
    if req.OrderToken != "" && l.ctx.Redis != nil {
        ok, err := l.ctx.Redis.SetNX(context.Background(), "order:token:"+req.OrderToken, "1", 10*time.Minute).Result()
        if err == nil && !ok {
            return 1006, "请勿重复提交", nil
        }
    }

    // 分布式锁：按订单类型 + 项目粒度串行化库存操作
    var lock *redislock.Lock
    if l.ctx.Redis != nil {
        lockKey := fmt.Sprintf("lock:stock:%d:%d", req.OrderType, req.ItemID)
        locker := redislock.New(l.ctx.Redis)
        obtained, err := locker.Obtain(context.Background(), lockKey, 5*time.Second, &redislock.Options{
            RetryStrategy: redislock.LinearBackoff(50 * time.Millisecond),
        })
        if err == nil {
            lock = obtained
        }
    }
    if lock != nil {
        defer lock.Release(context.Background())
    }

    amount := 0.0
    itemName := req.ItemName
    orderNo := genOrderNo(uid)

    err := l.ctx.DB.Transaction(func(tx *gorm.DB) error {
        if req.OrderType == 2 {
            res := tx.Model(&model.Scenery{}).Where("id = ? AND status = 1 AND stock > 0", req.ItemID).
                UpdateColumn("stock", gorm.Expr("stock - 1"))
            if res.Error != nil {
                return res.Error
            }
            if res.RowsAffected == 0 {
                return errStockInsufficient
            }
            var s model.Scenery
            if err := tx.First(&s, req.ItemID).Error; err != nil {
                return err
            }
            amount = s.Price
            itemName = s.Name
        } else {
            res := tx.Model(&model.Flight{}).Where("id = ? AND status = 1 AND stock > 0", req.ItemID).
                UpdateColumn("stock", gorm.Expr("stock - 1"))
            if res.Error != nil {
                return res.Error
            }
            if res.RowsAffected == 0 {
                return errStockInsufficient
            }
            var f model.Flight
            if err := tx.First(&f, req.ItemID).Error; err != nil {
                return err
            }
            amount = f.Price + f.Tax
            itemName = f.Route
        }

        order := model.Order{
            OrderNo:      orderNo,
            UserID:       uid,
            OrderType:    req.OrderType,
            ItemID:       req.ItemID,
            ItemName:     itemName,
            TravelerName: req.TravelerName,
            IDCard:       req.IDCard,
            Phone:        req.Phone,
            TravelDate:   req.TravelDate,
            Amount:       amount,
            Status:       1,
            Remark:       req.Remark,
        }
        return tx.Create(&order).Error
    })

    if err != nil {
        if errors.Is(err, errStockInsufficient) {
            return 1005, "库存不足", nil
        }
        return 2000, "下单失败", nil
    }

    if req.OrderType == 2 {
        l.cacheDel(fmt.Sprintf("cache:scenery:detail:%d", req.ItemID))
    }
    return 0, "ok", map[string]interface{}{"order_no": orderNo}
}

// ListOrders 我的订单
func (l *Logic) ListOrders(uid uint64, page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    var total int64
    var list []model.Order
    q := l.ctx.DB.Model(&model.Order{}).Where("user_id = ?", uid)
    q.Count(&total)
    if err := q.Order("create_time DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    return 0, "ok", map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
}

// GetOrder 订单详情
func (l *Logic) GetOrder(uid, id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    var o model.Order
    if err := l.ctx.DB.Where("id = ? AND user_id = ?", id, uid).First(&o).Error; err != nil {
        return 1004, "订单不存在", nil
    }
    return 0, "ok", o
}

// CancelOrder 取消订单并回补库存
func (l *Logic) CancelOrder(uid, id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    var orderType int8
    var itemID uint64
    err := l.ctx.DB.Transaction(func(tx *gorm.DB) error {
        var o model.Order
        if err := tx.Where("id = ? AND user_id = ?", id, uid).First(&o).Error; err != nil {
            return err
        }
        if o.Status != 1 {
            return errInvalidStatus
        }
        orderType = o.OrderType
        itemID = o.ItemID
        if o.OrderType == 2 {
            tx.Model(&model.Scenery{}).Where("id = ?", o.ItemID).UpdateColumn("stock", gorm.Expr("stock + 1"))
        } else {
            tx.Model(&model.Flight{}).Where("id = ?", o.ItemID).UpdateColumn("stock", gorm.Expr("stock + 1"))
        }
        return tx.Model(&model.Order{}).Where("id = ? AND status = 1", id).Update("status", 3).Error
    })
    if err != nil {
        if errors.Is(err, errInvalidStatus) {
            return 1001, "当前订单状态不可取消", nil
        }
        return 2000, "取消失败", nil
    }
    if orderType == 2 {
        l.cacheDel(fmt.Sprintf("cache:scenery:detail:%d", itemID))
    }
    return 0, "ok", nil
}
// NewsReq 资讯管理请求
type NewsReq struct {
    Title    string `json:"title"`
    Summary  string `json:"summary"`
    Content  string `json:"content"`
    CoverURL string `json:"cover_url"`
    Status   int8   `json:"status"`
}

// SceneryReq 景点管理请求
type SceneryReq struct {
    Name        string  `json:"name"`
    Location    string  `json:"location"`
    Description string  `json:"description"`
    CoverURL    string  `json:"cover_url"`
    Price       float64 `json:"price"`
    Stock       int     `json:"stock"`
    Status      int8    `json:"status"`
}

// FlightReq 机票管理请求
type FlightReq struct {
    Route      string  `json:"route"`
    FlightNo   string  `json:"flight_no"`
    Airline    string  `json:"airline"`
    DepartTime string  `json:"depart_time"`
    ArriveTime string  `json:"arrive_time"`
    Price      float64 `json:"price"`
    Tax        float64 `json:"tax"`
    Stock      int     `json:"stock"`
    Status     int8    `json:"status"`
}

// OrderStatusReq 订单状态修改请求
type OrderStatusReq struct {
    Status int8 `json:"status"`
}

// cacheDelByPrefix 按前缀删除缓存，用于管理端修改后失效列表缓存
func (l *Logic) cacheDelByPrefix(prefix string) {
    if l.ctx.Redis == nil {
        return
    }
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    iter := l.ctx.Redis.Scan(ctx, 0, prefix+"*", 100).Iterator()
    for iter.Next(ctx) {
        _ = l.ctx.Redis.Del(ctx, iter.Val()).Err()
    }
}

// CreateNews 新增资讯
func (l *Logic) CreateNews(req NewsReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if req.Title == "" || req.Content == "" {
        return 1001, "标题与内容不能为空", nil
    }
    if req.Status == 0 {
        req.Status = 1
    }
    n := model.News{
        Title:       req.Title,
        Summary:     req.Summary,
        Content:     req.Content,
        CoverURL:    req.CoverURL,
        PublishTime: time.Now(),
        Status:      req.Status,
    }
    if err := l.ctx.DB.Create(&n).Error; err != nil {
        return 2000, "新增资讯失败", nil
    }
    l.cacheDelByPrefix("cache:news:list:")
    return 0, "ok", map[string]interface{}{"id": n.ID}
}

// UpdateNews 编辑资讯
func (l *Logic) UpdateNews(id uint64, req NewsReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    var n model.News
    if err := l.ctx.DB.First(&n, id).Error; err != nil {
        return 1004, "资讯不存在", nil
    }
    updates := map[string]interface{}{}
    if req.Title != "" {
        updates["title"] = req.Title
    }
    if req.Summary != "" {
        updates["summary"] = req.Summary
    }
    if req.Content != "" {
        updates["content"] = req.Content
    }
    if req.CoverURL != "" {
        updates["cover_url"] = req.CoverURL
    }
    if req.Status != 0 {
        updates["status"] = req.Status
    }
    if len(updates) == 0 {
        return 1001, "无更新内容", nil
    }
    if err := l.ctx.DB.Model(&n).Updates(updates).Error; err != nil {
        return 2000, "更新资讯失败", nil
    }
    l.cacheDelByPrefix("cache:news:list:")
    l.cacheDel(fmt.Sprintf("cache:news:detail:%d", id))
    return 0, "ok", nil
}

// DeleteNews 删除资讯
func (l *Logic) DeleteNews(id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if err := l.ctx.DB.Delete(&model.News{}, id).Error; err != nil {
        return 2000, "删除资讯失败", nil
    }
    l.cacheDelByPrefix("cache:news:list:")
    l.cacheDel(fmt.Sprintf("cache:news:detail:%d", id))
    return 0, "ok", nil
}

// CreateScenery 新增景点
func (l *Logic) CreateScenery(req SceneryReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if req.Name == "" {
        return 1001, "景点名称不能为空", nil
    }
    if req.Status == 0 {
        req.Status = 1
    }
    s := model.Scenery{
        Name:        req.Name,
        Location:    req.Location,
        Description: req.Description,
        CoverURL:    req.CoverURL,
        Price:       req.Price,
        Stock:       req.Stock,
        Status:      req.Status,
    }
    if err := l.ctx.DB.Create(&s).Error; err != nil {
        return 2000, "新增景点失败", nil
    }
    l.cacheDelByPrefix("cache:scenery:list:")
    return 0, "ok", map[string]interface{}{"id": s.ID}
}

// UpdateScenery 编辑景点
func (l *Logic) UpdateScenery(id uint64, req SceneryReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    var s model.Scenery
    if err := l.ctx.DB.First(&s, id).Error; err != nil {
        return 1004, "景点不存在", nil
    }
    updates := map[string]interface{}{}
    if req.Name != "" {
        updates["name"] = req.Name
    }
    if req.Location != "" {
        updates["location"] = req.Location
    }
    if req.Description != "" {
        updates["description"] = req.Description
    }
    if req.CoverURL != "" {
        updates["cover_url"] = req.CoverURL
    }
    updates["price"] = req.Price
    updates["stock"] = req.Stock
    if req.Status != 0 {
        updates["status"] = req.Status
    }
    if err := l.ctx.DB.Model(&s).Updates(updates).Error; err != nil {
        return 2000, "更新景点失败", nil
    }
    l.cacheDelByPrefix("cache:scenery:list:")
    l.cacheDel(fmt.Sprintf("cache:scenery:detail:%d", id))
    return 0, "ok", nil
}

// DeleteScenery 删除景点
func (l *Logic) DeleteScenery(id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if err := l.ctx.DB.Delete(&model.Scenery{}, id).Error; err != nil {
        return 2000, "删除景点失败", nil
    }
    l.cacheDelByPrefix("cache:scenery:list:")
    l.cacheDel(fmt.Sprintf("cache:scenery:detail:%d", id))
    return 0, "ok", nil
}

// CreateFlight 新增机票
func (l *Logic) CreateFlight(req FlightReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if req.Route == "" || req.FlightNo == "" || req.Airline == "" {
        return 1001, "航线、航班号、航空公司不能为空", nil
    }
    depart, err1 := time.Parse("2006-01-02 15:04:05", req.DepartTime)
    arrive, err2 := time.Parse("2006-01-02 15:04:05", req.ArriveTime)
    if err1 != nil || err2 != nil {
        return 1001, "时间格式应为 YYYY-MM-DD HH:mm:ss", nil
    }
    if req.Status == 0 {
        req.Status = 1
    }
    f := model.Flight{
        Route:      req.Route,
        FlightNo:   req.FlightNo,
        Airline:    req.Airline,
        DepartTime: depart,
        ArriveTime: arrive,
        Price:      req.Price,
        Tax:        req.Tax,
        Stock:      req.Stock,
        Status:     req.Status,
    }
    if err := l.ctx.DB.Create(&f).Error; err != nil {
        return 2000, "新增机票失败", nil
    }
    return 0, "ok", map[string]interface{}{"id": f.ID}
}

// UpdateFlight 编辑机票
func (l *Logic) UpdateFlight(id uint64, req FlightReq) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    var f model.Flight
    if err := l.ctx.DB.First(&f, id).Error; err != nil {
        return 1004, "机票不存在", nil
    }
    updates := map[string]interface{}{}
    if req.Route != "" {
        updates["route"] = req.Route
    }
    if req.FlightNo != "" {
        updates["flight_no"] = req.FlightNo
    }
    if req.Airline != "" {
        updates["airline"] = req.Airline
    }
    if req.DepartTime != "" {
        if t, err := time.Parse("2006-01-02 15:04:05", req.DepartTime); err == nil {
            updates["depart_time"] = t
        }
    }
    if req.ArriveTime != "" {
        if t, err := time.Parse("2006-01-02 15:04:05", req.ArriveTime); err == nil {
            updates["arrive_time"] = t
        }
    }
    updates["price"] = req.Price
    updates["tax"] = req.Tax
    updates["stock"] = req.Stock
    if req.Status != 0 {
        updates["status"] = req.Status
    }
    if err := l.ctx.DB.Model(&f).Updates(updates).Error; err != nil {
        return 2000, "更新机票失败", nil
    }
    return 0, "ok", nil
}

// DeleteFlight 删除机票
func (l *Logic) DeleteFlight(id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if err := l.ctx.DB.Delete(&model.Flight{}, id).Error; err != nil {
        return 2000, "删除机票失败", nil
    }
    return 0, "ok", nil
}

// ListAllOrders 管理员订单列表，支持按状态筛选
func (l *Logic) ListAllOrders(status int8, page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    var total int64
    var list []model.Order
    q := l.ctx.DB.Model(&model.Order{})
    if status > 0 {
        q = q.Where("status = ?", status)
    }
    q.Count(&total)
    if err := q.Order("create_time DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    return 0, "ok", map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
}

// UpdateOrderStatus 管理员修改订单状态，标记取消时回补库存
func (l *Logic) UpdateOrderStatus(id uint64, status int8) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if status < 1 || status > 4 {
        return 1001, "订单状态错误", nil
    }
    var o model.Order
    if err := l.ctx.DB.First(&o, id).Error; err != nil {
        return 1004, "订单不存在", nil
    }
    if o.Status == status {
        return 0, "ok", nil
    }
    oldStatus := o.Status
    err := l.ctx.DB.Transaction(func(tx *gorm.DB) error {
        if err := tx.Model(&model.Order{}).Where("id = ?", id).Update("status", status).Error; err != nil {
            return err
        }
        if oldStatus != 3 && status == 3 {
            if o.OrderType == 2 {
                return tx.Model(&model.Scenery{}).Where("id = ?", o.ItemID).UpdateColumn("stock", gorm.Expr("stock + 1")).Error
            }
            return tx.Model(&model.Flight{}).Where("id = ?", o.ItemID).UpdateColumn("stock", gorm.Expr("stock + 1")).Error
        }
        return nil
    })
    if err != nil {
        return 2000, "更新订单失败", nil
    }
    if o.OrderType == 2 {
        l.cacheDel(fmt.Sprintf("cache:scenery:detail:%d", o.ItemID))
    }
    return 0, "ok", nil
}

// DeleteFeedback 删除留言
func (l *Logic) DeleteFeedback(id uint64) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    if err := l.ctx.DB.Delete(&model.Feedback{}, id).Error; err != nil {
        return 2000, "删除留言失败", nil
    }
    return 0, "ok", nil
}
// AdminListScenery 管理员景点列表（含下架）
func (l *Logic) AdminListScenery(page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    var total int64
    var list []model.Scenery
    q := l.ctx.DB.Model(&model.Scenery{})
    q.Count(&total)
    if err := q.Order("id ASC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    return 0, "ok", map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
}

// AdminListNews 管理员资讯列表（含草稿/下架）
func (l *Logic) AdminListNews(page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    var total int64
    var list []model.News
    q := l.ctx.DB.Model(&model.News{})
    q.Count(&total)
    if err := q.Order("publish_time DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    return 0, "ok", map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
}

// AdminListFlights 管理员机票列表（含停售）
func (l *Logic) AdminListFlights(route string, page, size int) (int, string, interface{}) {
    if l.ctx.DB == nil {
        return 2000, "数据库不可用", nil
    }
    page, size = normalizePage(page, size)
    var total int64
    var list []model.Flight
    q := l.ctx.DB.Model(&model.Flight{})
    if route != "" {
        q = q.Where("route LIKE ?", "%"+route+"%")
    }
    q.Count(&total)
    if err := q.Order("id ASC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
        return 2000, "查询失败", nil
    }
    return 0, "ok", map[string]interface{}{"list": list, "total": total, "page": page, "size": size}
}