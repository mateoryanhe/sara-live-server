package usersegmentgreetscript

// 人群分层 key(与 CMS 固定顺序一致; 运行时分段逻辑后续接入).
const (
	SegmentNewUser    = "new_user"
	SegmentBrowseUser = "browse_user"
	SegmentMissedCall = "missed_call"
	SegmentOldUser    = "old_user"
	SegmentHighActive = "high_active"
	SegmentDefault    = "default"
)

// 话术风格 tag(运行时可按分段绑定的默认风格随机文案).
const (
	StyleSexy       = "sexy"
	StyleFlirty     = "flirty"
	StyleMature     = "mature"
	StyleBold       = "bold"
	StyleMysterious = "mysterious"
	StyleRomantic   = "romantic"
	StylePrivate    = "private"
)

type segmentMeta struct {
	Key         string
	NameZh      string
	NameEn      string
	DefaultStyle string
	SortOrder   int
}

var segmentCatalog = []segmentMeta{
	{Key: SegmentNewUser, NameZh: "新用户", NameEn: "New users", DefaultStyle: StyleSexy, SortOrder: 1},
	{Key: SegmentBrowseUser, NameZh: "浏览用户", NameEn: "Browsing users", DefaultStyle: StyleMysterious, SortOrder: 2},
	{Key: SegmentMissedCall, NameZh: "多次未接通", NameEn: "Repeated missed calls", DefaultStyle: StyleFlirty, SortOrder: 3},
	{Key: SegmentOldUser, NameZh: "老用户", NameEn: "Returning users", DefaultStyle: StyleMature, SortOrder: 4},
	{Key: SegmentHighActive, NameZh: "高活跃用户", NameEn: "Highly active users", DefaultStyle: StylePrivate, SortOrder: 5},
	{Key: SegmentDefault, NameZh: "默认", NameEn: "Default", DefaultStyle: StyleMature, SortOrder: 99},
}

type styleMeta struct {
	Key    string
	NameZh string
	NameEn string
}

var styleCatalog = []styleMeta{
	{Key: StyleSexy, NameZh: "性感", NameEn: "Sexy / alluring"},
	{Key: StyleFlirty, NameZh: "轻佻", NameEn: "Flirty / playful"},
	{Key: StyleMature, NameZh: "成熟", NameEn: "Mature / sensual"},
	{Key: StyleBold, NameZh: "直接", NameEn: "Bold / direct"},
	{Key: StyleMysterious, NameZh: "神秘", NameEn: "Mysterious"},
	{Key: StyleRomantic, NameZh: "浪漫", NameEn: "Romantic"},
	{Key: StylePrivate, NameZh: "私人", NameEn: "Private / 1v1 invite"},
}

func knownSegmentKeys() map[string]struct{} {
	m := make(map[string]struct{}, len(segmentCatalog))
	for _, s := range segmentCatalog {
		m[s.Key] = struct{}{}
	}
	return m
}