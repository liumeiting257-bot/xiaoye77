# 1. 选择基础镜像
# 由于你使用了 CGO_ENABLED=0 (静态编译)，Alpine 是最佳选择，体积极小
FROM alpine:latest

# 2. 安装基础依赖
# ca-certificates: 用于发起 HTTPS 请求 (如调用微信/支付宝/OpenAI 接口)
# tzdata: 用于设置时区 (防止日志时间差8小时)
RUN apk --no-cache add ca-certificates tzdata

# 3. 设置工作目录
WORKDIR /app

# 4. 【关键】复制外部编译好的二进制文件
# 注意：源文件名 "app-linux" 必须与 workflow 中 BINARY_NAME 保持一致
COPY app-linux ./server

# 5. 复制配置文件 (如果有)
# 如果你的应用依赖 config.yaml，请取消注释下一行
# COPY config.yaml ./config.yaml

# 6. 赋予执行权限 (保险起见)
RUN chmod +x ./server

# 7. 暴露端口 (根据你的 Gin 端口设置，通常是 8080)
EXPOSE 8080

# 8. 启动命令
CMD ["./server"]