FROM golang:1.26

COPY Makefile .

RUN make protoc-go-tools && chmod -R a+rx /go/bin
