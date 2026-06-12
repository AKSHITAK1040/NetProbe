package registry

import (
	"context"
	"time"

	"netprobe/internal/model"

	"google.golang.org/grpc"
)

type RegisterServiceRequest struct {
	Service model.Service `json:"service"`
}

type RegisterServiceResponse struct {
	OK bool `json:"ok"`
}

type HeartbeatRequest struct {
	ServiceID string    `json:"service_id"`
	At        time.Time `json:"at"`
}

type HeartbeatResponse struct {
	OK bool `json:"ok"`
}

type ListServicesRequest struct{}

type ListServicesResponse struct {
	Services []model.Service `json:"services"`
}

type GetServiceRequest struct {
	ServiceID string `json:"service_id"`
}

type GetServiceResponse struct {
	Service model.Service `json:"service"`
}

type RegistryServer interface {
	RegisterService(context.Context, *RegisterServiceRequest) (*RegisterServiceResponse, error)
	Heartbeat(context.Context, *HeartbeatRequest) (*HeartbeatResponse, error)
	ListServices(context.Context, *ListServicesRequest) (*ListServicesResponse, error)
	GetService(context.Context, *GetServiceRequest) (*GetServiceResponse, error)
}

type registryGRPCServer struct {
	repo Repository
}

func NewGRPCServer(repo Repository) RegistryServer {
	return &registryGRPCServer{repo: repo}
}

func RegisterRegistryServer(s grpc.ServiceRegistrar, srv RegistryServer) {
	s.RegisterService(&grpc.ServiceDesc{
		ServiceName: "netprobe.registry.Registry",
		HandlerType: (*RegistryServer)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "RegisterService", Handler: registerServiceHandler(srv)},
			{MethodName: "Heartbeat", Handler: heartbeatHandler(srv)},
			{MethodName: "ListServices", Handler: listServicesHandler(srv)},
			{MethodName: "GetService", Handler: getServiceHandler(srv)},
		},
		Streams:  []grpc.StreamDesc{},
		Metadata: "registry",
	}, srv)
}

func registerServiceHandler(srv RegistryServer) grpc.MethodHandler {
	return func(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
		req := new(RegisterServiceRequest)
		if err := dec(req); err != nil {
			return nil, err
		}
		return srv.RegisterService(ctx, req)
	}
}

func heartbeatHandler(srv RegistryServer) grpc.MethodHandler {
	return func(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
		req := new(HeartbeatRequest)
		if err := dec(req); err != nil {
			return nil, err
		}
		return srv.Heartbeat(ctx, req)
	}
}

func listServicesHandler(srv RegistryServer) grpc.MethodHandler {
	return func(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
		req := new(ListServicesRequest)
		if err := dec(req); err != nil {
			return nil, err
		}
		return srv.ListServices(ctx, req)
	}
}

func getServiceHandler(srv RegistryServer) grpc.MethodHandler {
	return func(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
		req := new(GetServiceRequest)
		if err := dec(req); err != nil {
			return nil, err
		}
		return srv.GetService(ctx, req)
	}
}

func (s *registryGRPCServer) RegisterService(ctx context.Context, req *RegisterServiceRequest) (*RegisterServiceResponse, error) {
	if err := s.repo.RegisterService(ctx, req.Service); err != nil {
		return nil, err
	}
	return &RegisterServiceResponse{OK: true}, nil
}

func (s *registryGRPCServer) Heartbeat(ctx context.Context, req *HeartbeatRequest) (*HeartbeatResponse, error) {
	if err := s.repo.RecordHeartbeat(ctx, req.ServiceID, req.At); err != nil {
		return nil, err
	}
	return &HeartbeatResponse{OK: true}, nil
}

func (s *registryGRPCServer) ListServices(ctx context.Context, _ *ListServicesRequest) (*ListServicesResponse, error) {
	services, err := s.repo.ListServices(ctx)
	if err != nil {
		return nil, err
	}
	return &ListServicesResponse{Services: services}, nil
}

func (s *registryGRPCServer) GetService(ctx context.Context, req *GetServiceRequest) (*GetServiceResponse, error) {
	svc, err := s.repo.GetService(ctx, req.ServiceID)
	if err != nil {
		return nil, err
	}
	return &GetServiceResponse{Service: svc}, nil
}
