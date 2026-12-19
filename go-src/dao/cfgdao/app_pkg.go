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

func GetAllAppPkgThirdPayVisibility() []*entity.AppPkgThirdPayVisibilityCfg {
	var rows []*entity.AppPkgThirdPayVisibilityCfg
	_ = g.DB().Model(string(entity.TbAppPkgThirdPayVisibility)).Order("package_name asc").Scan(&rows)
	return rows
}

func SaveAppPkgThirdPayVisibility(row *entity.AppPkgThirdPayVisibilityCfg) error {
	_, err := g.DB().Model(string(entity.TbAppPkgThirdPayVisibility)).Save(row)
	return err
}

func DeleteAppPkgThirdPayVisibilityByPackageName(packageName string) error {
	_, err := g.DB().Model(string(entity.TbAppPkgThirdPayVisibility)).Where("package_name", packageName).Delete()
	return err
}

func GetAllAppPkgGooglePlayOrderVerify() []*entity.AppPkgGooglePlayOrderVerifyCfg {
	var rows []*entity.AppPkgGooglePlayOrderVerifyCfg
	_ = g.DB().Model(string(entity.TbAppPkgGooglePlayOrderVerify)).Order("package_name asc").Scan(&rows)
	return rows
}

func SaveAppPkgGooglePlayOrderVerify(row *entity.AppPkgGooglePlayOrderVerifyCfg) error {
	_, err := g.DB().Model(string(entity.TbAppPkgGooglePlayOrderVerify)).Save(row)
	return err
}

func DeleteAppPkgGooglePlayOrderVerifyByPackageName(packageName string) error {
	_, err := g.DB().Model(string(entity.TbAppPkgGooglePlayOrderVerify)).Where("package_name", packageName).Delete()
	return err
}

func GetAppPkgOfficialSiteDeployCfg(packageName string) *entity.AppPkgOfficialSiteDeployCfg {
	var row entity.AppPkgOfficialSiteDeployCfg
	if err := g.DB().Model(string(entity.TbAppPkgOfficialSiteDeployCfg)).Where("package_name", packageName).Scan(&row); err != nil || row.PackageName == "" {
		return nil
	}
	return &row
}

// GetAppPkgOfficialSiteDeployCfgByDomain 查使用该域名的 App 包官网配置(排除 excludePackage).
func GetAppPkgOfficialSiteDeployCfgByDomain(domain, excludePackage string) *entity.AppPkgOfficialSiteDeployCfg {
	domain = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	if domain == "" {
		return nil
	}
	var row entity.AppPkgOfficialSiteDeployCfg
	model := g.DB().Model(string(entity.TbAppPkgOfficialSiteDeployCfg)).
		Where("LOWER(domain) = ?", domain)
	if pkg := strings.TrimSpace(excludePackage); pkg != "" {
		model = model.Where("package_name <> ?", pkg)
	}
	if err := model.Limit(1).Scan(&row); err != nil || row.PackageName == "" {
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

func GetAppPkgsByIDs(ids []uint64) []*entity.AppPkg {
	if len(ids) == 0 {
		return nil
	}
	var rows []*entity.AppPkg
	_ = g.DB().Model(string(entity.TbAppPkg)).WhereIn("id", ids).Scan(&rows)
	return rows
}

func GetAppPkgPrivacyPolicyByPackageName(packageName string) *entity.AppPkgPrivacyPolicyCfg {
	packageName = strings.TrimSpace(packageName)
	if packageName == "" {
		return nil
	}
	var row entity.AppPkgPrivacyPolicyCfg
	if err := g.DB().Model(string(entity.TbAppPkgPrivacyPolicy)).Where("package_name", packageName).Scan(&row); err != nil || row.PackageName == "" {
		return nil
	}
	return &row
}

func GetAppPkgEntryByPackageName(packageName string) *entity.AppPkgEntryCfg {
	packageName = strings.TrimSpace(packageName)
	if packageName == "" {
		return nil
	}
	var row entity.AppPkgEntryCfg
	if err := g.DB().Model(string(entity.TbAppPkgEntry)).Where("package_name", packageName).Scan(&row); err != nil || row.PackageName == "" {
		return nil
	}
	return &row
}

func GetAppPkgThirdPayVisibilityByPackageName(packageName string) *entity.AppPkgThirdPayVisibilityCfg {
	packageName = strings.TrimSpace(packageName)
	if packageName == "" {
		return nil
	}
	var row entity.AppPkgThirdPayVisibilityCfg
	if err := g.DB().Model(string(entity.TbAppPkgThirdPayVisibility)).Where("package_name", packageName).Scan(&row); err != nil || row.PackageName == "" {
		return nil
	}
	return &row
}

func GetAppPkgGooglePlayOrderVerifyByPackageName(packageName string) *entity.AppPkgGooglePlayOrderVerifyCfg {
	packageName = strings.TrimSpace(packageName)
	if packageName == "" {
		return nil
	}
	var row entity.AppPkgGooglePlayOrderVerifyCfg
	if err := g.DB().Model(string(entity.TbAppPkgGooglePlayOrderVerify)).Where("package_name", packageName).Scan(&row); err != nil || row.PackageName == "" {
		return nil
	}
	return &row
}
