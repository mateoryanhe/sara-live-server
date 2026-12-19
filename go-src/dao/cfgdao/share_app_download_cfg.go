package cfgdao

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/entity/user"
)

func normalizeShareAppDownloadPackageName(packageName string) string {
	return strings.TrimSpace(packageName)
}

// LoadShareAppDownloadCfg 默认行(package_name 为空的历史配置).
func LoadShareAppDownloadCfg() *entity.ShareAppDownloadCfg {
	return loadShareAppDownloadCfgByPackageName("")
}

func loadShareAppDownloadCfgByPackageName(packageName string) *entity.ShareAppDownloadCfg {
	packageName = normalizeShareAppDownloadPackageName(packageName)
	var row entity.ShareAppDownloadCfg
	if err := g.DB().Model(string(entity.TbShareAppDownloadCfg)).
		Where("package_name = ?", packageName).
		Scan(&row); err != nil {
		return nil
	}
	if row.ID == 0 {
		return nil
	}
	return &row
}

// LoadShareAppDownloadCfgByPackageName 按包名读取; 无专属行时不回落默认.
func LoadShareAppDownloadCfgByPackageName(packageName string) *entity.ShareAppDownloadCfg {
	return loadShareAppDownloadCfgByPackageName(normalizeShareAppDownloadPackageName(packageName))
}

// ResolveShareAppDownloadCfg 包名专属行优先,否则默认空包名行.
func ResolveShareAppDownloadCfg(packageName string) *entity.ShareAppDownloadCfg {
	pkg := normalizeShareAppDownloadPackageName(packageName)
	if pkg != "" {
		if row := loadShareAppDownloadCfgByPackageName(pkg); row != nil {
			return row
		}
	}
	return loadShareAppDownloadCfgByPackageName("")
}

func GetAllShareAppDownloadCfg() []*entity.ShareAppDownloadCfg {
	var rows []*entity.ShareAppDownloadCfg
	_ = g.DB().Model(string(entity.TbShareAppDownloadCfg)).Order("package_name asc, id asc").Scan(&rows)
	return rows
}

func SaveShareAppDownloadCfg(row *entity.ShareAppDownloadCfg) error {
	if row == nil {
		return nil
	}
	row.PackageName = normalizeShareAppDownloadPackageName(row.PackageName)
	_, err := g.DB().Model(string(entity.TbShareAppDownloadCfg)).Save(row)
	return err
}

func RenameShareAppDownloadCfgPackage(oldName, newName string) error {
	oldName = normalizeShareAppDownloadPackageName(oldName)
	newName = normalizeShareAppDownloadPackageName(newName)
	if oldName == "" || newName == "" || oldName == newName {
		return nil
	}
	if loadShareAppDownloadCfgByPackageName(newName) != nil {
		return nil
	}
	row := loadShareAppDownloadCfgByPackageName(oldName)
	if row == nil {
		return nil
	}
	row.PackageName = newName
	_, err := g.DB().Model(string(entity.TbShareAppDownloadCfg)).Fields("package_name").Where("id = ?", row.ID).Update(g.Map{
		"package_name": newName,
	})
	return err
}

func DeleteShareAppDownloadCfgByPackageName(packageName string) error {
	packageName = normalizeShareAppDownloadPackageName(packageName)
	if packageName == "" {
		return nil
	}
	_, err := g.DB().Model(string(entity.TbShareAppDownloadCfg)).Where("package_name = ?", packageName).Delete()
	return err
}