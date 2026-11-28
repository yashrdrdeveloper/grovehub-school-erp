package bootstrapadmin

import (
	"context"
	"flag"
	"fmt"
	"io"
	"time"

	"gorm.io/gorm"

	"grovehub/libs/platform/command"
	"grovehub/services/registry/internal/app/bootstrap/administrator"
)

const Name = "registry-bootstrap-admin"

type strategy struct {
	db command.Database[*gorm.DB]
}

func New(db command.Database[*gorm.DB]) command.Command {
	return &strategy{db: db}
}

func (s *strategy) Run(args []string, output, diagnostics io.Writer) int {
	flags := flag.NewFlagSet(Name, flag.ContinueOnError)
	flags.SetOutput(diagnostics)

	var input administrator.Input
	var from, until string
	flags.StringVar(&input.Issuer, "issuer", "", "credential issuer")
	flags.StringVar(&input.Subject, "subject", "", "administrator workload subject")
	flags.StringVar(&input.KeyID, "key-id", "", "public key identifier")
	flags.StringVar(&input.PublicKey, "public-key", "", "base64url Ed25519 public key (no padding)")
	flags.StringVar(&from, "valid-from", "", "RFC3339 key validity start")
	flags.StringVar(&until, "valid-until", "", "RFC3339 key validity end")

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || input.Issuer == "" || input.Subject == "" || input.KeyID == "" || input.PublicKey == "" {
		fmt.Fprintln(diagnostics, "all administrator flags are required; positional arguments are not accepted")
		return 2
	}

	var err error
	input.ValidFrom, err = time.Parse(time.RFC3339, from)
	if err != nil {
		fmt.Fprintln(diagnostics, "invalid --valid-from timestamp")
		return 2
	}
	input.ValidUntil, err = time.Parse(time.RFC3339, until)
	if err != nil {
		fmt.Fprintln(diagnostics, "invalid --valid-until timestamp")
		return 2
	}
	if s.db == nil {
		fmt.Fprintln(diagnostics, "registry database provider required")
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, closeDB, err := s.db.Business(ctx)
	if err != nil {
		fmt.Fprintln(diagnostics, "could not open registry database")
		return 1
	}
	if closeDB != nil {
		defer closeDB()
	}

	workloadID, err := administrator.Initialize(ctx, db, input)
	if err != nil {
		fmt.Fprintln(diagnostics, "registry administrator initialization failed:", err)
		return 1
	}

	fmt.Fprintln(output, workloadID)
	return 0
}
