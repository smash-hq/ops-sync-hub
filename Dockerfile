FROM registry.cn-chengdu.aliyuncs.com/senvicrush/go:1.24.7 as builder

LABEL MAINTAINER="smash.qi.huang@gmail.com"

WORKDIR /app

COPY . .

RUN go env -w GO111MODULE=on \
    && go env -w GOPROXY=https://goproxy.cn,direct \
    && go env -w CGO_ENABLED=0 \
    && go mod tidy \
    && go build -o server .

FROM registry.cn-chengdu.aliyuncs.com/senvicrush/alpine:latest as runtime

LABEL MAINTAINER="smash.qi.huang@gmail.com"

RUN adduser -D -s /bin/sh appuser

WORKDIR /home/app

COPY --from=builder /app/server .
COPY --from=builder /app/application.yml .

RUN chown -R appuser:appuser /home/app && chmod +x server

USER appuser

EXPOSE 8090

CMD ["./server"]