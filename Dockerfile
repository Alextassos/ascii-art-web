
FROM golang:1.23-alpine AS builder


RUN apk add --no-cache dos2unix

WORKDIR /app
COPY . .


RUN dos2unix banners/*.txt




RUN go build -o myserver .






FROM alpine:latest


RUN apk add --no-cache bash

LABEL maintainer="Alexhs tassos"
LABEL version="1.0"

WORKDIR /root/




COPY --from=builder /app/myserver .





COPY --from=builder /app/templates ./templates




COPY --from=builder /app/static ./static




COPY --from=builder /app/banners ./banners



EXPOSE 8080
CMD ["./myserver"]
