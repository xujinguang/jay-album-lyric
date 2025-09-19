package albumid

// Album 专辑信息结构体
type Album struct {
	ID        string // 用户选择的ID
	AlbumID   string // 网易云音乐专辑ID  
	AlbumName string // 专辑名称
}

// AvailableAlbums 可选的专辑列表（按时间顺序）
var AvailableAlbums = []Album{
	{"1", "18918", "Jay"},
	{"2", "18915", "范特西"},
	{"3", "18907", "八度空间"},
	{"4", "18905", "叶惠美"},
	{"5", "18903", "七里香"},
	{"6", "18896", "十一月的萧邦"},
	{"7", "18893", "依然范特西"},
	{"8", "18886", "我很忙"},
	{"9", "18877", "魔杰座"},
	{"10", "18875", "跨时代"},
	{"11", "18869", "惊叹号"},
	{"12", "2263029", "十二新作"},
	{"13", "3084335", "哎呦，不错哦"},
	{"14", "34720827", "周杰伦的床边故事"},
	{"15", "37251353", "等你下课"},
	{"16", "38721188", "不爱我就拉倒"},
}

// GetAlbumByID 根据用户输入的ID获取专辑信息
func GetAlbumByID(userInputID string) (Album, bool) {
	for _, album := range AvailableAlbums {
		if userInputID == album.ID {
			return album, true
		}
	}
	return Album{}, false
}

// IsValidAlbumID 检查用户输入的ID是否有效
func IsValidAlbumID(userInputID string) bool {
	_, found := GetAlbumByID(userInputID)
	return found
}