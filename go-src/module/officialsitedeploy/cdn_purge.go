package officialsitedeploy

import (
	"context"

	"xr-game-server/module/cdnpurge"
)

func applyCdnPurgeAfterZipDeploy(ctx context.Context, urlPrefix string, apply func(status, message string)) {
	if apply == nil {
		return
	}
	r := cdnpurge.TryPurgeStaticURLPrefix(ctx, urlPrefix)
	apply(r.Status, r.Message)
}