package apppkg

import (
	"context"
	"sort"
	"strings"

	"xr-game-server/constants/country"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/errercode"
)

var riskCountryContinentOrder = []string{
	country.HaiPayPayoutRegionNorthAmerica,
	country.HaiPayPayoutRegionEurope,
	country.HaiPayPayoutRegionSouthAmerica,
	country.HaiPayPayoutRegionAsia,
	country.HaiPayPayoutRegionMiddleEast,
	country.HaiPayPayoutRegionAfrica,
}

// ParseRiskCountryCodes 解析包配置里缓存的解封国家代码。
func ParseRiskCountryCodes(raw string) []string {
	parts := strings.Split(raw, ",")
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		code := strings.ToUpper(strings.TrimSpace(part))
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

func formatRiskCountryCodes(codes []string) string {
	return strings.Join(ParseRiskCountryCodes(strings.Join(codes, ",")), ",")
}

func riskCountryContinentOf(code string) string {
	return country.HaiPayGlobalCashierContinent(code)
}

// ReplaceRiskCountryCodes 校验并整理要覆盖保存的全部国家。空列表表示清空旧数据。
func ReplaceRiskCountryCodes(selected []string) ([]string, error) {
	codes := ParseRiskCountryCodes(strings.Join(selected, ","))
	for _, code := range codes {
		if !country.IsHaiPayGlobalCashierRegion(code) {
			return nil, errercode.CreateCode(errercode.InvalidParam)
		}
	}
	return codes, nil
}

func GetRiskCountries(_ context.Context, req *apppkgdto.GetAppPkgRiskCountriesReq) (*apppkgdto.GetAppPkgRiskCountriesRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	row := findAppPkgByPackageNameFromMemory(packageName, 0)
	if row == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	selected := map[string]struct{}{}
	codes := ParseRiskCountryCodes(row.RiskCountryCodes)
	for _, code := range codes {
		selected[code] = struct{}{}
	}
	groups := make(map[string]*apppkgdto.AppPkgRiskCountryGroup, len(riskCountryContinentOrder))
	for _, continent := range riskCountryContinentOrder {
		groups[continent] = &apppkgdto.AppPkgRiskCountryGroup{Continent: continent, Countries: []*apppkgdto.AppPkgRiskCountryItem{}}
	}
	for _, option := range country.ListHaiPayGlobalCashierOptions() {
		continent := riskCountryContinentOf(option.CountryCode)
		group := groups[continent]
		if group == nil {
			continue
		}
		nameZh, nameEn := option.CountryCode, option.CountryCode
		if item, ok := country.Get(option.CountryCode); ok {
			if item.NameZh != "" {
				nameZh = item.NameZh
			}
			if item.NameEn != "" {
				nameEn = item.NameEn
			}
		}
		_, on := selected[option.CountryCode]
		if on {
			group.SelectedCount++
		}
		group.Countries = append(group.Countries, &apppkgdto.AppPkgRiskCountryItem{
			CountryCode:   option.CountryCode,
			CountryNameZh: nameZh,
			CountryNameEn: nameEn,
			Selected:      on,
		})
	}
	continents := make([]*apppkgdto.AppPkgRiskCountryGroup, 0, len(riskCountryContinentOrder))
	for _, continent := range riskCountryContinentOrder {
		continents = append(continents, groups[continent])
	}
	return &apppkgdto.GetAppPkgRiskCountriesRes{
		PackageName:  packageName,
		CountryCodes: codes,
		Continents:   continents,
	}, nil
}

func SaveRiskCountries(_ context.Context, req *apppkgdto.SaveAppPkgRiskCountriesReq) (*apppkgdto.SaveAppPkgRiskCountriesRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	row := findAppPkgByPackageNameFromMemory(strings.TrimSpace(req.PackageName), 0)
	if row == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	replaced, err := ReplaceRiskCountryCodes(req.CountryCodes)
	if err != nil {
		return nil, err
	}
	updated := *row
	updated.RiskCountryCodes = formatRiskCountryCodes(replaced)
	if err := cfgdao.UpdateAppPkg(&updated); err != nil {
		return nil, err
	}
	reloadAppPkgMemory()
	return &apppkgdto.SaveAppPkgRiskCountriesRes{Success: true, CountryCodes: replaced}, nil
}

// RiskCountryCodesFromMemory 按包名从内存读取解封国家，未配置返回空列表。
func RiskCountryCodesFromMemory(packageName string) []string {
	row := GetAppPkgFromMemoryByPackageName(packageName)
	if row == nil {
		return nil
	}
	return ParseRiskCountryCodes(row.RiskCountryCodes)
}
