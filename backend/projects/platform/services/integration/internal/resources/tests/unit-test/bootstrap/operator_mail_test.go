package bootstrap_test

import (
	"context"
	"fmt"
	integration "grovehub/services/integration"
	"net"
	"net/http"
	"testing"
	"time"

	bootstrap "grovehub/services/integration/internal/app/bootstrap/impl"

	"github.com/jackc/pgx/v5/pgproto3"
)

func TestOperatorMailClientRequiresOwnedRuntimeRole(t *testing.T) {
	t.Setenv("INTEGRATION_DATABASE_URL", "")
	if _, _, err := bootstrap.NewOperatorMailClient(nil); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, _, err := bootstrap.NewOperatorMailClient(context.Background()); err == nil {
		t.Fatal("missing DSN accepted")
	}
	t.Setenv("INTEGRATION_DATABASE_URL", "://invalid")
	if _, _, err := bootstrap.NewOperatorMailClient(context.Background()); err == nil {
		t.Fatal("invalid DSN accepted")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("INTEGRATION_DATABASE_URL", fmt.Sprintf("postgres://test@%s/test?sslmode=disable&connect_timeout=1&default_query_exec_mode=simple_protocol", address))
	if _, _, err := bootstrap.NewOperatorMailClient(context.Background()); err == nil {
		t.Fatal("unavailable database accepted")
	}
}

func TestOperatorMailClientChecksRoleAndReleasesPool(t *testing.T) {
	for _, role := range []string{"wrong_role", "grovehub_integration_runtime"} {
		t.Run(role, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			done := make(chan struct{})
			go func() {
				defer close(done)
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				backend := pgproto3.NewBackend(conn, conn)
				if _, err := backend.ReceiveStartupMessage(); err != nil {
					return
				}
				backend.Send(&pgproto3.AuthenticationOk{})
				backend.Send(&pgproto3.ParameterStatus{Name: "server_version", Value: "17.0"})
				backend.Send(&pgproto3.ParameterStatus{Name: "client_encoding", Value: "UTF8"})
				backend.Send(&pgproto3.ParameterStatus{Name: "standard_conforming_strings", Value: "on"})
				backend.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
				if backend.Flush() != nil {
					return
				}
				for {
					msg, err := backend.Receive()
					if err != nil {
						return
					}
					switch msg.(type) {
					case *pgproto3.Terminate:
						return
					case *pgproto3.Query:
						backend.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("current_user"), DataTypeOID: 25, DataTypeSize: -1, TypeModifier: -1}}})
						backend.Send(&pgproto3.DataRow{Values: [][]byte{[]byte(role)}})
						backend.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
						backend.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
						if backend.Flush() != nil {
							return
						}
					}
				}
			}()
			t.Setenv("INTEGRATION_DATABASE_URL", fmt.Sprintf("postgres://test@%s/test?sslmode=disable&default_query_exec_mode=simple_protocol", listener.Addr()))
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			client, closePool, err := bootstrap.NewOperatorMailClient(ctx)
			if role == "wrong_role" {
				if err == nil || client != nil || closePool != nil {
					t.Fatal("foreign role accepted")
				}
			} else {
				if err != nil || client == nil || closePool == nil {
					t.Fatalf("client construction: %v", err)
				}
				closePool()
			}
			<-done
		})
	}
}

func TestPublicBootstrapFacade(t *testing.T) {
	if integration.Bootstrap() == nil || integration.NewMailReconciliationHTTPClient(http.NewServeMux()) == nil {
		t.Fatal("missing Integration bootstrap or mail client")
	}
}
