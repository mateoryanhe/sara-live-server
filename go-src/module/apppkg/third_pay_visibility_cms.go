package apppkg

import (
	"context"
	"strings"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/entity"
	"xr-game-server/errercode"
)

func GetAppPkgThirdPayVisibility(_ context.Context, req *apppkgdto.GetAppPkgThirdPayVisibilityReq) (*apppkgdto.GetAppPkgThirdPayVisibilityRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	defaultAndroid, defaultH5 := GlobalThirdPayVisibility()
	res := &apppkgdto.GetAppPkgThirdPayVisibilityRes{
		PackageName: packageName,
		DefaultCfg: &apppkgdto.AppPkgThirdPayVisibilityItem{
			TVisable:   defaultAndroid,
			TH5Visable: defaultH5,
		},
	}
	if row := PackageThirdPayVisibilityByName(packageName); row != nil {
		res.Cfg = &apppkgdto.AppPkgThirdPayVisibilityItem{
			PackageName: packageName,
			TVisable:    row.TVisable,
			TH5Visable:  row.TH5Visable,
			Configured:  true,
		}
	}
	return res, nil
}

func SaveAppPkgThirdPayVisibility(_ context.Context, req *apppkgdto.SaveAppPkgThirdPayVisibilityReq) (*apppkgdto.SaveAppPkgThirdPayVisibilityRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	if req.UseGlobal {
		_ = cfgdao.DeleteAppPkgThirdPayVisibilityByPackageName(packageName)
		reloadPkgThirdPayVisibilityMemory()
		return &apppkgdto.SaveAppPkgThirdPayVisibilityRes{Success: true}, nil
	}
	now := time.Now()
	row := &entity.AppPkgThirdPayVisibilityCfg{
		PackageName: packageName,
		TVisable:    req.TVisable,
		TH5Visable:  req.TH5Visable,
		UpdatedAt:   now,
	}
	if existing := packageThirdPayVisibilityRow(packageName); existing != nil && !existing.CreatedAt.IsZero() {
		row.CreatedAt = existing.CreatedAt
	} else {
		row.CreatedAt = now
	}
	if err := cfgdao.SaveAppPkgThirdPayVisibility(row); err != nil {
		return nil, err
	}
	reloadPkgThirdPayVisibilityMemory()
	return &apppkgdto.SaveAppPkgThirdPayVisibilityRes{Success: true}, nil
}