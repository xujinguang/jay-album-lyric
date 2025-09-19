package request

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"time"
	
	"jay-album-lyric/utils"
)

// 常量定义
const (
	desktopUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/59.0.3071.36 Safari/537.36"
	mobileUserAgent  = "Mozilla/5.0 (iPhone; CPU iPhone OS 11_0 like Mac OS X) AppleWebKit/604.1.38 (KHTML, like Gecko) Version/11.0 Mobile/15A372 Safari/604.1"
	lyricAPIURL      = "https://music.163.com/api/song/media?id="
	albumAPIURL      = "https://music.163.com/album?id="
	mobileAlbumAPIURL = "https://music.163.com/m/album?id="
)

// 正则表达式编译
var (
	songListRegex = regexp.MustCompile(`<textarea id="song-list-pre-data" style="display:none;">(.*)<\/textarea>`)
	lyricTimeRegex = regexp.MustCompile(`\[.*\]`)
)

// Song 歌曲信息结构体
type Song struct {
	Name string `json:"name"` // 歌曲名称
	ID   string `json:"id"`   // 歌曲ID
}

// LyricResponse 歌词API响应结构体
type LyricResponse struct {
	Lyric string `json:"lyric"` // 歌词内容
}

// DownloadAlbumLyrics 下载专辑的所有歌词文件
func DownloadAlbumLyrics(albumID, albumName string) error {
	log.Printf("开始下载专辑 %s 的歌词", albumName)
	
	// 构建专辑URL
	albumURL := albumAPIURL + albumID
	
	// 获取歌曲列表
	songList, err := fetchSongList(albumURL)
	if err != nil {
		return fmt.Errorf("获取歌曲列表失败: %w", err)
	}
	
	if len(songList) == 0 {
		return fmt.Errorf("专辑 %s 中没有找到歌曲", albumName)
	}
	
	log.Printf("找到 %d 首歌曲，开始下载歌词", len(songList))
	
	// 确保目录存在
	lyricDir := fmt.Sprintf("lyric/%s", albumName)
	if err := ensureDirectoryExists(lyricDir); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	
	// 下载每首歌的歌词
	for i, song := range songList {
		log.Printf("[%d/%d] 正在下载: %s", i+1, len(songList), song.Name)
		
		startTime := time.Now()
		lyricContent, err := fetchSongLyric(song.ID)
		if err != nil {
			log.Printf("警告: 下载歌曲 %s 的歌词失败: %v", song.Name, err)
			continue
		}
		
		// 保存歌词文件
		fileName := fmt.Sprintf("%s/%s.lrc", lyricDir, song.Name)
		if err := saveLyricToFile(fileName, lyricContent); err != nil {
			log.Printf("警告: 保存歌曲 %s 的歌词失败: %v", song.Name, err)
			continue
		}
		
		duration := time.Since(startTime)
		log.Printf("✓ %s 保存完成 (耗时: %dms)", song.Name, duration.Nanoseconds()/1e6)
	}
	
	log.Printf("专辑 %s 歌词下载完成", albumName)
	return nil
}

// fetchSongList 从专辑页面获取歌曲列表
func fetchSongList(albumURL string) ([]Song, error) {
	req, client := utils.HTTPClient(albumURL, desktopUserAgent)
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	decompressedData, err := utils.ParseGzip(data)
	if err != nil {
		return nil, fmt.Errorf("解压数据失败: %w", err)
	}

	// 提取歌曲列表JSON
	matches := songListRegex.FindSubmatch([]byte(decompressedData))
	if len(matches) < 2 {
		return nil, fmt.Errorf("未在HTML中找到歌曲列表数据")
	}

	var songList []Song
	if err := json.Unmarshal(matches[1], &songList); err != nil {
		return nil, fmt.Errorf("解析歌曲列表JSON失败: %w", err)
	}

	return songList, nil
}

// fetchSongLyric 获取单首歌曲的歌词
func fetchSongLyric(songID string) (string, error) {
	lyricURL := lyricAPIURL + songID
	req, client := utils.HTTPClient(lyricURL, desktopUserAgent)
	
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	decompressedData, err := utils.ParseGzip(data)
	if err != nil {
		return "", fmt.Errorf("解压数据失败: %w", err)
	}

	var lyricResp LyricResponse
	if err := json.Unmarshal(decompressedData, &lyricResp); err != nil {
		return "", fmt.Errorf("解析歌词JSON失败: %w", err)
	}

	return lyricResp.Lyric, nil
}

// ensureDirectoryExists 确保目录存在，如果不存在则创建
func ensureDirectoryExists(dirPath string) error {
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("创建目录失败: %w", err)
		}
		log.Printf("创建目录: %s", dirPath)
	}
	return nil
}

// saveLyricToFile 将歌词内容保存到文件
func saveLyricToFile(fileName, content string) error {
	file, err := os.Create(fileName)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(content); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}
