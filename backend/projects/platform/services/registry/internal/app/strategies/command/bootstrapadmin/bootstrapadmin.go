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
	flags.StringVar(&input.Issuer, IssuerFlag, "", IssuerHelp)
	flags.StringVar(&input.Subject, SubjectFlag, "", SubjectHelp)
	flags.StringVar(&input.KeyID, KeyIDFlag, "", KeyIDHelp)
	flags.StringVar(&input.PublicKey, PublicKeyFlag, "", PublicKeyHelp)
	flags.StringVar(&from, ValidFromFlag, "", ValidFromHelp)
	flags.StringVar(&until, ValidUntilFlag, "", ValidUntilHelp)

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitSuccess
		}
		return ExitInvalidArguments
	}
	if flags.NArg() != 0 || input.Issuer == "" || input.Subject == "" || input.KeyID == "" || input.PublicKey == "" {
		fmt.Fprintln(diagnostics, RequiredFlagsMessage)
		return ExitInvalidArguments
	}

	var err error
	input.ValidFrom, err = time.Parse(time.RFC3339, from)
	if err != nil {
		fmt.Fprintln(diagnostics, InvalidValidFromMessage)
		return ExitInvalidArguments
	}
	input.ValidUntil, err = time.Parse(time.RFC3339, until)
	if err != nil {
		fmt.Fprintln(diagnostics, InvalidValidUntilMessage)
		return ExitInvalidArguments
	}
	if s.db == nil {
		fmt.Fprintln(diagnostics, DatabaseProviderRequiredMessage)
		return ExitUnavailable
	}

	ctx, cancel := context.WithTimeout(context.Background(), CommandTimeout)
	defer cancel()

	db, closeDB, err := s.db.Business(ctx)
	if err != nil {
		fmt.Fprintln(diagnostics, OpenDatabaseFailureMessage)
		return ExitUnavailable
	}
	if closeDB != nil {
		defer closeDB()
	}

	workloadID, err := administrator.Initialize(ctx, db, input)
	if err != nil {
		fmt.Fprintln(diagnostics, InitializationFailureMessage, err)
		return ExitUnavailable
	}

	fmt.Fprintln(output, workloadID)
	return ExitSuccess
}
