package cfgdao

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/entity"
)

func CreateAppPkg(row *entity.AppPkg) error {
	_, err := g.DB().Model(string(entity.TbAppPkg)).Save(row)
	return err
}

func UpdateAppPkg(row *entity.AppPkg) error {
	return CreateAppPkg(row)
}

func DeleteAppPkg(id uint64) error {
	_, err := g.DB().Model(string(entity.TbAppPkg)).WherePri(id).Delete()
	return err
}

func GetAllAppPkgPrivacyPolicy() []*entity.AppPkgPrivacyPolicyCfg {
	var rows []*entity.AppPkgPrivacyPolicyCfg
	_ = g.DB().Model(string(entity.TbAppPkgPrivacyPolicy)).Order("package_name asc").Scan(&rows)
	return rows
}

func SaveAppPkgPrivacyPolicy(row *entity.AppPkgPrivacyPolicyCfg) error {
	_, err := g.DB().Model(string(entity.TbAppPkgPrivacyPolicy)).Save(row)
	return err
}

func DeleteAppPkgPrivacyPolicyByPackageName(packageName string) error {
	_, err := g.DB().Model(string(entity.TbAppPkgPrivacyPolicy)).Where("package_name", packageName).Delete()
	return err
}

func GetAllAppPkgEntry() []*entity.AppPkgEntryCfg {
	var rows []*entity.AppPkgEntryCfg
	_ = g.DB().Model(string(entity.TbAppPkgEntry)).Order("package_name asc").Scan(&rows)
	return rows
}

func SaveAppPkgEntry(row *entity.AppPkgEntryCfg) error {
	_, err := g.DB().Model(string(entity.TbAppPkgEntry)).Save(row)
	return err
}

func DeleteAppPkgEntryByPackageName(packageName string) error {
	_, err := g.DB().Model(string(entity.TbAppPkgEntry)).Where("package_name", packageName).Delete()
	return err
}

func GetAppPkgOfficialSiteDeployCfg(packageName string) *entity.AppPkgOfficialSiteDeployCfg {
	var row entity.AppPkgOfficialSiteDeployCfg
	if err := g.DB().Model(string(entity.TbAppPkgOfficialSiteDeployCfg)).Where("package_name", packageName).Scan(&row); err != nil || row.PackageName == "" {
		return nil
	}
	return &row
}

func SaveAppPkgOfficialSiteDeployCfg(row *entity.AppPkgOfficialSiteDeployCfg) error {
	if row == nil || strings.TrimSpace(row.PackageName) == "" {
		return nil
	}
	_, err := g.DB().Model(string(entity.TbAppPkgOfficialSiteDeployCfg)).Save(row)
	return err
}

func DeleteAppPkgOfficialSiteDeployCfgByPackageName(packageName string) error {
	_, err := g.DB().Model(string(entity.TbAppPkgOfficialSiteDeployCfg)).Where("package_name", packageName).Delete()
	return err
}

func GetAllAppPkg() []*entity.AppPkg {
	var rows []*entity.AppPkg
	_ = g.DB().Model(string(entity.TbAppPkg)).Order("id desc").Scan(&rows)
	return rows
}
