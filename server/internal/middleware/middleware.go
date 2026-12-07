package middleware

import (
    "errors"
    "net/http"
    "strings"
    "sync"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/time/rate"
)

const (
    CtxKeyUserID = "userID"
    CtxKeyRole   = "role"
)

// GenerateToken 生成 JWT
func GenerateToken(secret string, expireSeconds int64, uid uint64, role int8) (string, error) {
    now := time.Now()
    claims := jwt.MapClaims{
        "uid":  uid,
        "role": role,
        "iat":  now.Unix(),
        "exp":  now.Add(time.Duration(expireSeconds) * time.Second).Unix(),
    }
    return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseToken 从请求头解析 JWT，返回用户 ID 与角色
func ParseToken(r *http.Request, secret string) (uint64, int8, bool) {
    auth := r.Header.Get("Authorization")
    tokenStr := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
    if tokenStr == "" {
        return 0, 0, false
    }
    token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("unexpected signing method")
        }
        return []byte(secret), nil
    })
    if err != nil || !token.Valid {
        return 0, 0, false
    }
    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        return 0, 0, false
    }
    uid, _ := claims["uid"].(float64)
    role, _ := claims["role"].(float64)
    return uint64(uid), int8(role), true
}

// RateLimiter 按客户端 IP 的令牌桶限流
type RateLimiter struct {
    mu       sync.Mutex
    limiters map[string]*rate.Limiter
    rps      float64
    burst    int
}

func NewRateLimiter(rps float64, burst int) *RateLimiter {
    return &RateLimiter{limiters: make(map[string]*rate.Limiter), rps: rps, burst: burst}
}

func (rl *RateLimiter) get(key string) *rate.Limiter {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    lim, ok := rl.limiters[key]
    if !ok {
        lim = rate.NewLimiter(rate.Limit(rl.rps), rl.burst)
        rl.limiters[key] = lim
    }
    return lim
}

func (rl *RateLimiter) Handle(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if !rl.get(r.RemoteAddr).Allow() {
            w.Header().Set("Content-Type", "application/json; charset=utf-8")
            w.WriteHeader(http.StatusTooManyRequests)
            _, _ = w.Write([]byte(`{"code":1007,"msg":"请求过于频繁，请稍后再试"}`))
            return
        }
        next(w, r)
    }
}