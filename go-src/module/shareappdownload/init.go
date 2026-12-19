package shareappdownload

func Init() {
	ReloadShareDownloadMemory()
	reloadSofieShareMemory()
	reloadLiveRoomShareMemory()
}

// ReloadShareDownloadMemory 重载分享文案与 APK URL 缓存.
func ReloadShareDownloadMemory() {
	reloadCfgMemory()
	RefreshOfficialApkDownloadUrl()
}
