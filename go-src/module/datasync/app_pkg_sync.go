package datasync

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/datasyncdto"
	"xr-game-server/entity"
	userentity "xr-game-server/entity/user"
	"xr-game-server/module/apppkg"
	"xr-game-server/module/officialsitedeploy"
	"xr-game-server/module/shareappdownload"
)

func SyncAppPkg(_ context.Context, req *datasyncdto.SyncAppPkgReq) (*datasyncdto.SyncBatchRes, error) {
	if req == nil || len(req.IDs) == 0 {
		return nil, errInvalidParam()
	}
	payload := buildReceiveAppPkgPayload(req.IDs)
	if len(payload.AppPkgs) == 0 {
		return nil, errInvalidParam()
	}
	var receiveRes datasyncdto.ReceiveBatchRes
	if err := postSyncReceive("/dataSync/receiveAppPkg", payload, &receiveRes); err != nil {
		return nil, err
	}
	return &datasyncdto.SyncBatchRes{
		Success:  receiveRes.Success,
		RowCount: receiveRes.RowCount,
		Message:  fmt.Sprintf("已同步 %d 条 App 包及关联配置", receiveRes.RowCount),
	}, nil
}

func ReceiveAppPkg(ctx context.Context, req *datasyncdto.ReceiveAppPkgReq) (*datasyncdto.ReceiveBatchRes, error) {
	if req == nil {
		return nil, errInvalidParam()
	}
	rowCount := 0
	for _, row := range req.AppPkgs {
		if row == nil || row.ID == 0 || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		if _, err := g.DB().Model(string(entity.TbAppPkg)).Save(row); err != nil {
			return nil, fmt.Errorf("save app pkg id=%d: %w", row.ID, err)
		}
		rowCount++
	}
	var err error
	var n int
	n, err = saveAppPkgPrivacyPolicies(req.PrivacyPolicies)
	if err != nil {
		return nil, err
	}
	rowCount += n
	n, err = saveAppPkgEntries(req.Entries)
	if err != nil {
		return nil, err
	}
	rowCount += n
	n, err = saveAppPkgThirdPayVisibilities(req.ThirdPayVisibilities)
	if err != nil {
		return nil, err
	}
	rowCount += n
	n, err = saveAppPkgGooglePlayOrderVerifies(req.GooglePlayOrderVerifies)
	if err != nil {
		return nil, err
	}
	rowCount += n
	n, err = saveAppPkgShareDownloadCfgs(req.ShareDownloadCfgs)
	if err != nil {
		return nil, err
	}
	rowCount += n
	for _, row := range req.OfficialSiteDeploys {
		if row == nil || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		domain := strings.TrimSpace(row.Domain)
		deployPath := strings.TrimSpace(row.DeployPath)
		if domain == "" || deployPath == "" {
			continue
		}
		if err := officialsitedeploy.SaveAppPkgOfficialSiteDeployCfg(ctx, row.PackageName, domain, deployPath); err != nil {
			return nil, fmt.Errorf("save app pkg official site package=%s: %w", row.PackageName, err)
		}
		rowCount++
	}
	apppkg.ReloadMemoryAfterSync()
	shareappdownload.ReloadShareDownloadMemory()
	return &datasyncdto.ReceiveBatchRes{Success: true, RowCount: rowCount}, nil
}

func buildReceiveAppPkgPayload(ids []uint64) *datasyncdto.ReceiveAppPkgReq {
	rows := cfgdao.GetAppPkgsByIDs(ids)
	payload := &datasyncdto.ReceiveAppPkgReq{
		AppPkgs: make([]*entity.AppPkg, 0, len(rows)),
	}
	seenPkg := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		if row == nil || row.ID == 0 {
			continue
		}
		pkg := strings.TrimSpace(row.PackageName)
		if pkg == "" {
			continue
		}
		payload.AppPkgs = append(payload.AppPkgs, row)
		if _, ok := seenPkg[pkg]; ok {
			continue
		}
		seenPkg[pkg] = struct{}{}
		if row := cfgdao.GetAppPkgPrivacyPolicyByPackageName(pkg); row != nil {
			payload.PrivacyPolicies = append(payload.PrivacyPolicies, row)
		}
		if row := cfgdao.GetAppPkgEntryByPackageName(pkg); row != nil {
			payload.Entries = append(payload.Entries, row)
		}
		if row := cfgdao.GetAppPkgThirdPayVisibilityByPackageName(pkg); row != nil {
			payload.ThirdPayVisibilities = append(payload.ThirdPayVisibilities, row)
		}
		if row := cfgdao.GetAppPkgGooglePlayOrderVerifyByPackageName(pkg); row != nil {
			payload.GooglePlayOrderVerifies = append(payload.GooglePlayOrderVerifies, row)
		}
		if row := cfgdao.GetAppPkgOfficialSiteDeployCfg(pkg); row != nil {
			payload.OfficialSiteDeploys = append(payload.OfficialSiteDeploys, row)
		}
		if row := cfgdao.LoadShareAppDownloadCfgByPackageName(pkg); row != nil {
			payload.ShareDownloadCfgs = append(payload.ShareDownloadCfgs, row)
		}
	}
	return payload
}

func saveAppPkgPrivacyPolicies(rows []*entity.AppPkgPrivacyPolicyCfg) (int, error) {
	rowCount := 0
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		if err := cfgdao.SaveAppPkgPrivacyPolicy(row); err != nil {
			return rowCount, fmt.Errorf("save app pkg privacy package=%s: %w", row.PackageName, err)
		}
		rowCount++
	}
	return rowCount, nil
}

func saveAppPkgEntries(rows []*entity.AppPkgEntryCfg) (int, error) {
	rowCount := 0
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		if err := cfgdao.SaveAppPkgEntry(row); err != nil {
			return rowCount, fmt.Errorf("save app pkg entry package=%s: %w", row.PackageName, err)
		}
		rowCount++
	}
	return rowCount, nil
}

func saveAppPkgThirdPayVisibilities(rows []*entity.AppPkgThirdPayVisibilityCfg) (int, error) {
	rowCount := 0
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		if err := cfgdao.SaveAppPkgThirdPayVisibility(row); err != nil {
			return rowCount, fmt.Errorf("save app pkg third pay package=%s: %w", row.PackageName, err)
		}
		rowCount++
	}
	return rowCount, nil
}

func saveAppPkgGooglePlayOrderVerifies(rows []*entity.AppPkgGooglePlayOrderVerifyCfg) (int, error) {
	rowCount := 0
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		if err := cfgdao.SaveAppPkgGooglePlayOrderVerify(row); err != nil {
			return rowCount, fmt.Errorf("save app pkg google play verify package=%s: %w", row.PackageName, err)
		}
		rowCount++
	}
	return rowCount, nil
}

func saveAppPkgShareDownloadCfgs(rows []*userentity.ShareAppDownloadCfg) (int, error) {
	rowCount := 0
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		if err := cfgdao.SaveShareAppDownloadCfg(row); err != nil {
			return rowCount, fmt.Errorf("save share download package=%s: %w", row.PackageName, err)
		}
		rowCount++
	}
	return rowCount, nil
}