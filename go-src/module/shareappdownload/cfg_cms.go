package shareappdownload

import (
	"context"
	"strconv"
	"strings"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/shareappdownloaddto"
	"xr-game-server/entity/user"
	"xr-game-server/errercode"
)

func normalizeCMSPackageName(packageName string) string {
	return strings.TrimSpace(packageName)
}

func ensureShareAppDownloadPackageExists(packageName string) error {
	packageName = normalizeCMSPackageName(packageName)
	if packageName == "" {
		return nil
	}
	for _, row := range cfgdao.GetAllAppPkg() {
		if row != nil && strings.TrimSpace(row.PackageName) == packageName {
			return nil
		}
	}
	return errercode.CreateCode(errercode.AppPkgNonExist)
}

func fillShareCfgReadonlyFields(item *shareappdownloaddto.ShareAppDownloadCfgItem, packageName string) {
	if item == nil {
		return
	}
	item.PackageName = normalizeCMSPackageName(packageName)
	item.DownloadUrl = GetDownloadUrlForPackage(packageName)
	item.ShortUrl = GetApkShortUrlForPackage(packageName)
	item.PreviewShareCode = BuildPreviewShareCodeForPackage(packageName)
}

func GetShareAppDownloadCfg(_ context.Context, req *shareappdownloaddto.GetShareAppDownloadCfgReq) (*shareappdownloaddto.GetShareAppDownloadCfgRes, error) {
	pkg := ""
	if req != nil {
		pkg = normalizeCMSPackageName(req.PackageName)
	}
	if err := ensureShareAppDownloadPackageExists(pkg); err != nil {
		return nil, err
	}
	row := cfgdao.LoadShareAppDownloadCfgByPackageName(pkg)
	item := toCfgItem(row, pkg)
	if item == nil {
		item = &shareappdownloaddto.ShareAppDownloadCfgItem{ID: "0", PackageName: pkg}
	}
	fillShareCfgReadonlyFields(item, pkg)

	defaultRow := cfgdao.LoadShareAppDownloadCfg()
	var defaultItem *shareappdownloaddto.ShareAppDownloadCfgItem
	if pkg != "" && defaultRow != nil {
		defaultItem = toCfgItem(defaultRow, "")
		if defaultItem != nil {
			fillShareCfgReadonlyFields(defaultItem, "")
		}
	}
	return &shareappdownloaddto.GetShareAppDownloadCfgRes{
		PackageName: pkg,
		Cfg:         item,
		DefaultCfg:  defaultItem,
	}, nil
}

func SaveShareAppDownloadCfg(_ context.Context, req *shareappdownloaddto.SaveShareAppDownloadCfgReq) (*shareappdownloaddto.SaveShareAppDownloadCfgRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	pkg := normalizeCMSPackageName(req.PackageName)
	if err := ensureShareAppDownloadPackageExists(pkg); err != nil {
		return nil, err
	}
	shareText := strings.TrimSpace(req.ShareText)

	existing := cfgdao.LoadShareAppDownloadCfgByPackageName(pkg)
	row := &entity.ShareAppDownloadCfg{
		PackageName: pkg,
		ShareText:   shareText,
	}
	if existing != nil {
		row.DownloadUrl = existing.DownloadUrl
	}
	if req.ID > 0 {
		if existing == nil || existing.ID != req.ID {
			return nil, errercode.CreateCode(errercode.InvalidParam)
		}
		row.ID = req.ID
		row.CreatedAt = existing.CreatedAt
	} else if existing != nil {
		row.ID = existing.ID
		row.CreatedAt = existing.CreatedAt
	}
	row.UpdatedAt = time.Now()
	if row.CreatedAt.IsZero() {
		row.CreatedAt = row.UpdatedAt
	}
	if err := cfgdao.SaveShareAppDownloadCfg(row); err != nil {
		return nil, err
	}
	reloadCfgMemory()
	return &shareappdownloaddto.SaveShareAppDownloadCfgRes{
		Success: true,
		ID:      strconv.FormatUint(row.ID, 10),
	}, nil
}

func toCfgItem(cfg *entity.ShareAppDownloadCfg, packageName string) *shareappdownloaddto.ShareAppDownloadCfgItem {
	if cfg == nil || cfg.ID == 0 {
		return nil
	}
	pkg := strings.TrimSpace(cfg.PackageName)
	if packageName != "" {
		pkg = normalizeCMSPackageName(packageName)
	}
	return &shareappdownloaddto.ShareAppDownloadCfgItem{
		ID:          strconv.FormatUint(cfg.ID, 10),
		PackageName: pkg,
		ShareText:   strings.TrimSpace(cfg.ShareText),
		CreatedAt:   formatTime(cfg.CreatedAt),
		UpdatedAt:   formatTime(cfg.UpdatedAt),
	}
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}