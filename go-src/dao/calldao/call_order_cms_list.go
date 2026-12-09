package calldao

import (
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/entity/call"
	userentity "xr-game-server/entity/user"
)

// CallOrderCMSListFilter CMS通话订单查询条件
type CallOrderCMSListFilter struct {
	CallerId    uint64
	ReceiverId  uint64
	ReceiverIds []uint64
	Visibility  liveroomdao.CMSAnchorRoomVisibilityScope
	Keyword     string
	CostFilter  uint8 // 0=全部 1=总费用>0 2=总费用=0
	Source      uint8
	Status      uint8
	CallType    uint8
	StartTime   int64
	EndTime     int64
	PartyId     uint64
	PageIndex   int
	PageSize    int
}

// CallOrderCMSList CMS分页查询通话订单(按ID倒序)
func CallOrderCMSList(f *CallOrderCMSListFilter) (int, []*entity.CallOrder) {
	list := make([]*entity.CallOrder, 0)
	if f == nil {
		return 0, list
	}
	if f.Visibility.IsEmptyScope() {
		return 0, list
	}
	if f.PageIndex <= 0 {
		f.PageIndex = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	ctx := gctx.New()
	keyword := strings.TrimSpace(f.Keyword)
	needAlias := keyword != "" || f.Visibility.Apply
	colPrefix := ""
	m := g.Model(string(entity.TbCallOrder)).Ctx(ctx)
	if needAlias {
		colPrefix = "c."
		m = g.Model(string(entity.TbCallOrder) + " c").Ctx(ctx)
		if keyword != "" {
			like := "%" + keyword + "%"
			m = m.LeftJoin(string(userentity.TbUserInfo)+" u_caller", "u_caller.id = c."+string(entity.CallOrderCallerId)).
				LeftJoin(string(userentity.TbUserInfo)+" u_recv", "u_recv.id = c."+string(entity.CallOrderReceiverId)).
				Where("(CAST(c."+string(entity.CallOrderCallerId)+" AS CHAR) LIKE ? OR CAST(c."+string(entity.CallOrderReceiverId)+" AS CHAR) LIKE ? OR u_caller."+string(userentity.UserInfoNickname)+" LIKE ? OR u_recv."+string(userentity.UserInfoNickname)+" LIKE ?)", like, like, like, like)
		}
		m = liveroomdao.ApplyCMSAnchorRoomVisibility(m, "c."+string(entity.CallOrderReceiverId), f.Visibility)
	}
	if f.CallerId > 0 {
		m = m.Where(colPrefix+string(entity.CallOrderCallerId)+" = ?", f.CallerId)
	}
	if f.PartyId > 0 {
		m = m.Where("("+colPrefix+string(entity.CallOrderCallerId)+" = ? OR "+colPrefix+string(entity.CallOrderReceiverId)+" = ?)", f.PartyId, f.PartyId)
	}
	if len(f.ReceiverIds) > 0 {
		m = m.Where(colPrefix+string(entity.CallOrderReceiverId)+" IN (?)", f.ReceiverIds)
	} else if f.ReceiverId > 0 {
		m = m.Where(colPrefix+string(entity.CallOrderReceiverId)+" = ?", f.ReceiverId)
	}
	if f.Source > 0 {
		m = m.Where(colPrefix+string(entity.CallOrderSource)+" = ?", f.Source)
	}
	if f.Status > 0 {
		switch f.Status {
		case entity.CallOrderCMSFilterStatusEndedRingHangup:
			m = m.Where(colPrefix+string(entity.CallOrderStatusCol)+" = ?", entity.CallOrderStatusEnded).
				Where(colPrefix + string(entity.CallOrderAnswerTime) + " IS NULL")
		default:
			m = m.Where(colPrefix+string(entity.CallOrderStatusCol)+" = ?", f.Status)
		}
	}
	if f.CallType > 0 {
		m = m.Where(colPrefix+string(entity.CallOrderCallType)+" = ?", f.CallType)
	}
	switch f.CostFilter {
	case 1:
		m = m.Where(colPrefix+string(entity.CallOrderTotalCost)+" > ?", 0)
	case 2:
		m = m.Where(colPrefix+string(entity.CallOrderTotalCost)+" = ?", 0)
	}
	if f.StartTime > 0 {
		m = m.Where(colPrefix+string(entity.CallOrderCallStartTime)+" >= ?", time.Unix(f.StartTime, 0))
	}
	if f.EndTime > 0 {
		m = m.Where(colPrefix+string(entity.CallOrderCallStartTime)+" <= ?", time.Unix(f.EndTime, 0))
	}
	total, err := m.Clone().Count()
	if err != nil {
		return 0, list
	}
	query := m.Clone().Order(colPrefix + "id desc").
		Limit(f.PageSize).Offset((f.PageIndex - 1) * f.PageSize)
	if needAlias {
		query = query.Fields("c.*")
	}
	_ = query.Scan(&list)
	return total, list
}
