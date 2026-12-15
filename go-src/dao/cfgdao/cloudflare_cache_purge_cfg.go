package cfgdao

import (
	"github.com/gogf/gf/v2/frame/g"
	sysentity "xr-game-server/entity/sys"
)

func LoadCloudflareCachePurgeCfg() *sysentity.CloudflareCachePurgeCfg {
	var row sysentity.CloudflareCachePurgeCfg
	if err := g.DB().Model(string(sysentity.TbCloudflareCachePurgeCfg)).Order("id asc").Limit(1).Scan(&row); err != nil {
		return nil
	}
	if row.ID == 0 {
		return nil
	}
	return &row
}

func SaveCloudflareCachePurgeCfg(row *sysentity.CloudflareCachePurgeCfg) error {
	if row == nil {
		return nil
	}
	_, err := g.DB().Model(string(sysentity.TbCloudflareCachePurgeCfg)).Save(row)
	return err
}