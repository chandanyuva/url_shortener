FROM golang:1.27-alpine

WORKDIR /app

COPY . .

RUN go build -o url_shortener .

ENV DB_PATH=/data/urls.db
VOLUME /data
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health || exit 1

CMD ["./url_shortener"]
