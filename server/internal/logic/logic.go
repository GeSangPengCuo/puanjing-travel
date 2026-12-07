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