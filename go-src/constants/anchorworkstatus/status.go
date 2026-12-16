package anchorworkstatus

// 主播工作状态(one_to_one_rooms.anchor_work_status).
const (
	Offline uint8 = 0 // 离线
	Working uint8 = 1 // 工作(上班)
)

func IsValid(v uint8) bool {
	return v == Offline || v == Working
}