# Get infra cli
FROM viktorbarzin/infra:latest@sha256:215c907970fb23cdec866f49d267f3e1f8c8233bf47e417f458d9282fb8aa1e8 AS infra-cli

FROM golang:alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa as webhook-handler
RUN apk add --update openssh wireguard-tools
RUN mkdir /app 
ADD . /app/
WORKDIR /app 
RUN go build -o main .
RUN adduser -S -D -H -h /app appuser
USER appuser

COPY --from=infra-cli /app/infra_cli /usr/bin/infra_cli
CMD ["./main"]
