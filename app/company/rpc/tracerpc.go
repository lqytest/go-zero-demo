package main

import (
	"flag"
	"fmt"

	"shangmatong/app/company/rpc/internal/config"
	tracerpcServer "shangmatong/app/company/rpc/internal/server/tracerpc"
	"shangmatong/app/company/rpc/internal/svc"
	"shangmatong/app/company/rpc/pb/tracerpc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/tracerpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		tracerpc.RegisterTraceRpcServer(grpcServer, tracerpcServer.NewTraceRpcServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
