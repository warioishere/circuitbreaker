FROM golang:1.27

COPY Makefile .

RUN make protoc-go-tools && chmod -R a+rx /go/bin
