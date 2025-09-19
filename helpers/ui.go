package helpers

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	
	"jay-album-lyric/albumid"
)

// GenerateUserPrompt 生成用户提示信息
func GenerateUserPrompt(albums []albumid.Album) string {
	var prompt strings.Builder
	prompt.WriteString("可选的专辑列表：\n")
	
	for _, album := range albums {
		prompt.WriteString(fmt.Sprintf("[%s] - %s\n", album.ID, album.AlbumName))
	}
	
	prompt.WriteString("\n请输入专辑ID: ")
	return prompt.String()
}

// GetUserInput 获取用户输入，支持重试
func GetUserInput() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("读取输入失败: %w", err)
	}
	
	// 清理输入（去除换行符和空格）
	return strings.TrimSpace(input), nil
}

// ConfirmSelection 确认用户选择
func ConfirmSelection(album albumid.Album) {
	fmt.Printf("您选择了专辑: %s，请稍等...\n", album.AlbumName)
}

// ShowError 显示错误信息
func ShowError(message string) {
	fmt.Printf("错误: %s\n", message)
}

// ShowSuccess 显示成功信息
func ShowSuccess(message string) {
	fmt.Printf("成功: %s\n", message)
}
