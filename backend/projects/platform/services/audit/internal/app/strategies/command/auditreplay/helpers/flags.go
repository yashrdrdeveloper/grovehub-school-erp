package helpers

import (
	"flag"
	"io"
	"os"
	"strings"

	"grovehub/libs/core/utils"
	bootstrap "grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/strategies/command/auditreplay"
	"grovehub/services/audit/internal/app/strategies/command/auditreplay/constants"
	shared "grovehub/services/audit/internal/app/strategies/command/constants"
)

func Parse(args []string, diagnostics io.Writer) (auditreplay.Options, error) {
	var options auditreplay.Options
	flags := flag.NewFlagSet(bootstrap.AuditReplay, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	flags.StringVar(&options.Request.ProjectID, constants.ProjectFlag, "", constants.ProjectDescription)
	flags.StringVar(&options.Request.TenantID, constants.TenantFlag, "", constants.TenantDescription)
	flags.StringVar(&options.Request.EventID, constants.EventFlag, "", constants.EventDescription)
	flags.StringVar(&options.Database, shared.DatabaseFlag, "", constants.DatabaseDescription)
	flags.StringVar(&options.AuditDatabase, constants.AuditDatabaseFlag, "", constants.AuditDatabaseDescription)
	flags.StringVar(&options.Request.OperatorLabel, constants.OperatorFlag, "", constants.OperatorDescription)
	flags.BoolVar(&options.Request.Apply, constants.ApplyFlag, false, constants.ApplyDescription)

	if err := flags.Parse(args); err != nil {
		return auditreplay.Options{}, err
	}

	if flags.NArg() != 0 || !validRequiredOptions(options) {
		return auditreplay.Options{}, constants.ErrRequired
	}

	if utils.IsNotEmpty(strings.TrimSpace(os.Getenv(shared.DatabaseURL))) && utils.IsEmpty(options.AuditDatabase) {
		return auditreplay.Options{}, constants.ErrAuditDatabaseRequired
	}
	if utils.IsEmpty(options.AuditDatabase) {
		options.AuditDatabase = options.Database
	}

	return options, nil
}

func validRequiredOptions(options auditreplay.Options) bool {
	required := []string{
		options.Request.ProjectID,
		options.Request.TenantID,
		options.Request.EventID,
		options.Database,
	}

	if options.Request.Apply {
		required = append(required, options.Request.OperatorLabel)
	}

	for _, value := range required {
		if utils.IsEmpty(value) {
			return false
		}
	}

	return true
}
