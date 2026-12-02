package entity

import (
	"strings"
	"time"

	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
	"xr-game-server/core/syndb"
)

const TbUserRegisterUrlAttr db.TbName = "user_register_url_attrs"

const (
	UserRegisterUrlAttrType               db.TbCol = "type"
	UserRegisterUrlAttrCh                 db.TbCol = "ch"
	UserRegisterUrlAttrTjUserId           db.TbCol = "tjuserid"
	UserRegisterUrlAttrAcceptLanguage     db.TbCol = "accept_language"
	UserRegisterUrlAttrAcceptReported     db.TbCol = "accept_reported"
	UserRegisterUrlAttrClientIPv4         db.TbCol = "client_ipv4"
	UserRegisterUrlAttrClientIPv6         db.TbCol = "client_ipv6"
	UserRegisterUrlAttrClientIPsReported  db.TbCol = "client_ips_reported"
	UserRegisterUrlAttrAdInfo             db.TbCol = "ad_info"
)

const (
	RegisterUrlAttrTypePWA = "pwa"
	RegisterUrlAttrTypeH5  = "h5"
	RegisterUrlAttrTypeAPK = "apk"
)

// RegisterUrlAttr 前端注册上报对象(合并 type/ch/tjuserid)
type RegisterUrlAttr struct {
	Type     string `json:"type" dc:"pwa/h5/apk"`
	Ch       string `json:"ch" dc:"渠道编号(URL)"`
	TjUserId string `json:"tjuserid" dc:"推广用户ID(URL)"`
}

// FieldsNormalized 清洗 type/ch/tjuserid; tjuserid 允许空,随 accept 上报.
func (a *RegisterUrlAttr) FieldsNormalized() (typ, ch, tjUserId string) {
	if a == nil {
		return "", "", ""
	}
	typ = normalizeRegisterUrlAttrType(a.Type)
	ch = strings.TrimSpace(a.Ch)
	tjUserId = strings.TrimSpace(a.TjUserId)
	return typ, ch, tjUserId
}

// Normalize 清洗 type/ch/tjuserid; 全空则 ok=false(兼容旧逻辑:未传 registerAttr 对象).
func (a *RegisterUrlAttr) Normalize() (typ, ch, tjUserId string, ok bool) {
	if a == nil {
		return "", "", "", false
	}
	typ, ch, tjUserId = a.FieldsNormalized()
	if typ == "" && ch == "" && tjUserId == "" {
		return "", "", "", false
	}
	return typ, ch, tjUserId, true
}

func normalizeRegisterUrlAttrType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pwa":
		return RegisterUrlAttrTypePWA
	case "h5":
		return RegisterUrlAttrTypeH5
	case "apk":
		return RegisterUrlAttrTypeAPK
	default:
		return ""
	}
}

// UserRegisterUrlAttr 注册时 H5/PWA URL 归因(与用户 1:1,主键=userId; syndb 缓冲入库)
type UserRegisterUrlAttr struct {
	migrate.OneModel
	Type     string `gorm:"size:16;default:'';index;comment:来源类型(pwa/h5/apk)" json:"type"`
	Ch             string `gorm:"size:384;default:'';index;comment:渠道编号(URL或AF media_source+campaign)" json:"ch"`
	TjUserId       string `gorm:"column:tjuserid;size:64;default:'';index;comment:推广用户ID(URL)" json:"tjuserid"`
	AcceptLanguage string `gorm:"size:128;default:'';comment:注册时X-Language/Accept-Language" json:"acceptLanguage"`
	AcceptReported bool   `gorm:"default:0;comment:CompleteRegistration 是否已成功上报 accept" json:"acceptReported"`
	ClientIPv4           string `gorm:"size:64;default:'';comment:前端上报 client_ipv4(TJ)" json:"clientIpv4"`
	ClientIPv6           string `gorm:"size:128;default:'';comment:前端上报 client_ipv6(TJ)" json:"clientIpv6"`
	ClientIPsReported    bool   `gorm:"default:0;comment:是否已通过接口上报 ipv4/ipv6" json:"clientIpsReported"`
	AdInfo               string `gorm:"type:text;comment:前端上报广告信息(TJ ad_info)" json:"adInfo"`
}

// HasValues 是否已有有效归因(首充 Purchase 等); type/ch/tjuserid 任一非空即可,tjuserid 单独为空仍有效.
func (r *UserRegisterUrlAttr) HasValues() bool {
	if r == nil {
		return false
	}
	return strings.TrimSpace(r.Type) != "" || strings.TrimSpace(r.Ch) != "" || strings.TrimSpace(r.TjUserId) != ""
}

func NewUserRegisterUrlAttr(userId uint64, typ, ch, tjUserId, acceptLanguage string) *UserRegisterUrlAttr {
	row := &UserRegisterUrlAttr{}
	row.ID = userId
	now := time.Now()
	row.SetCreatedAt(now)
	row.SetUpdatedAt(now)
	row.SetType(typ)
	row.SetCh(ch)
	row.SetTjUserId(tjUserId)
	row.SetAcceptLanguage(acceptLanguage)
	return row
}

func (r *UserRegisterUrlAttr) SetType(v string) {
	r.Type = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrType, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetCh(v string) {
	r.Ch = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrCh, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetTjUserId(v string) {
	r.TjUserId = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrTjUserId, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetAcceptLanguage(v string) {
	v = strings.TrimSpace(v)
	r.AcceptLanguage = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrAcceptLanguage, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetAcceptReported(v bool) {
	r.AcceptReported = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrAcceptReported, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetClientIPv4(v string) {
	v = strings.TrimSpace(v)
	r.ClientIPv4 = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrClientIPv4, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetClientIPv6(v string) {
	v = strings.TrimSpace(v)
	r.ClientIPv6 = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrClientIPv6, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetClientIPsReported(v bool) {
	r.ClientIPsReported = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrClientIPsReported, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetAdInfo(v string) {
	v = strings.TrimSpace(v)
	r.AdInfo = v
	r.SetUpdatedAt(time.Now())
	syndb.AddData(TbUserRegisterUrlAttr, UserRegisterUrlAttrAdInfo, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

// ReadyForCompleteRegistrationClientIPs 是否已通过 submitRegisterClientIps 上报过 IPv4/IPv6(打 TJ 前置条件).
func (r *UserRegisterUrlAttr) ReadyForCompleteRegistrationClientIPs() bool {
	return r != nil && r.ClientIPsReported
}

func (r *UserRegisterUrlAttr) SetCreatedAt(v time.Time) {
	r.CreatedAt = v
	syndb.AddData(TbUserRegisterUrlAttr, db.CreatedAtName, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func (r *UserRegisterUrlAttr) SetUpdatedAt(v time.Time) {
	r.UpdatedAt = v
	syndb.AddData(TbUserRegisterUrlAttr, db.UpdatedAtName, &syndb.ColData{IdVal: r.ID, ColVal: v})
}

func initUserRegisterUrlAttr() {
	syndb.RegQuick(TbUserRegisterUrlAttr, db.CreatedAtName)
	syndb.RegQuick(TbUserRegisterUrlAttr, db.UpdatedAtName)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrType)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrCh)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrTjUserId)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrAcceptLanguage)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrAcceptReported)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrClientIPv4)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrClientIPv6)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrClientIPsReported)
	syndb.RegQuick(TbUserRegisterUrlAttr, UserRegisterUrlAttrAdInfo)
	migrate.AutoMigrate(&UserRegisterUrlAttr{})
}
