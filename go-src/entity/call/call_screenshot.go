package entity

import (
	"time"

	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
	"xr-game-server/core/snowflake"
	"xr-game-server/core/syndb"
)

const TbCallScreenshot db.TbName = "call_screenshots"

const (
	CallScreenshotOrderId    db.TbCol = "order_id"
	CallScreenshotAnchorId   db.TbCol = "anchor_id"
	CallScreenshotReporterId db.TbCol = "reporter_id"
	CallScreenshotImagePath  db.TbCol = "image_path"
)

// CallScreenshot 1v1 通话截屏。图片在云桶周目录，这里只记订单和相对路径。
type CallScreenshot struct {
	migrate.OneModel
	OrderId    uint64 `gorm:"index;default:0;comment:通话订单ID" json:"orderId"`
	AnchorId   uint64 `gorm:"index;default:0;comment:主播用户ID" json:"anchorId"`
	ReporterId uint64 `gorm:"index;default:0;comment:上报用户ID" json:"reporterId"`
	ImagePath  string `gorm:"size:255;default:'';comment:云桶相对路径" json:"imagePath"`
}

func NewCallScreenshot(orderId, anchorId, reporterId uint64, imagePath string) *CallScreenshot {
	row := &CallScreenshot{}
	row.ID = snowflake.GetId()
	now := time.Now()
	row.SetCreatedAt(now)
	row.SetUpdatedAt(now)
	row.SetOrderId(orderId)
	row.SetAnchorId(anchorId)
	row.SetReporterId(reporterId)
	row.SetImagePath(imagePath)
	return row
}

func (m *CallScreenshot) SetOrderId(v uint64) {
	m.OrderId = v
	syndb.AddData(TbCallScreenshot, CallScreenshotOrderId, &syndb.ColData{IdVal: m.ID, ColVal: v})
}

func (m *CallScreenshot) SetAnchorId(v uint64) {
	m.AnchorId = v
	syndb.AddData(TbCallScreenshot, CallScreenshotAnchorId, &syndb.ColData{IdVal: m.ID, ColVal: v})
}

func (m *CallScreenshot) SetReporterId(v uint64) {
	m.ReporterId = v
	syndb.AddData(TbCallScreenshot, CallScreenshotReporterId, &syndb.ColData{IdVal: m.ID, ColVal: v})
}

func (m *CallScreenshot) SetImagePath(v string) {
	m.ImagePath = v
	syndb.AddData(TbCallScreenshot, CallScreenshotImagePath, &syndb.ColData{IdVal: m.ID, ColVal: v})
}

func (m *CallScreenshot) SetCreatedAt(v time.Time) {
	m.CreatedAt = v
	syndb.AddData(TbCallScreenshot, db.CreatedAtName, &syndb.ColData{IdVal: m.ID, ColVal: v})
}

func (m *CallScreenshot) SetUpdatedAt(v time.Time) {
	m.UpdatedAt = v
	syndb.AddData(TbCallScreenshot, db.UpdatedAtName, &syndb.ColData{IdVal: m.ID, ColVal: v})
}

func initCallScreenshot() {
	syndb.RegQuick(TbCallScreenshot, db.CreatedAtName)
	syndb.RegQuick(TbCallScreenshot, db.UpdatedAtName)
	syndb.RegQuick(TbCallScreenshot, CallScreenshotOrderId)
	syndb.RegQuick(TbCallScreenshot, CallScreenshotAnchorId)
	syndb.RegQuick(TbCallScreenshot, CallScreenshotReporterId)
	syndb.RegQuick(TbCallScreenshot, CallScreenshotImagePath)
	migrate.AutoMigrate(&CallScreenshot{})
}
