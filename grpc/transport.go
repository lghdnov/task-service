package grpc

import (
	"context"

	"github.com/go-kit/kit/log"
	kitgrpc "github.com/go-kit/kit/transport/grpc"

	"example.com/task-service/task"
	"example.com/task-service/taskpb"
	"example.com/task-service/transport"
)

type grpcServer struct {
	taskpb.UnimplementedTaskServiceServer
	create   *kitgrpc.Server
	getByID  *kitgrpc.Server
	markDone *kitgrpc.Server
}

func NewService(endpoints transport.Endpoints, logger log.Logger) taskpb.TaskServiceServer {
	options := []kitgrpc.ServerOption{
		kitgrpc.ServerErrorLogger(logger),
	}
	return &grpcServer{
		create:   kitgrpc.NewServer(endpoints.Create, decodeCreateRequest, encodeCreateResponse, options...),
		getByID:  kitgrpc.NewServer(endpoints.GetByID, decodeGetByIDRequest, encodeGetByIDResponse, options...),
		markDone: kitgrpc.NewServer(endpoints.MarkDone, decodeMarkDoneRequest, encodeMarkDoneResponse, options...),
	}
}

func taskToProto(t task.Task) *taskpb.Task {
	return &taskpb.Task{
		Id:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Done:        t.Done,
		CreatedOn:   t.CreatedOn,
		Priority:    t.Priority,
	}
}

func taskFromProto(t *taskpb.Task) task.Task {
	return task.Task{
		ID:          t.Id,
		Title:       t.Title,
		Description: t.Description,
		Done:        t.Done,
		CreatedOn:   t.CreatedOn,
		Priority:    t.Priority,
	}
}

func decodeCreateRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*taskpb.CreateRequest)
	return transport.CreateRequest{Task: taskFromProto(req.Task)}, nil
}

func encodeCreateResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.CreateResponse)
	if resp.Err != nil {
		return nil, resp.Err
	}
	return &taskpb.CreateReply{Id: resp.ID}, nil
}

func decodeGetByIDRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*taskpb.GetByIDRequest)
	return transport.GetByIDRequest{ID: req.Id}, nil
}

func encodeGetByIDResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.GetByIDResponse)
	if resp.Err != nil {
		return nil, resp.Err
	}
	return &taskpb.GetByIDReply{Task: taskToProto(resp.Task)}, nil
}

func decodeMarkDoneRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*taskpb.MarkDoneRequest)
	return transport.MarkDoneRequest{ID: req.Id}, nil
}

func encodeMarkDoneResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.MarkDoneResponse)
	if resp.Err != nil {
		return nil, resp.Err
	}
	return &taskpb.MarkDoneReply{}, nil
}

func (s *grpcServer) Create(ctx context.Context, req *taskpb.CreateRequest) (*taskpb.CreateReply, error) {
	_, rep, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return rep.(*taskpb.CreateReply), nil
}

func (s *grpcServer) GetByID(ctx context.Context, req *taskpb.GetByIDRequest) (*taskpb.GetByIDReply, error) {
	_, rep, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return rep.(*taskpb.GetByIDReply), nil
}

func (s *grpcServer) MarkDone(ctx context.Context, req *taskpb.MarkDoneRequest) (*taskpb.MarkDoneReply, error) {
	_, rep, err := s.markDone.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return rep.(*taskpb.MarkDoneReply), nil
}
