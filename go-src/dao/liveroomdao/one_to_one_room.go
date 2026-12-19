package liveroomdao

import (
	"strings"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/dao/userloginlocationdao"
	"xr-game-server/entity/live"
	userentity "xr-game-server/entity/user"
)

var oneToOneRoomCache = gmap.NewKVMap[uint64, *entity.OneToOneRoom](false)

func initOneToOneRoomDao() {
	rows := make([]*entity.OneToOneRoom, 0)
	_ = g.Model(string(entity.TbOneToOneRoom)).
		Where(string(entity.OneToOneRoomStatus), entity.OneToOneRoomStatusOnShelf).
		Scan(&rows)
	anchorIds := make([]uint64, 0, len(rows))
	for _, row := range rows {
		if row != nil && row.ID != 0 && row.IsOnShelf() {
			oneToOneRoomCache.Set(row.ID, row)
			anchorIds = append(anchorIds, row.ID)
		}
	}
	userloginlocationdao.PreloadLoginLocationsToCache(anchorIds)
}

func GetOneToOneRoom(anchorId uint64) *entity.OneToOneRoom {
	if anchorId == 0 || !oneToOneRoomCache.Contains(anchorId) {
		return nil
	}
	return oneToOneRoomCache.Get(anchorId)
}

func GetOneToOneRoomFromDB(anchorId uint64) *entity.OneToOneRoom {
	if anchorId == 0 {
		return nil
	}
	var row entity.OneToOneRoom
	err := g.Model(string(entity.TbOneToOneRoom)).WherePri(anchorId).Scan(&row)
	if err != nil || row.ID == 0 {
		return nil
	}
	return &row
}

// FindOneToOneRoom 先读缓存。没有则查库；上架行回填缓存，下架行不进缓存。
func FindOneToOneRoom(anchorId uint64) *entity.OneToOneRoom {
	if row := GetOneToOneRoom(anchorId); row != nil {
		return row
	}
	row := GetOneToOneRoomFromDB(anchorId)
	if row != nil && row.IsOnShelf() {
		oneToOneRoomCache.Set(row.ID, row)
	}
	return row
}

func RemoveOneToOneRoomFromCache(anchorId uint64) {
	if anchorId == 0 {
		return
	}
	oneToOneRoomCache.Remove(anchorId)
}

// SyncOneToOneRoomCache 上架回填缓存，下架移出缓存。
func SyncOneToOneRoomCache(row *entity.OneToOneRoom) {
	if row == nil || row.ID == 0 {
		return
	}
	if row.IsOnShelf() {
		wasCached := oneToOneRoomCache.Contains(row.ID)
		oneToOneRoomCache.Set(row.ID, row)
		if !wasCached {
			userloginlocationdao.PreloadLoginLocationsToCache([]uint64{row.ID})
		}
	} else {
		oneToOneRoomCache.Remove(row.ID)
	}
}

func IsOneToOneOnShelf(anchorId uint64) bool {
	row := GetOneToOneRoom(anchorId)
	return row != nil && row.IsOnShelf()
}

func GetAllOneToOneRooms() []*entity.OneToOneRoom {
	return oneToOneRoomCache.Values()
}

func AddOneToOneRoomToCache(row *entity.OneToOneRoom) {
	if row == nil || row.ID == 0 {
		return
	}
	oneToOneRoomCache.Set(row.ID, row)
}

// SetOneToOneRoomAnchorWorkStatus 更新主播 1v1 配置上的工作状态；无配置行返回 false。
func SetOneToOneRoomAnchorWorkStatus(anchorId uint64, status uint8) bool {
	row := GetOneToOneRoomFromDB(anchorId)
	if row == nil {
		return false
	}
	if row.AnchorWorkStatus == status {
		return true
	}
	row.SetAnchorWorkStatus(status)
	SyncOneToOneRoomCache(row)
	return true
}

// AddOneToOneRoomCallCount 主播 1v1 视频通话接通成功后累计次数(无行则忽略)。
func AddOneToOneRoomCallCount(anchorId uint64) {
	row := GetOneToOneRoom(anchorId)
	if row == nil {
		return
	}
	row.AddCallCount(1)
}

func CreateOneToOneRoom(anchorId uint64, billing float64) *entity.OneToOneRoom {
	if anchorId == 0 {
		return nil
	}
	if existing := FindOneToOneRoom(anchorId); existing != nil {
		return existing
	}
	row := entity.NewOneToOneRoom(anchorId)
	row.SetBilling(billing)
	oneToOneRoomCache.Set(anchorId, row)
	return row
}

// ListCMSOneToOneRooms CMS 列表直查库，按更新时间倒序。
func ListCMSOneToOneRooms(key string, status *uint8, pageIndex, pageSize int) (int, []*entity.OneToOneRoom) {
	base := func() *gdb.Model {
		m := g.Model(string(entity.TbOneToOneRoom)+" o").
			LeftJoin(string(userentity.TbUserInfo)+" u", "u.id=o.id")
		if status != nil {
			m = m.Where("o.status", *status)
		}
		if key = strings.TrimSpace(key); key != "" {
			like := "%" + key + "%"
			m = m.Where(
				"(CAST(o.id AS CHAR) LIKE ? OR o.title LIKE ? OR IFNULL(u.nickname,'') LIKE ? OR IFNULL(u.phone,'') LIKE ?)",
				like, like, like, like,
			)
		}
		return m
	}
	total, _ := base().Count()
	rows := make([]*entity.OneToOneRoom, 0)
	query := base().Fields("o.*").OrderDesc("o.updated_at")
	if pageSize > 0 {
		page := pageIndex
		if page <= 0 {
			page = 1
		}
		query = query.Page(page, pageSize)
	}
	_ = query.Scan(&rows)
	return total, rows
}
