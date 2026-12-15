package apppkg

import (
	"context"
	"strings"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/module/domainsite"
	"xr-game-server/module/officialsitedeploy"
)

func renameAppPkgOfficialSiteDeploy(oldName, newName string) {
	oldName = strings.TrimSpace(oldName)
	newName = strings.TrimSpace(newName)
	if oldName == "" || newName == "" || oldName == newName {
		return
	}
	row := cfgdao.GetAppPkgOfficialSiteDeployCfg(oldName)
	if row == nil {
		return
	}
	copied := *row
	copied.PackageName = newName
	copied.UpdatedAt = time.Now()
	if err := cfgdao.SaveAppPkgOfficialSiteDeployCfg(&copied); err != nil {
		return
	}
	_ = cfgdao.DeleteAppPkgOfficialSiteDeployCfgByPackageName(oldName)
	if strings.TrimSpace(copied.Domain) != "" && strings.TrimSpace(copied.DeployPath) != "" {
		_, _ = domainsite.SaveStaticSiteMapping(context.Background(),
			officialsitedeploy.AppPkgOfficialSiteSiteKey(newName),
			"/web-apk/"+newName,
			strings.TrimSpace(copied.Domain),
			strings.TrimSpace(copied.DeployPath),
		)
	}
}