package bootstrapadmin

import (
	"context"
	"flag"
	"fmt"
	"io"
	"time"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/command"
	bootstrapconstants "grovehub/services/registry/internal/app/strategies/command/bootstrapadmin/constants"
	administrator "grovehub/services/registry/internal/app/strategies/command/bootstrapadmin/initialization"
)

type strategy struct {
	db command.Database[*gorm.DB]
}

func New(db command.Database[*gorm.DB]) command.Command {
	return &strategy{db: db}
}

func (s *strategy) Run(parent context.Context, args []string, output, diagnostics io.Writer) int {
	flags := flag.NewFlagSet(bootstrapconstants.Name, flag.ContinueOnError)
	flags.SetOutput(diagnostics)

	var input administrator.Input
	var from, until string
	flags.StringVar(&input.Issuer, bootstrapconstants.IssuerFlag, "", bootstrapconstants.IssuerHelp)
	flags.StringVar(&input.Subject, bootstrapconstants.SubjectFlag, "", bootstrapconstants.SubjectHelp)
	flags.StringVar(&input.KeyID, bootstrapconstants.KeyIDFlag, "", bootstrapconstants.KeyIDHelp)
	flags.StringVar(&input.PublicKey, bootstrapconstants.PublicKeyFlag, "", bootstrapconstants.PublicKeyHelp)
	flags.StringVar(&from, bootstrapconstants.ValidFromFlag, "", bootstrapconstants.ValidFromHelp)
	flags.StringVar(&until, bootstrapconstants.ValidUntilFlag, "", bootstrapconstants.ValidUntilHelp)

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return bootstrapconstants.ExitSuccess
		}
		return bootstrapconstants.ExitInvalidArguments
	}
	if flags.NArg() != 0 || input.Issuer == "" || input.Subject == "" || input.KeyID == "" || input.PublicKey == "" {
		fmt.Fprintln(diagnostics, bootstrapconstants.RequiredFlagsMessage)
		return bootstrapconstants.ExitInvalidArguments
	}

	var err error
	input.ValidFrom, err = time.Parse(time.RFC3339, from)
	if err != nil {
		fmt.Fprintln(diagnostics, bootstrapconstants.InvalidValidFromMessage)
		return bootstrapconstants.ExitInvalidArguments
	}
	input.ValidUntil, err = time.Parse(time.RFC3339, until)
	if err != nil {
		fmt.Fprintln(diagnostics, bootstrapconstants.InvalidValidUntilMessage)
		return bootstrapconstants.ExitInvalidArguments
	}
	if utils.IsNull(s.db) {
		fmt.Fprintln(diagnostics, bootstrapconstants.DatabaseProviderRequiredMessage)
		return bootstrapconstants.ExitUnavailable
	}

	if parent == nil {
		return bootstrapconstants.ExitUnavailable
	}
	ctx, cancel := context.WithTimeout(parent, bootstrapconstants.CommandTimeout)
	defer cancel()

	db, closeDB, err := s.db.Business(ctx)
	if err != nil {
		fmt.Fprintln(diagnostics, bootstrapconstants.OpenDatabaseFailureMessage)
		return bootstrapconstants.ExitUnavailable
	}
	if closeDB != nil {
		defer closeDB()
	}

	workloadID, err := administrator.Initialize(ctx, db, input)
	if err != nil {
		fmt.Fprintln(diagnostics, bootstrapconstants.InitializationFailureMessage, err)
		return bootstrapconstants.ExitUnavailable
	}

	fmt.Fprintln(output, workloadID)
	return bootstrapconstants.ExitSuccess
}
