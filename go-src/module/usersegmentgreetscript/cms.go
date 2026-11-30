package usersegmentgreetscript

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"xr-game-server/constants/lang"
	"xr-game-server/core/httpserver"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/usersegmentgreetscriptdto"
	messageentity "xr-game-server/entity/message"
	"xr-game-server/errercode"
)

func GetScripts(ctx context.Context, _ *usersegmentgreetscriptdto.GetUserSegmentGreetScriptsReq) (*usersegmentgreetscriptdto.GetUserSegmentGreetScriptsRes, error) {
	editLang, supported := cmsEditLang(ctx)
	rows, err := cfgdao.ListUserSegmentGreetScriptsFromDB()
	if err != nil {
		return nil, err
	}
	byKey := mapRowsBySegmentKey(rows)
	segments := make([]*usersegmentgreetscriptdto.UserSegmentGreetScriptSegmentItem, 0, len(segmentCatalog))
	var latestUpdate time.Time
	for _, meta := range segmentCatalog {
		styleKey := meta.DefaultStyle
		var lines []string
		if row := byKey[meta.Key]; row != nil {
			if sk := strings.TrimSpace(row.StyleKey); sk != "" {
				styleKey = sk
			}
			lines = linesForEditLang(row, editLang)
			if row.UpdatedAt.After(latestUpdate) {
				latestUpdate = row.UpdatedAt
			}
		}
		segments = append(segments, &usersegmentgreetscriptdto.UserSegmentGreetScriptSegmentItem{
			SegmentKey:  meta.Key,
			SegmentName: segmentDisplayName(meta, httpserver.GetLangFromContext(ctx)),
			StyleKey:    styleKey,
			Lines:       lines,
			SortOrder:   meta.SortOrder,
		})
	}
	res := &usersegmentgreetscriptdto.GetUserSegmentGreetScriptsRes{
		EditLang:          string(editLang),
		EditLangSupported: supported,
		StyleOptions:      styleOptionsForLang(httpserver.GetLangFromContext(ctx)),
		Segments:          segments,
	}
	if !latestUpdate.IsZero() {
		res.UpdatedAt = latestUpdate.Format("2006-01-02 15:04:05")
	}
	return res, nil
}

func SaveScripts(ctx context.Context, req *usersegmentgreetscriptdto.SaveUserSegmentGreetScriptsReq) (*usersegmentgreetscriptdto.SaveUserSegmentGreetScriptsRes, error) {
	if req == nil || len(req.Segments) == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	editLang, supported := cmsEditLang(ctx)
	if !supported {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	allowed := knownSegmentKeys()
	rows, err := cfgdao.ListUserSegmentGreetScriptsFromDB()
	if err != nil {
		return nil, err
	}
	byKey := mapRowsBySegmentKey(rows)
	now := time.Now()
	for _, seg := range req.Segments {
		if seg == nil || seg.SegmentKey == "" {
			continue
		}
		if _, ok := allowed[seg.SegmentKey]; !ok {
			return nil, errercode.CreateCode(errercode.InvalidParam)
		}
		normLines := normalizeScriptLines(seg.Lines)
		styleKey := normalizeStyleKey(seg.StyleKey)
		row := byKey[seg.SegmentKey]
		if row == nil {
			row = &messageentity.UserSegmentGreetScript{
				SegmentKey: seg.SegmentKey,
				StyleKey:   styleKey,
			}
			row.CreatedAt = now
		} else {
			row.StyleKey = styleKey
		}
		encoded := messageentity.EncodeAudienceGreetContentListJSON(normLines)
		switch editLang {
		case lang.LangID:
			row.ContentsId = encoded
		default:
			row.ContentsEn = encoded
		}
		row.UpdatedAt = now
		if row.CreatedAt.IsZero() {
			row.CreatedAt = now
		}
		if err := cfgdao.UpsertUserSegmentGreetScript(row); err != nil {
			return nil, err
		}
		byKey[seg.SegmentKey] = row
	}
	return &usersegmentgreetscriptdto.SaveUserSegmentGreetScriptsRes{Success: true}, nil
}

func cmsEditLang(ctx context.Context) (lang.Lang, bool) {
	parsed := httpserver.GetLangFromContext(ctx)
	switch parsed {
	case lang.LangID:
		return lang.LangID, true
	case lang.LangEN:
		return lang.LangEN, true
	default:
		return lang.LangEN, false
	}
}

func linesForEditLang(row *messageentity.UserSegmentGreetScript, editLang lang.Lang) []string {
	if row == nil {
		return nil
	}
	if editLang == lang.LangID {
		return messageentity.ParseAudienceGreetContentListJSON(row.ContentsId)
	}
	return messageentity.ParseAudienceGreetContentListJSON(row.ContentsEn)
}

func mapRowsBySegmentKey(rows []*messageentity.UserSegmentGreetScript) map[string]*messageentity.UserSegmentGreetScript {
	out := make(map[string]*messageentity.UserSegmentGreetScript, len(rows))
	for _, row := range rows {
		if row == nil || row.SegmentKey == "" {
			continue
		}
		out[row.SegmentKey] = row
	}
	return out
}

func normalizeScriptLines(list []string) []string {
	if len(list) == 0 {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, s := range list {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if utf8.RuneCountInString(s) > messageentity.UserSegmentGreetScriptItemMaxLen {
			s = truncateRunes(s, messageentity.UserSegmentGreetScriptItemMaxLen)
		}
		out = append(out, s)
		if len(out) >= messageentity.UserSegmentGreetScriptMaxItems {
			break
		}
	}
	return out
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max])
}

func normalizeStyleKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	for _, st := range styleCatalog {
		if st.Key == key {
			return key
		}
	}
	return ""
}

func segmentDisplayName(meta segmentMeta, uiLang lang.Lang) string {
	if uiLang == lang.LangZHCN || uiLang == lang.LangZHTW {
		return meta.NameZh
	}
	return meta.NameEn
}

func styleOptionsForLang(uiLang lang.Lang) []*usersegmentgreetscriptdto.UserSegmentGreetScriptStyleOption {
	out := make([]*usersegmentgreetscriptdto.UserSegmentGreetScriptStyleOption, 0, len(styleCatalog))
	zh := uiLang == lang.LangZHCN || uiLang == lang.LangZHTW
	for _, st := range styleCatalog {
		name := st.NameEn
		if zh {
			name = st.NameZh
		}
		out = append(out, &usersegmentgreetscriptdto.UserSegmentGreetScriptStyleOption{
			Key:  st.Key,
			Name: name,
		})
	}
	return out
}