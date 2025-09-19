package main

import (
	"log"
	
	"jay-album-lyric/albumid"
	"jay-album-lyric/helpers"
	"jay-album-lyric/request"
)

func main() {
	// 初始化日志
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	for {
		// 显示用户提示
		prompt := helpers.GenerateUserPrompt(albumid.AvailableAlbums)
		print(prompt)
		
		// 获取用户输入
		userInput, err := helpers.GetUserInput()
		if err != nil {
			helpers.ShowError("获取输入失败: " + err.Error())
			continue
		}
		
		// 验证用户输入
		if !albumid.IsValidAlbumID(userInput) {
			helpers.ShowError("无效的专辑ID，请重新输入")
			continue
		}
		
		// 获取专辑信息
		selectedAlbum, found := albumid.GetAlbumByID(userInput)
		if !found {
			helpers.ShowError("未找到指定的专辑")
			continue
		}
		
		// 确认选择并开始下载
		helpers.ConfirmSelection(selectedAlbum)
		
		err = request.DownloadAlbumLyrics(selectedAlbum.AlbumID, selectedAlbum.AlbumName)
		if err != nil {
			helpers.ShowError("下载失败: " + err.Error())
			continue
		}
		
		helpers.ShowSuccess("专辑歌词下载完成！")
		break
	}
}
