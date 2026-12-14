package transport

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"example.com/task-service/task"
)

type CreateRequest struct {
	Task task.Task
}

type CreateResponse struct {
	ID  string `json:"id"`
	Err error  `json:"error,omitempty"`
}

type GetByIDRequest struct {
	ID string `json:"id"`
}

type GetByIDResponse struct {
	Task task.Task `json:"task"`
	Err  error     `json:"error,omitempty"`
}

type MarkDoneRequest struct {
	ID string `json:"id"`
}

type MarkDoneResponse struct {
	Err error `json:"error,omitempty"`
}

type Endpoints struct {
	Create   endpoint.Endpoint
	GetByID  endpoint.Endpoint
	MarkDone endpoint.Endpoint
}

func MakeEndpoints(s task.Service) Endpoints {
	return Endpoints{
		Create:   makeCreateEndpoint(s),
		GetByID:  makeGetByIDEndpoint(s),
		MarkDone: makeMarkDoneEndpoint(s),
	}
}

func makeCreateEndpoint(s task.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateRequest)
		id, err := s.Create(ctx, req.Task)
		return CreateResponse{ID: id, Err: err}, nil
	}
}

func makeGetByIDEndpoint(s task.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetByIDRequest)
		t, err := s.GetByID(ctx, req.ID)
		return GetByIDResponse{Task: t, Err: err}, nil
	}
}

func makeMarkDoneEndpoint(s task.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(MarkDoneRequest)
		err := s.MarkDone(ctx, req.ID)
		return MarkDoneResponse{Err: err}, nil
	}
}
