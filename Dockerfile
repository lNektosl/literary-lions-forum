FROM alpine:latest
RUN apk add --no-cache go sqlite


RUN mkdir -p /app
WORKDIR /app
COPY ./* .


RUN go build -o literary-lions-server .


CMD /bin/sh -c "./literary-lions-server"
