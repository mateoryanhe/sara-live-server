package officialsitedeploy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/cfg"
	"xr-game-server/core/uploadstaging"
	"xr-game-server/dto/officialsitedeploydto"
	"xr-game-server/errercode"
	"xr-game-server/module/domainsite"
	"xr-game-server/module/shareappdownload"
	"xr-game-server/module/staticdeploy"
)

type deployTarget struct {
	siteKey     string
	prefix      string
	tmpPattern  string
	acceptExt   string
	apkSubDir   string
	defaultPath string
}

var (
	officialSiteTarget = deployTarget{
		siteKey:     officialsitedeploydto.OfficialSiteSiteKey,
		prefix:      officialsitedeploydto.OfficialSiteStaticPrefix,
		tmpPattern:  "official-site-deploy-*.zip",
		acceptExt:   ".zip,.apk",
		apkSubDir:   "assets",
		defaultPath: officialsitedeploydto.DefaultOfficialSiteDeployPath,
	}
	thirdPayOfficialSiteTarget = deployTarget{
		siteKey:     officialsitedeploydto.ThirdPayOfficialSiteSiteKey,
		prefix:      officialsitedeploydto.ThirdPayOfficialSiteStaticPrefix,
		tmpPattern:  "third-pay-official-site-deploy-*.zip",
		acceptExt:   ".zip,.apk",
		apkSubDir:   "assets",
		defaultPath: officialsitedeploydto.DefaultThirdPayOfficialSitePath,
	}
	sofieOfficialSiteTarget = deployTarget{
		siteKey:     officialsitedeploydto.SofieOfficialSiteSiteKey,
		prefix:      officialsitedeploydto.SofieOfficialSiteStaticPrefix,
		tmpPattern:  "sofie-official-site-deploy-*.zip",
		acceptExt:   ".zip,.apk",
		apkSubDir:   "assets",
		defaultPath: officialsitedeploydto.DefaultSofieOfficialSitePath,
	}
	thirdPartyPageRedirectTarget = deployTarget{
		siteKey:     officialsitedeploydto.ThirdPartyPageRedirectSiteKey,
		prefix:      officialsitedeploydto.ThirdPartyPageRedirectStaticPrefix,
		tmpPattern:  "third-party-page-redirect-deploy-*.zip",
		acceptExt:   ".zip,.apk",
		apkSubDir:   "assets",
		defaultPath: officialsitedeploydto.DefaultThirdPartyPageRedirectDeployPath,
	}
)

func GetOfficialSiteDeployInfo(ctx context.Context, _ *officialsitedeploydto.GetOfficialSiteDeployInfoReq) (*officialsitedeploydto.GetOfficialSiteDeployInfoRes, error) {
	info, err := getDeployInfo(ctx, officialSiteTarget)
	if err != nil {
		return nil, err
	}
	return &officialsitedeploydto.GetOfficialSiteDeployInfoRes{Info: info}, nil
}

func SaveOfficialSiteDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveOfficialSiteDeployCfgReq) (*officialsitedeploydto.SaveOfficialSiteDeployCfgRes, error) {
	domain := strings.TrimSpace(req.Domain)
	deployPath := strings.TrimSpace(req.DeployPath)
	if domain == "" || deployPath == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if _, err := domainsite.SaveStaticSiteMapping(
		ctx,
		officialsitedeploydto.OfficialSiteSiteKey,
		officialsitedeploydto.OfficialSiteStaticPrefix,
		domain,
		deployPath,
	); err != nil {
		return nil, err
	}
	shareappdownload.RefreshOfficialApkDownloadUrl()
	return &officialsitedeploydto.SaveOfficialSiteDeployCfgRes{Success: true}, nil
}

func GetThirdPayOfficialSiteDeployInfo(ctx context.Context, _ *officialsitedeploydto.GetThirdPayOfficialSiteDeployInfoReq) (*officialsitedeploydto.GetThirdPayOfficialSiteDeployInfoRes, error) {
	info, err := getDeployInfo(ctx, thirdPayOfficialSiteTarget)
	if err != nil {
		return nil, err
	}
	return &officialsitedeploydto.GetThirdPayOfficialSiteDeployInfoRes{Info: info}, nil
}

func SaveThirdPayOfficialSiteDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveThirdPayOfficialSiteDeployCfgReq) (*officialsitedeploydto.SaveThirdPayOfficialSiteDeployCfgRes, error) {
	domain := strings.TrimSpace(req.Domain)
	deployPath := strings.TrimSpace(req.DeployPath)
	if domain == "" || deployPath == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if _, err := domainsite.SaveStaticSiteMapping(
		ctx,
		officialsitedeploydto.ThirdPayOfficialSiteSiteKey,
		officialsitedeploydto.ThirdPayOfficialSiteStaticPrefix,
		domain,
		deployPath,
	); err != nil {
		return nil, err
	}
	return &officialsitedeploydto.SaveThirdPayOfficialSiteDeployCfgRes{Success: true}, nil
}

