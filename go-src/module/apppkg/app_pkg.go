package apppkg

import (
	"context"
	"strconv"
	"strings"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/entity"
	"xr-game-server/errercode"
	"xr-game-server/module/officialsitedeploy"
	"xr-game-server/module/shareappdownload"
)

func GetList(_ context.Context, req *apppkgdto.AppPkgListReq) (*httpserver.CMSQueryResp, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	total, list := queryAppPkgListFromMemory(req)
	return httpserver.NewCMSQueryResp(total, list), nil
}

func applyAttributionFields(row *entity.AppPkg, enabled bool, provider, devKey, appId string) {
	row.AttributionEnabled = enabled
	row.AttributionProvider = strings.TrimSpace(provider)
	row.AppsFlyerDevKey = strings.TrimSpace(devKey)
	row.AppsFlyerAppId = strings.TrimSpace(appId)
}

func Create(_ context.Context, req *apppkgdto.CreateAppPkgReq) (*apppkgdto.CreateAppPkgRes, error) {
	packageName := strings.TrimSpace(req.PackageName)
	if packageName == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if findAppPkgByPackageNameFromMemory(packageName, 0) != nil {
		return nil, errercode.CreateCode(errercode.AppPkgExist)
	}
	row := &entity.AppPkg{
		PackageName:      packageName,
		Remark:           strings.TrimSpace(req.Remark),
		RiskCheckEnabled: req.RiskCheckEnabled,
	}
	applyAttributionFields(row, req.AttributionEnabled, req.AttributionProvider, req.AppsFlyerDevKey, req.AppsFlyerAppId)
	if err := cfgdao.CreateAppPkg(row); err != nil {
		return nil, err
	}
	reloadAppPkgMemory()
	return &apppkgdto.CreateAppPkgRes{ID: strconv.FormatUint(row.ID, 10)}, nil
}

func Update(_ context.Context, req *apppkgdto.UpdateAppPkgReq) (*apppkgdto.UpdateAppPkgRes, error) {
	row := getAppPkgByIDFromMemory(req.ID)
	if row == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if packageName == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if existing := findAppPkgByPackageNameFromMemory(packageName, req.ID); existing != nil {
		return nil, errercode.CreateCode(errercode.AppPkgExist)
	}
	oldPackageName := row.PackageName
	updated := *row
	updated.PackageName = packageName
	updated.Remark = strings.TrimSpace(req.Remark)
	updated.RiskCheckEnabled = req.RiskCheckEnabled
	if err := cfgdao.UpdateAppPkg(&updated); err != nil {
		return nil, err
	}
	if oldPackageName != packageName {
		renameAppPkgPrivacyPolicy(oldPackageName, packageName)
		renameAppPkgEntry(oldPackageName, packageName)
		renameAppPkgOfficialSiteDeploy(oldPackageName, packageName)
		renameAppPkgThirdPayVisibility(oldPackageName, packageName)
		renameAppPkgGooglePlayOrderVerify(oldPackageName, packageName)
		_ = cfgdao.RenameShareAppDownloadCfgPackage(oldPackageName, packageName)
	}
	reloadAppPkgMemory()
	return &apppkgdto.UpdateAppPkgRes{Success: true}, nil
}

func GetAttribution(_ context.Context, req *apppkgdto.GetAppPkgAttributionReq) (*apppkgdto.GetAppPkgAttributionRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	row := findAppPkgByPackageNameFromMemory(strings.TrimSpace(req.PackageName), 0)
	if row == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	return &apppkgdto.GetAppPkgAttributionRes{Pkg: toAppPkgListRes(row)}, nil
}

func SaveAttribution(_ context.Context, req *apppkgdto.SaveAppPkgAttributionReq) (*apppkgdto.SaveAppPkgAttributionRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	row := findAppPkgByPackageNameFromMemory(strings.TrimSpace(req.PackageName), 0)
	if row == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	updated := *row
	applyAttributionFields(&updated, req.AttributionEnabled, req.AttributionProvider, req.AppsFlyerDevKey, req.AppsFlyerAppId)
	if err := cfgdao.UpdateAppPkg(&updated); err != nil {
		return nil, err
	}
	reloadAppPkgMemory()
	return &apppkgdto.SaveAppPkgAttributionRes{Success: true}, nil
}

func Delete(ctx context.Context, req *apppkgdto.DeleteAppPkgReq) (*apppkgdto.DeleteAppPkgRes, error) {
	row := getAppPkgByIDFromMemory(req.ID)
	if row == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	if err := cfgdao.DeleteAppPkg(req.ID); err != nil {
		return nil, err
	}
	_ = cfgdao.DeleteAppPkgPrivacyPolicyByPackageName(row.PackageName)
	_ = cfgdao.DeleteAppPkgEntryByPackageName(row.PackageName)
	_ = cfgdao.DeleteAppPkgThirdPayVisibilityByPackageName(row.PackageName)
	_ = cfgdao.DeleteAppPkgGooglePlayOrderVerifyByPackageName(row.PackageName)
	_ = cfgdao.DeleteAppPkgOfficialSiteDeployCfgByPackageName(row.PackageName)
	_ = officialsitedeploy.DeleteAppPkgOfficialSiteRuntimeMapping(ctx, row.PackageName)
	_ = cfgdao.DeleteShareAppDownloadCfgByPackageName(row.PackageName)
	shareappdownload.ReloadShareDownloadMemory()
	reloadAppPkgMemory()
	reloadPkgPrivacyMemory()
	reloadPkgEntryMemory()
	reloadPkgThirdPayVisibilityMemory()
	reloadPkgGooglePlayOrderVerifyMemory()
	return &apppkgdto.DeleteAppPkgRes{Success: true}, nil
}
