FROM golang:latest
ARG working_dir
WORKDIR $working_dir
RUN go build
