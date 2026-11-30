package cfgdao

import (
	"github.com/gogf/gf/v2/frame/g"
	messageentity "xr-game-server/entity/message"
)

func ListUserSegmentGreetScriptsFromDB() ([]*messageentity.UserSegmentGreetScript, error) {
	var rows []*messageentity.UserSegmentGreetScript
	err := g.DB().Model(string(messageentity.TbUserSegmentGreetScript)).
		Order("id asc").
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func UpsertUserSegmentGreetScript(row *messageentity.UserSegmentGreetScript) error {
	if row == nil || row.SegmentKey == "" {
		return nil
	}
	_, err := g.DB().Model(string(messageentity.TbUserSegmentGreetScript)).Save(row)
	return err
}