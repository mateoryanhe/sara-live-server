package entity

// Init 通话相关表迁移与 syndb 注册
func Init() {
	initCallOrder()
	initCallUser()
	initCallScreenshot()
}
