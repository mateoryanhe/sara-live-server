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

func GetAppPkgGooglePlayOrderVerify(_ context.Context, req *apppkgdto.GetAppPkgGooglePlayOrderVerifyReq) (*apppkgdto.GetAppPkgGooglePlayOrderVerifyRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	res := &apppkgdto.GetAppPkgGooglePlayOrderVerifyRes{
		PackageName: packageName,
		DefaultCfg: &apppkgdto.AppPkgGooglePlayOrderVerifyItem{
			VerifyEnabled: true,
		},
	}
	if row := PackageGooglePlayOrderVerifyByName(packageName); row != nil {
		res.Cfg = &apppkgdto.AppPkgGooglePlayOrderVerifyItem{
			PackageName:   packageName,
			VerifyEnabled: row.VerifyEnabled,
			Configured:    true,
		}
	}
	return res, nil
}

func SaveAppPkgGooglePlayOrderVerify(_ context.Context, req *apppkgdto.SaveAppPkgGooglePlayOrderVerifyReq) (*apppkgdto.SaveAppPkgGooglePlayOrderVerifyRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	if req.UseGlobal {
		_ = cfgdao.DeleteAppPkgGooglePlayOrderVerifyByPackageName(packageName)
		reloadPkgGooglePlayOrderVerifyMemory()
		return &apppkgdto.SaveAppPkgGooglePlayOrderVerifyRes{Success: true}, nil
	}
	now := time.Now()
	row := &entity.AppPkgGooglePlayOrderVerifyCfg{
		PackageName:   packageName,
		VerifyEnabled: req.VerifyEnabled,
		UpdatedAt:     now,
	}
	if existing := packageGooglePlayOrderVerifyRow(packageName); existing != nil && !existing.CreatedAt.IsZero() {
		row.CreatedAt = existing.CreatedAt
	} else {
		row.CreatedAt = now
	}
	if err := cfgdao.SaveAppPkgGooglePlayOrderVerify(row); err != nil {
		return nil, err
	}
	reloadPkgGooglePlayOrderVerifyMemory()
	return &apppkgdto.SaveAppPkgGooglePlayOrderVerifyRes{Success: true}, nil
}