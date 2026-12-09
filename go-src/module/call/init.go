package call

// Init 通话模块初始化
func Init() {
	initCallOrderWatch()
	initLiveRoomCallJoinNotify()
	initCallBillingLogFlush()
	initCallScreenshotCleanup()
}
