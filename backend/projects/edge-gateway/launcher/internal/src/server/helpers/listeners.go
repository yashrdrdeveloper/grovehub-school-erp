package helpers

import (
	"errors"
	"fmt"
	"net"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants"
)

type Listeners struct {
	HTTP net.Listener
	GRPC net.Listener
}

func BindListeners(httpAddress, grpcAddress string) (Listeners, error) {
	httpListener, err := net.Listen("tcp", httpAddress)
	if err != nil {
		return Listeners{}, fmt.Errorf("bind edge HTTP listener %s: %w", httpAddress, err)
	}
	listeners := Listeners{HTTP: httpListener}
	if grpcAddress == constants.DisabledGRPCAddress {
		return listeners, nil
	}
	grpcListener, err := net.Listen("tcp", grpcAddress)
	if err != nil {
		return Listeners{}, errors.Join(fmt.Errorf("bind edge gRPC listener %s: %w", grpcAddress, err), httpListener.Close())
	}
	listeners.GRPC = grpcListener
	return listeners, nil
}

func CloseListeners(listeners Listeners) error {
	var result error
	if listeners.HTTP != nil {
		result = errors.Join(result, closeListener(listeners.HTTP))
	}
	if listeners.GRPC != nil {
		result = errors.Join(result, closeListener(listeners.GRPC))
	}
	return result
}

func closeListener(listener net.Listener) error {
	err := listener.Close()
	if errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}
