package registry

import (
	"context"
	"time"

	"netprobe/internal/model"

	"google.golang.org/grpc"
)

type GRPCClient struct {
	cc grpc.ClientConnInterface
}

func NewGRPCClient(cc grpc.ClientConnInterface) *GRPCClient {
	return &GRPCClient{cc: cc}
}

func (c *GRPCClient) RegisterService(ctx context.Context, svc model.Service) error {
	out := new(RegisterServiceResponse)
	in := &RegisterServiceRequest{Service: svc}
	return c.cc.Invoke(ctx, "/netprobe.registry.Registry/RegisterService", in, out, grpc.CallContentSubtype("json"))
}

func (c *GRPCClient) Heartbeat(ctx context.Context, serviceID string, at time.Time) error {
	out := new(HeartbeatResponse)
	in := &HeartbeatRequest{ServiceID: serviceID, At: at}
	return c.cc.Invoke(ctx, "/netprobe.registry.Registry/Heartbeat", in, out, grpc.CallContentSubtype("json"))
}

func (c *GRPCClient) ListServices(ctx context.Context) ([]model.Service, error) {
	out := new(ListServicesResponse)
	if err := c.cc.Invoke(ctx, "/netprobe.registry.Registry/ListServices", &ListServicesRequest{}, out, grpc.CallContentSubtype("json")); err != nil {
		return nil, err
	}
	return out.Services, nil
}

func (c *GRPCClient) GetService(ctx context.Context, serviceID string) (model.Service, error) {
	out := new(GetServiceResponse)
	if err := c.cc.Invoke(ctx, "/netprobe.registry.Registry/GetService", &GetServiceRequest{ServiceID: serviceID}, out, grpc.CallContentSubtype("json")); err != nil {
		return model.Service{}, err
	}
	return out.Service, nil
}

