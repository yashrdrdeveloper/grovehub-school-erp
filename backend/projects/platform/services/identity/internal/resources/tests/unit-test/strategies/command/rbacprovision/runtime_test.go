package rbacprovision_test

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/jackc/pgx/v5/pgproto3"

	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	command "grovehub/services/identity/internal/app/strategies/command/rbacprovision"
)

// This protocol stub exercises operator pool ownership without a database server.
func TestRuntimeOwnsDatabase(t *testing.T) {
	if _, err := command.NewRuntime(context.Background(), "://invalid"); err == nil {
		t.Fatal("invalid DSN accepted")
	}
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
		backend := pgproto3.NewBackend(conn, conn)
		if _, err := backend.ReceiveStartupMessage(); err != nil {
			return
		}
		backend.Send(&pgproto3.AuthenticationOk{})
		backend.Send(&pgproto3.ParameterStatus{Name: "server_version", Value: "17.0"})
		backend.Send(&pgproto3.ParameterStatus{Name: "standard_conforming_strings", Value: "on"})
		backend.Send(&pgproto3.ParameterStatus{Name: "client_encoding", Value: "UTF8"})
		backend.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
		if backend.Flush() != nil {
			return
		}
		for {
			message, err := backend.Receive()
			if err != nil {
				return
			}
			switch message.(type) {
			case *pgproto3.Terminate:
				return
			case *pgproto3.Query:
				backend.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("current_database"), DataTypeOID: 25, DataTypeSize: -1, TypeModifier: -1}}})
				backend.Send(&pgproto3.DataRow{Values: [][]byte{[]byte("operator_test")}})
				backend.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
				backend.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
				if backend.Flush() != nil {
					return
				}
			}
		}
	}()
	runtime, err := command.NewRuntime(context.Background(), fmt.Sprintf("postgres://test@%s/operator_test?sslmode=disable&default_query_exec_mode=simple_protocol", listener.Addr()))
	if err != nil {
		t.Fatal(err)
	}
	name, err := runtime.CurrentDatabase(context.Background())
	if err != nil || name != "operator_test" {
		t.Fatalf("database=%q error=%v", name, err)
	}
	_, _ = runtime.Bootstrap(context.Background(), rbacprovision.Manifest{}, "", "")
	_, _ = runtime.Policies(context.Background(), approvalpolicy.Manifest{}, "", "")
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	<-done
}
