# 部署说明

## 方式一：Docker Compose（推荐）

1. 准备密钥与配置

```bash
cd deploy
cp .env.example .env            # 编辑 MYSQL_ROOT_PASSWORD
cp puanjing.example.yaml puanjing.yaml   # 编辑 MySQL 密码、JWT AccessSecret
```

2. 启动

```bash
docker compose up -d --build
```

3. 访问

- 前端：http://服务器IP
- 健康检查：http://服务器IP/api/v1/health

首次启动时 MySQL 会自动执行 `sql/schema.sql` 与 `sql/seed.sql` 初始化库表与演示数据。

## 方式二：裸机 + systemd

适用于已有 MySQL / Redis 或想直接运行 Go 单二进制的情况。

1. 编译后端

```bash
cd server
CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o puanjing-api .
```

2. 准备目录

```bash
sudo mkdir -p /opt/puanjing-travel/server/etc
sudo cp puanjing-api /opt/puanjing-travel/server/
sudo cp etc/puanjing.example.yaml /opt/puanjing-travel/server/etc/puanjing.yaml
sudo chown -R www-data:www-data /opt/puanjing-travel
```

3. 配置 MySQL / Redis 后，编辑 `/opt/puanjing-travel/server/etc/puanjing.yaml` 中的连接信息。

4. 安装 systemd 服务

```bash
sudo cp deploy/puanjing.service /etc/systemd/system/puanjing.service
sudo systemctl daemon-reload
sudo systemctl enable --now puanjing
sudo systemctl status puanjing
```

5. 前端构建与 nginx

```bash
cd web && npm install && npm run build
sudo cp -r dist /var/www/puanjing
```

将 `deploy/nginx.conf` 中的 `proxy_pass http://api:8080;` 改为本机地址后放入 `/etc/nginx/conf.d/`，并 `nginx -t && systemctl reload nginx`。

## 注意事项

- 生产环境务必修改 JWT `AccessSecret` 与数据库密码。
- `deploy/.env`、`deploy/puanjing.yaml` 等敏感文件已被 gitignore，请勿提交。
- 单机 Docker 部署便于演示；生产可进一步拆分服务、接入网关与监控（后续规划）。