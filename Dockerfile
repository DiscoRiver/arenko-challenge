FROM golang:latest

ENV APP_HOME /app

WORKDIR "$APP_HOME"
COPY . $APP_HOME

RUN go mod download
RUN go mod verify
RUN go build -o arenko-challenge

ENV PATH="${PATH}:$APP_HOME"