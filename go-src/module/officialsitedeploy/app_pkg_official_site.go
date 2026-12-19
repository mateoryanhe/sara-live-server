package officialsitedeploy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/cfg"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dao/domainsitedao"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/dto/officialsitedeploydto"
	"time"

	"xr-game-server/entity"
	"xr-game-server/errercode"
	"xr-game-server/module/domainsite"
)

const (
	appPkgOfficialSiteSiteKeyPrefix = "apk-os:"
	appPkgOfficialSiteURLPrefixRoot = "/web-apk/"
	defaultAppPkgOfficialSiteCDN    = "/home/ec2-user/cdn/app-pkg-official-site"
)

func AppPkgOfficialSiteSiteKey(packageName string) string {
	pkg := strings.TrimSpace(packageName)
	sum := sha256.Sum256([]byte(pkg))
	return appPkgOfficialSiteSiteKeyPrefix + hex.EncodeToString(sum[:12])
}

func appPkgOfficialSiteURLPrefix(packageName string) string {
	return appPkgOfficialSiteURLPrefixRoot + strings.TrimSpace(packageName)
}

func defaultAppPkgOfficialSiteDeployPath(packageName string) string {
	return filepath.ToSlash(filepath.Join(defaultAppPkgOfficialSiteCDN, strings.TrimSpace(packageName)))
}

func appPkgOfficialSiteTarget(packageName string) deployTarget {
	pkg := strings.TrimSpace(packageName)
	return deployTarget{
		siteKey:     AppPkgOfficialSiteSiteKey(pkg),
		prefix:      appPkgOfficialSiteURLPrefix(pkg),
		tmpPattern:  "app-pkg-official-site-*.zip",
		acceptExt:   ".zip,.apk",
		apkSubDir:   "assets",
		defaultPath: defaultAppPkgOfficialSiteDeployPath(pkg),
	}
}

func getAppPkgDeployDir(packageName string) (string, error) {
	target := appPkgOfficialSiteTarget(packageName)
	root := strings.TrimSpace(cfg.GetStaticPathRoot(target.prefix))
	if root == "" {
		row := cfgdao.GetAppPkgOfficialSiteDeployCfg(packageName)
		if row != nil && strings.TrimSpace(row.DeployPath) != "" {
			root = strings.TrimSpace(row.DeployPath)
		}
	}
	if root == "" {
		root = target.defaultPath
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", err
	}
	return root, nil
}

func ensureAppPkgExists(packageName string) error {
	packageName = strings.TrimSpace(packageName)
	for _, row := range cfgdao.GetAllAppPkg() {
		if row != nil && strings.TrimSpace(row.PackageName) == packageName {
			return nil
		}
	}
	return errercode.CreateCode(errercode.AppPkgNonExist)
}

func GetAppPkgOfficialSiteDeployInfo(ctx context.Context, packageName string) (*officialsitedeploydto.SiteDeployInfoItem, error) {
	packageName = strings.TrimSpace(packageName)
	if packageName == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if err := ensureAppPkgExists(packageName); err != nil {
		return nil, err
	}
	target := appPkgOfficialSiteTarget(packageName)
	deployPath, err := getAppPkgDeployDir(packageName)
	if err != nil {
		return nil, err
	}
	domain := ""
	if mapping := domainsitedao.GetMappingBySiteKey(target.siteKey); mapping != nil {
		domain = strings.TrimSpace(mapping.Domain)
	}
	if domain == "" {
		domain = strings.TrimSpace(cfg.GetStaticSiteDomains(target.prefix))
	}
	row := cfgdao.GetAppPkgOfficialSiteDeployCfg(packageName)
	if domain == "" && row != nil {
		domain = strings.TrimSpace(row.Domain)
	}
	return &officialsitedeploydto.SiteDeployInfoItem{
		Domain:       domain,
		UrlPrefix:    target.prefix,
		DeployPath:   deployPath,
		AcceptExt:    target.acceptExt,
		LastUploadAt: domainsite.GetLastUploadAt(ctx, target.siteKey),
	}, nil
}

func SaveAppPkgOfficialSiteDeployCfg(ctx context.Context, packageName, domain, deployPath string) error {
	packageName = strings.TrimSpace(packageName)
	domain = strings.TrimSpace(domain)
	deployPath = strings.TrimSpace(deployPath)
	if packageName == "" || domain == "" || deployPath == "" {
		return errercode.CreateCode(errercode.InvalidParam)
	}
	if err := ensureAppPkgExists(packageName); err != nil {
		return err
	}
	if err := validateAppPkgOfficialSiteDeployPath(deployPath, packageName); err != nil {
		return err
	}
	if err := assertAppPkgOfficialSiteDomainAvailable(packageName, domain); err != nil {
		return err
	}
	target := appPkgOfficialSiteTarget(packageName)
	if _, err := domainsite.SaveStaticSiteMapping(ctx, target.siteKey, target.prefix, domain, deployPath); err != nil {
		return err
	}
	nowTime := time.Now()
	row := &entity.AppPkgOfficialSiteDeployCfg{
		PackageName: packageName,
		Domain:      domain,
		DeployPath:  deployPath,
		UpdatedAt:   nowTime,
	}
	if existing := cfgdao.GetAppPkgOfficialSiteDeployCfg(packageName); existing != nil && !existing.CreatedAt.IsZero() {
		row.CreatedAt = existing.CreatedAt
	} else {
		row.CreatedAt = nowTime
	}
	return cfgdao.SaveAppPkgOfficialSiteDeployCfg(row)
}

