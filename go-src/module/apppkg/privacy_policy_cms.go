package apppkg

import (
	"context"
	"strconv"
	"strings"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/entity"
	userentity "xr-game-server/entity/user"
	"xr-game-server/errercode"
)

func GetAppPkgPrivacyPolicy(_ context.Context, req *apppkgdto.GetAppPkgPrivacyPolicyReq) (*apppkgdto.GetAppPkgPrivacyPolicyRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	return &apppkgdto.GetAppPkgPrivacyPolicyRes{
		PackageName: packageName,
		Cfg:         toAppPkgPrivacyItem(pkgPrivacyByName(packageName)),
		DefaultCfg:  toDefaultPrivacyItem(cfgdao.LoadPrivacyPolicyCfg()),
	}, nil
}

func SaveAppPkgPrivacyPolicy(_ context.Context, req *apppkgdto.SaveAppPkgPrivacyPolicyReq) (*apppkgdto.SaveAppPkgPrivacyPolicyRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	apiBase, err := normalizePkgAPIBase(req.ApiBase)
	if err != nil {
		return nil, err
	}
	resolveBase := apiBase
	if resolveBase == "" {
		if global := cfgdao.LoadPrivacyPolicyCfg(); global != nil {
			resolveBase = strings.TrimSpace(global.ApiBase)
		}
	}
	resolve := func(raw string) (string, error) {
		return resolvePkgPolicyURL(resolveBase, raw)
	}
	privacyURL, err := resolve(req.PrivacyPolicyUrl)
	if err != nil {
		return nil, err
	}
	termsURL, err := resolve(req.TermsOfServiceUrl)
	if err != nil {
		return nil, err
	}
	creatorURL, err := resolve(req.CreatorTermsUrl)
	if err != nil {
		return nil, err
	}
	roomURL, err := resolve(req.RoomOwnerTermsUrl)
	if err != nil {
		return nil, err
	}
	vipURL, err := resolve(req.VipDescUrl)
	if err != nil {
		return nil, err
	}
	aboutURL, err := resolve(req.AboutSiteUrl)
	if err != nil {
		return nil, err
	}
	safetyURL, err := resolve(req.SafetyCenterUrl)
	if err != nil {
		return nil, err
	}

	existing := pkgPrivacyByName(packageName)
	row := &entity.AppPkgPrivacyPolicyCfg{
		PackageName:       packageName,
		ApiBase:           apiBase,
		PrivacyPolicyUrl:  privacyURL,
		TermsOfServiceUrl: termsURL,
		CreatorTermsUrl:   creatorURL,
		RoomOwnerTermsUrl: roomURL,
		VipDescUrl:        vipURL,
		AboutSiteUrl:      aboutURL,
		SafetyCenterUrl:   safetyURL,
	}
	if existing != nil {
		row.CreatedAt = existing.CreatedAt
	}
	now := time.Now()
	if row.CreatedAt.IsZero() {
		row.CreatedAt = now
	}
	row.UpdatedAt = now
	if err := cfgdao.SaveAppPkgPrivacyPolicy(row); err != nil {
		return nil, err
	}
	reloadPkgPrivacyMemory()
	return &apppkgdto.SaveAppPkgPrivacyPolicyRes{
		Success: true,
		ID:      packageName,
	}, nil
}

func renameAppPkgPrivacyPolicy(oldName, newName string) {
	row := pkgPrivacyByName(oldName)
	if row == nil || oldName == newName {
		return
	}
	copied := *row
	copied.PackageName = newName
	copied.UpdatedAt = time.Now()
	if err := cfgdao.SaveAppPkgPrivacyPolicy(&copied); err != nil {
		return
	}
	_ = cfgdao.DeleteAppPkgPrivacyPolicyByPackageName(oldName)
	reloadPkgPrivacyMemory()
}

func toAppPkgPrivacyItem(row *entity.AppPkgPrivacyPolicyCfg) *apppkgdto.AppPkgPrivacyPolicyItem {
	if row == nil || strings.TrimSpace(row.PackageName) == "" {
		return nil
	}
	apiBase := strings.TrimRight(strings.TrimSpace(row.ApiBase), "/")
	return &apppkgdto.AppPkgPrivacyPolicyItem{
		ID:                row.PackageName,
		PackageName:       row.PackageName,
		ApiBase:           apiBase,
		PrivacyPolicyUrl:  stripPkgAPIBase(apiBase, row.PrivacyPolicyUrl),
		TermsOfServiceUrl: stripPkgAPIBase(apiBase, row.TermsOfServiceUrl),
		CreatorTermsUrl:   stripPkgAPIBase(apiBase, row.CreatorTermsUrl),
		RoomOwnerTermsUrl: stripPkgAPIBase(apiBase, row.RoomOwnerTermsUrl),
		VipDescUrl:        stripPkgAPIBase(apiBase, row.VipDescUrl),
		AboutSiteUrl:      stripPkgAPIBase(apiBase, row.AboutSiteUrl),
		SafetyCenterUrl:   stripPkgAPIBase(apiBase, row.SafetyCenterUrl),
		CreatedAt:         row.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         row.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func toDefaultPrivacyItem(row *userentity.PrivacyPolicyCfg) *apppkgdto.AppPkgPrivacyPolicyItem {
	if row == nil || row.ID == 0 {
		return nil
	}
	apiBase := strings.TrimRight(strings.TrimSpace(row.ApiBase), "/")
	return &apppkgdto.AppPkgPrivacyPolicyItem{
		ID:                strconv.FormatUint(row.ID, 10),
		ApiBase:           apiBase,
		PrivacyPolicyUrl:  stripPkgAPIBase(apiBase, row.PrivacyPolicyUrl),
		TermsOfServiceUrl: stripPkgAPIBase(apiBase, row.TermsOfServiceUrl),
		CreatorTermsUrl:   stripPkgAPIBase(apiBase, row.CreatorTermsUrl),
		RoomOwnerTermsUrl: stripPkgAPIBase(apiBase, row.RoomOwnerTermsUrl),
		VipDescUrl:        stripPkgAPIBase(apiBase, row.VipDescUrl),
		AboutSiteUrl:      stripPkgAPIBase(apiBase, row.AboutSiteUrl),
		SafetyCenterUrl:   stripPkgAPIBase(apiBase, row.SafetyCenterUrl),
		CreatedAt:         row.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         row.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func normalizePkgAPIBase(raw string) (string, error) {
	base := strings.TrimSpace(raw)
	if base == "" {
		return "", nil
	}
	base = strings.TrimRight(base, "/")
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		return "", errercode.CreateCode(errercode.InvalidParam)
	}
	return base, nil
}

func resolvePkgPolicyURL(apiBase, raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return value, nil
	}
	base, err := normalizePkgAPIBase(apiBase)
	if err != nil {
		return "", err
	}
	if base == "" {
		return "", errercode.CreateCode(errercode.InvalidParam)
	}
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}
	return base + value, nil
}

func stripPkgAPIBase(apiBase, full string) string {
	value := strings.TrimSpace(full)
	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	if value == "" || base == "" {
		return value
	}
	prefix := base + "/"
	if strings.HasPrefix(value, prefix) {
		return value[len(base):]
	}
	if value == base {
		return "/"
	}
	return value
}