func GetSofieOfficialSiteDeployInfo(ctx context.Context, _ *officialsitedeploydto.GetSofieOfficialSiteDeployInfoReq) (*officialsitedeploydto.GetSofieOfficialSiteDeployInfoRes, error) {
	info, err := getDeployInfo(ctx, sofieOfficialSiteTarget)
	if err != nil {
		return nil, err
	}
	return &officialsitedeploydto.GetSofieOfficialSiteDeployInfoRes{Info: info}, nil
}

func GetThirdPartyPageRedirectDeployInfo(ctx context.Context, _ *officialsitedeploydto.GetThirdPartyPageRedirectDeployInfoReq) (*officialsitedeploydto.GetThirdPartyPageRedirectDeployInfoRes, error) {
	info, err := getDeployInfo(ctx, thirdPartyPageRedirectTarget)
	if err != nil {
		return nil, err
	}
	return &officialsitedeploydto.GetThirdPartyPageRedirectDeployInfoRes{Info: info}, nil
}

func SaveThirdPartyPageRedirectDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveThirdPartyPageRedirectDeployCfgReq) (*officialsitedeploydto.SaveThirdPartyPageRedirectDeployCfgRes, error) {
	domain := strings.TrimSpace(req.Domain)
	deployPath := strings.TrimSpace(req.DeployPath)
	if domain == "" || deployPath == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if _, err := domainsite.SaveStaticSiteMapping(
		ctx,
		officialsitedeploydto.ThirdPartyPageRedirectSiteKey,
		officialsitedeploydto.ThirdPartyPageRedirectStaticPrefix,
		domain,
		deployPath,
	); err != nil {
		return nil, err
	}
	return &officialsitedeploydto.SaveThirdPartyPageRedirectDeployCfgRes{Success: true}, nil
}

func SaveSofieOfficialSiteDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveSofieOfficialSiteDeployCfgReq) (*officialsitedeploydto.SaveSofieOfficialSiteDeployCfgRes, error) {
	domain := strings.TrimSpace(req.Domain)
	deployPath := strings.TrimSpace(req.DeployPath)
	if domain == "" || deployPath == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if _, err := domainsite.SaveStaticSiteMapping(
		ctx,
		officialsitedeploydto.SofieOfficialSiteSiteKey,
		officialsitedeploydto.SofieOfficialSiteStaticPrefix,
		domain,
		deployPath,
	); err != nil {
		return nil, err
	}
	return &officialsitedeploydto.SaveSofieOfficialSiteDeployCfgRes{Success: true}, nil
}

// SaveSofieOfficialSiteDeployCfgFromRequest multipart: domain + deployPath + cert + key,保存映射并启用新证书.
func SaveSofieOfficialSiteDeployCfgFromRequest(r *ghttp.Request) (*officialsitedeploydto.SaveSofieOfficialSiteDeployCfgRes, error) {
	if r == nil {
		return nil, errors.New("request is empty")
	}
	domain := strings.TrimSpace(r.Get("domain").String())
	deployPath := strings.TrimSpace(r.Get("deployPath").String())
	if domain == "" || deployPath == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	certPart := r.GetUploadFile("cert")
	keyPart := r.GetUploadFile("key")
	if certPart == nil {
		certPart = r.GetUploadFile("certFile")
	}
	if keyPart == nil {
		keyPart = r.GetUploadFile("keyFile")
	}
	certPath, keyPath, err := domainsite.StoreSiteTLSFiles(officialsitedeploydto.SofieOfficialSiteSiteKey, certPart, keyPart)
	if err != nil {
		return nil, err
	}
	if _, err = domainsite.SaveStaticSiteMappingWithTLS(
		r.Context(),
		officialsitedeploydto.SofieOfficialSiteSiteKey,
		officialsitedeploydto.SofieOfficialSiteStaticPrefix,
		domain,
		deployPath,
		certPath,
		keyPath,
	); err != nil {
		return nil, err
	}
	return &officialsitedeploydto.SaveSofieOfficialSiteDeployCfgRes{Success: true}, nil
}

