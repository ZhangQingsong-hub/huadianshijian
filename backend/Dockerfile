# ======== 后端 Dockerfile（预编译版，无需在服务器编译）========
FROM alpine:latest
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai
WORKDIR /app
RUN mkdir -p /app/uploads
COPY main_linux ./main
RUN chmod +x ./main
EXPOSE 8080
CMD ["./main"]
