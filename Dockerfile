FROM alpine:latest
RUN apk add --no-cache go sqlite


RUN mkdir -p /app
WORKDIR /app
COPY . .


RUN go mod tidy
RUN go build -o forum .


CMD /bin/sh -c "./forum"
