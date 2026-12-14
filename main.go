package main

import (
	"flag"
	"fmt"
	nethttp "net/http"
	"net"
	"os"
	"os/signal"
	"syscall"

	grpcsrv "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"

	taskgrpc "example.com/task-service/grpc"
	"example.com/task-service/http"
	"example.com/task-service/implementation"
	"example.com/task-service/repository"
	"example.com/task-service/taskpb"
	"example.com/task-service/transport"
)

func main() {
	httpAddr := flag.String("http.addr", ":8080", "HTTP listen address")
	grpcAddr := flag.String("grpc.addr", ":9090", "gRPC listen address")
	flag.Parse()

	var logger log.Logger
	{
		logger = log.NewLogfmtLogger(os.Stderr)
		logger = log.NewSyncLogger(logger)
		logger = level.NewFilter(logger, level.AllowDebug())
		logger = log.With(logger,
			"svc", "task",
			"ts", log.DefaultTimestampUTC,
			"caller", log.DefaultCaller,
		)
	}
	level.Info(logger).Log("msg", "service started")
	defer level.Info(logger).Log("msg", "service ended")

	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo, logger)

	endpoints := transport.MakeEndpoints(svc)
	httpHandler := http.NewService(endpoints, logger)
	grpcServer := taskgrpc.NewService(endpoints, logger)

	errs := make(chan error)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- fmt.Errorf("%s", <-c)
	}()

	go func() {
		level.Info(logger).Log("transport", "HTTP", "addr", *httpAddr)
		errs <- nethttp.ListenAndServe(*httpAddr, httpHandler)
	}()

	go func() {
		level.Info(logger).Log("transport", "gRPC", "addr", *grpcAddr)
		s := grpcsrv.NewServer()
		taskpb.RegisterTaskServiceServer(s, grpcServer)
		reflection.Register(s)
		lis, err := net.Listen("tcp", *grpcAddr)
		if err != nil {
			errs <- err
			return
		}
		errs <- s.Serve(lis)
	}()

	level.Error(logger).Log("exit", <-errs)
}