func getDeployInfo(ctx context.Context, target deployTarget) (*officialsitedeploydto.SiteDeployInfoItem, error) {
	deployPath, err := getDeployDir(target)
	if err != nil {
		return nil, err
	}
	return &officialsitedeploydto.SiteDeployInfoItem{
		Domain:       cfg.GetStaticSiteDomains(target.prefix),
		UrlPrefix:    target.prefix,
		DeployPath:   deployPath,
		AcceptExt:    target.acceptExt,
		LastUploadAt: domainsite.GetLastUploadAt(ctx, target.siteKey),
		HasTLS:       domainsite.HasSiteTLS(target.siteKey),
	}, nil
}

func DeployOfficialSiteZipFromRequest(r *ghttp.Request) (*officialsitedeploydto.DeploySiteZipRes, error) {
	return deployZipFromRequest(r, officialSiteTarget)
}

func DeployThirdPayOfficialSiteZipFromRequest(r *ghttp.Request) (*officialsitedeploydto.DeploySiteZipRes, error) {
	return deployZipFromRequest(r, thirdPayOfficialSiteTarget)
}

func DeploySofieOfficialSiteZipFromRequest(r *ghttp.Request) (*officialsitedeploydto.DeploySiteZipRes, error) {
	return deployZipFromRequest(r, sofieOfficialSiteTarget)
}

func DeployThirdPartyPageRedirectZipFromRequest(r *ghttp.Request) (*officialsitedeploydto.DeploySiteZipRes, error) {
	return deployZipFromRequest(r, thirdPartyPageRedirectTarget)
}

func deployZipFromRequest(r *ghttp.Request, target deployTarget) (*officialsitedeploydto.DeploySiteZipRes, error) {
	return deployZipFromMultipartReader(r, target, "")
}

func deployZipFromMultipartReader(r *ghttp.Request, target deployTarget, deployDir string) (*officialsitedeploydto.DeploySiteZipRes, error) {
	if r == nil || r.Request == nil {
		return nil, errors.New("upload file is empty")
	}
	if deployDir == "" {
		var err error
		deployDir, err = getDeployDir(target)
		if err != nil {
			return nil, err
		}
	}

	reader, err := r.Request.MultipartReader()
	if err != nil {
		return nil, mapUploadReadErr(err)
	}

	var zipPath string
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, mapUploadReadErr(err)
		}
		if part.FormName() != "file" {
			part.Close()
			continue
		}
		ext := strings.ToLower(filepath.Ext(part.FileName()))
		if ext != ".zip" {
			part.Close()
			return nil, fmt.Errorf("file ext not allowed: %s", ext)
		}
		tmpFile, err := uploadstaging.CreateTempFile(uploadstaging.SubCMSDeployZip, target.tmpPattern)
		if err != nil {
			part.Close()
			return nil, err
		}
		zipPath = tmpFile.Name()
		_, copyErr := io.Copy(tmpFile, part)
		part.Close()
		closeErr := tmpFile.Close()
		if copyErr != nil {
			os.Remove(zipPath)
			return nil, mapUploadReadErr(copyErr)
		}
		if closeErr != nil {
			os.Remove(zipPath)
			return nil, closeErr
		}
		break
	}
	if zipPath == "" {
		return nil, errors.New("upload file is empty")
	}
	defer os.Remove(zipPath)

	fileCount, dirCount, err := staticdeploy.DeployZip(zipPath, deployDir)
	if err != nil {
		return nil, err
	}
	if _, err = domainsite.RecordDeploySuccess(r.Context(), target.siteKey); err != nil {
		return nil, fmt.Errorf("files deployed but record upload time failed: %w", err)
	}
	if target.siteKey == officialsitedeploydto.OfficialSiteSiteKey {
		shareappdownload.RefreshOfficialApkDownloadUrl()
	}
	res := &officialsitedeploydto.DeploySiteZipRes{
		FileCount:  fileCount,
		DirCount:   dirCount,
		DeployPath: deployDir,
		UrlPrefix:  target.prefix,
	}
	applyCdnPurgeAfterZipDeploy(r.Context(), target.prefix, func(status, message string) {
		res.CdnPurgeStatus = status
		res.CdnPurgeMessage = message
	})
	return res, nil
}

func getDeployDir(target deployTarget) (string, error) {
	root := strings.TrimSpace(cfg.GetStaticPathRoot(target.prefix))
	if root == "" {
		root = target.defaultPath
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", fmt.Errorf("create deploy dir %s: %w", root, err)
	}
	return root, nil
}

func mapUploadReadErr(err error) error {
	if err == nil {
		return nil
	}
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		return errors.New("upload request incomplete")
	}
	if strings.Contains(strings.ToLower(err.Error()), "unexpected eof") {
		return errors.New("upload request incomplete")
	}
	return err
}