func DeployAppPkgOfficialSiteZipFromRequest(r *ghttp.Request) (*officialsitedeploydto.DeploySiteZipRes, error) {
	if r == nil {
		return nil, errors.New("request is empty")
	}
	packageName := appPkgPackageNameFromRequest(r)
	if packageName == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if err := ensureAppPkgExists(packageName); err != nil {
		return nil, err
	}
	target := appPkgOfficialSiteTarget(packageName)
	deployDir, err := getAppPkgDeployDir(packageName)
	if err != nil {
		return nil, err
	}
	return deployZipFromMultipartReader(r, target, deployDir)
}

func InitAppPkgOfficialSiteFileUpload(_ context.Context, req *apppkgdto.InitAppPkgOfficialSiteFileUploadReq) (*officialsitedeploydto.InitOfficialSiteFileUploadRes, error) {
	if req == nil || strings.TrimSpace(req.PackageName) == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if err := ensureAppPkgExists(req.PackageName); err != nil {
		return nil, err
	}
	return initAppPkgSiteFileUpload(req.PackageName, req.FileName, req.FileSize)
}

func UploadAppPkgOfficialSiteFileChunkFromRequest(r *ghttp.Request) (*officialsitedeploydto.UploadOfficialSiteFileChunkRes, error) {
	packageName := appPkgPackageNameFromRequest(r)
	if packageName == "" {
		return nil, errors.New("package name is required")
	}
	target := appPkgOfficialSiteTarget(packageName)
	return uploadSiteFileChunkFromRequest(r, target)
}

func CompleteAppPkgOfficialSiteFileUpload(ctx context.Context, req *apppkgdto.CompleteAppPkgOfficialSiteFileUploadReq) (*officialsitedeploydto.CompleteOfficialSiteFileUploadRes, error) {
	if req == nil || strings.TrimSpace(req.PackageName) == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if err := ensureAppPkgExists(req.PackageName); err != nil {
		return nil, err
	}
	return completeAppPkgSiteFileUpload(ctx, req.UploadId, req.PackageName)
}

func AbortAppPkgOfficialSiteFileUpload(_ context.Context, req *apppkgdto.AbortAppPkgOfficialSiteFileUploadReq) (*officialsitedeploydto.AbortOfficialSiteFileUploadRes, error) {
	if req == nil || strings.TrimSpace(req.PackageName) == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	target := appPkgOfficialSiteTarget(req.PackageName)
	if err := abortSiteFileUpload(req.UploadId, target); err != nil {
		return nil, err
	}
	return &officialsitedeploydto.AbortOfficialSiteFileUploadRes{}, nil
}

// appPkgPackageNameFromRequest 只读 query,避免 multipart 上传前触发 ParseMultipartForm.
func validateAppPkgOfficialSiteDeployPath(deployPath, packageName string) error {
	deployPath = filepath.ToSlash(strings.TrimSpace(deployPath))
	packageName = strings.TrimSpace(packageName)
	if deployPath == "" || packageName == "" {
		return errercode.CreateCode(errercode.InvalidParam)
	}
	expected := defaultAppPkgOfficialSiteDeployPath(packageName)
	if deployPath != expected && !strings.HasSuffix(deployPath, "/"+packageName) {
		return fmt.Errorf("部署目录须包含包名 %s,建议使用 %s", packageName, expected)
	}
	return nil
}

func assertAppPkgOfficialSiteDomainAvailable(packageName, domain string) error {
	domain = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	packageName = strings.TrimSpace(packageName)
	if domain == "" || packageName == "" {
		return errercode.CreateCode(errercode.InvalidParam)
	}
	target := appPkgOfficialSiteTarget(packageName)
	if occupied := domainsitedao.GetMappingByDomain(domain); occupied != nil && strings.TrimSpace(occupied.SiteKey) != target.siteKey {
		if pkg := appPkgPackageNameByOfficialSiteSiteKey(occupied.SiteKey); pkg != "" {
			return fmt.Errorf("访问域名 %s 已被 App 包 %s 使用,请为每个包配置不同子域", domain, pkg)
		}
		return fmt.Errorf("访问域名 %s 已被其他站点占用(siteKey=%s)", domain, strings.TrimSpace(occupied.SiteKey))
	}
	if row := cfgdao.GetAppPkgOfficialSiteDeployCfgByDomain(domain, packageName); row != nil {
		return fmt.Errorf("访问域名 %s 已在 App 包 %s 的官网配置中登记,请避免多个包共用同一 Host", domain, row.PackageName)
	}
	return nil
}

func appPkgPackageNameByOfficialSiteSiteKey(siteKey string) string {
	siteKey = strings.TrimSpace(siteKey)
	if siteKey == "" {
		return ""
	}
	for _, row := range cfgdao.GetAllAppPkg() {
		if row == nil {
			continue
		}
		if AppPkgOfficialSiteSiteKey(row.PackageName) == siteKey {
			return strings.TrimSpace(row.PackageName)
		}
	}
	return ""
}

// DeleteAppPkgOfficialSiteRuntimeMapping 删除 App 包官网的域名映射(删包时调用).
func DeleteAppPkgOfficialSiteRuntimeMapping(ctx context.Context, packageName string) error {
	packageName = strings.TrimSpace(packageName)
	if packageName == "" {
		return nil
	}
	return domainsite.DeleteStaticSiteMappingBySiteKey(ctx, AppPkgOfficialSiteSiteKey(packageName))
}

func appPkgPackageNameFromRequest(r *ghttp.Request) string {
	if r == nil {
		return ""
	}
	if v := strings.TrimSpace(r.GetQuery("packageName").String()); v != "" {
		return v
	}
	if r.Request != nil && r.Request.URL != nil {
		return strings.TrimSpace(r.Request.URL.Query().Get("packageName"))
	}
	return ""
}