package audit

import (
	"context"
	"errors"
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/entity"
	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/generated/audit"
)

type Reader func(context.Context,entity.PageRequest)(*sdk.ProjectActivityPage,error)

func NewReader(c ProjectConfig)(Reader,error) {
	api,err := buildProjectClient(c,projectPath(c.ProjectID)+"/search","audit.project-activity.read")
	if err != nil || api == nil { return nil,err }
	return func(ctx context.Context,p entity.PageRequest)(*sdk.ProjectActivityPage,error) {
		p,ok := p.Normalize()
		if !ok { return nil,errors.New("invalid pagination") }
		result,response,err := api.DefaultAPI.SearchProjectActivities(ctx,c.ProjectID).ProjectActivitySearchInput(sdk.ProjectActivitySearchInput{PageNumber:int32(p.PageNumber),RowSize:int32(p.RowSize)}).Execute()
		if response != nil && response.Body != nil { defer response.Body.Close() }
		if err != nil || response == nil || response.StatusCode != http.StatusOK || result == nil || !result.Success {
			return nil,errors.New("central audit unavailable")
		}
		page := result.Data
		if page.PageNumber != int32(p.PageNumber) || page.RowSize != int32(p.RowSize) || len(page.Records)>p.RowSize {
			return nil,errors.New("invalid project activity page")
		}
		for _,record := range page.Records {
			if record.ProjectId != c.ProjectID { return nil,errors.New("project activity ownership mismatch") }
		}
		return &page,nil
	},nil
}
