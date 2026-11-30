package usersegmentgreetscriptdto

import "github.com/gogf/gf/v2/frame/g"

type GetUserSegmentGreetScriptsReq struct {
	g.Meta `path:"/getUserSegmentGreetScripts" method:"post" summary:"查询分人群搭讪话术" tags:"分人群搭讪话术"`
}

type UserSegmentGreetScriptStyleOption struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type UserSegmentGreetScriptSegmentItem struct {
	SegmentKey string   `json:"segmentKey"`
	SegmentName string  `json:"segmentName"`
	StyleKey   string   `json:"styleKey"`
	Lines      []string `json:"lines"`
	SortOrder  int      `json:"sortOrder"`
}

type GetUserSegmentGreetScriptsRes struct {
	EditLang            string                              `json:"editLang" dc:"当前编辑语种 en|id"`
	EditLangSupported   bool                                `json:"editLangSupported" dc:"Accept-Language 是否为 en 或 id"`
	StyleOptions        []*UserSegmentGreetScriptStyleOption `json:"styleOptions"`
	Segments            []*UserSegmentGreetScriptSegmentItem `json:"segments"`
	UpdatedAt           string                              `json:"updatedAt"`
}

type SaveUserSegmentGreetScriptSegmentInput struct {
	SegmentKey string   `json:"segmentKey" v:"required#人群分层不能为空"`
	StyleKey   string   `json:"styleKey"`
	Lines      []string `json:"lines"`
}

type SaveUserSegmentGreetScriptsReq struct {
	g.Meta   `path:"/saveUserSegmentGreetScripts" method:"post" summary:"保存分人群搭讪话术(按请求头语种写 en 或 id)" tags:"分人群搭讪话术"`
	Segments []*SaveUserSegmentGreetScriptSegmentInput `json:"segments" v:"required#segments不能为空"`
}

type SaveUserSegmentGreetScriptsRes struct {
	Success bool `json:"success"`
}