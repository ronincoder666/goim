package main

import (
	"flag"
	"fmt"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/config"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/server"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var (
	configFile = flag.String("f", "etc/usersrv.yaml", "the config file")

	//batchSize   = flag.Int("b", 10000, "每批生成数量")
	//totalCount  = flag.Int("t", 1000000, "总生成数量")
	//workerCount = flag.Int("w", 100, "工作协程数量")
)

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	//初始化布隆过滤器数据
	//if c.BloomFilter.ExpectedElements > 0 {
	//	if err := ctx.InitBloomFilterData(); err != nil {
	//		fmt.Printf("初始化布隆过滤器数据失败: %v\n", err)
	//		// 可以根据业务决定是否退出
	//	}
	//}
	//// 生成用户数据
	//fmt.Printf("开始生成用户数据...\n")
	//fmt.Printf("配置: batchSize=%d, totalCount=%d, workerCount=%d\n",
	//	*batchSize, *totalCount, *workerCount)
	//
	//if err := generate.GenerateUserData(ctx, *batchSize, *totalCount, *workerCount); err != nil {
	//	log.Fatalf("生成用户数据失败: %v", err)
	//}
	//
	//fmt.Println("用户数据生成完成!")

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		user.RegisterUserManageServer(grpcServer, server.NewUserManageServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
