package request

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"jay-album-lyric/utils"
	"os"
	"regexp"
	"time"
)

var (
	albumExp       = regexp.MustCompile(`<textarea id="song-list-pre-data" style="display:none;">(.*)<\/textarea>`)
	lyricExp       = regexp.MustCompile(`\[.*\]`)
	ua             = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/59.0.3071.36 Safari/537.36"
	mobileUa       = "Mozilla/5.0 (iPhone; CPU iPhone OS 11_0 like Mac OS X) AppleWebKit/604.1.38 (KHTML, like Gecko) Version/11.0 Mobile/15A372 Safari/604.1"
	lyricAPI       = "https://music.163.com/api/song/media?id="
	AlbumAPI       = "https://music.163.com/album?id="
	MobileAlbumAPI = "https://music.163.com/m/album?id="
)

type song struct {
	Name string
	ID   string // 改为string类型以匹配JSON
}

type lyric struct {
	Lyric string
}

// HTTPGet export HTTPGet func
func HTTPGet(url, albumName string) (content string) {
	var songList []song
	lyricChan := make(chan string)
	req, client := utils.HTTPClient(url, ua)
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("http get error.", err)
		return
	}
	defer res.Body.Close()

	// 打印响应头用于调试
	fmt.Printf("[DEBUG] Response Status: %s\n", res.Status)
	fmt.Printf("[DEBUG] Content-Encoding: %s\n", res.Header.Get("Content-Encoding"))
	fmt.Printf("[DEBUG] Content-Type: %s\n", res.Header.Get("Content-Type"))

	data, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println("http read error.", err)
		return
	}
	decompressData, err := utils.ParseGzip(data)
	if err != nil {
		fmt.Println(err)
		return
	}

	// get matched array
	submatch := albumExp.FindSubmatch([]byte(decompressData))
	if submatch == nil || len(submatch) < 2 {
		fmt.Println("[ERROR] Failed to find song list in HTML response")
		fmt.Printf("[DEBUG] HTML content length: %d\n", len(decompressData))
		// 打印前500个字符用于调试
		if len(decompressData) > 500 {
			fmt.Printf("[DEBUG] HTML preview: %s\n", string(decompressData[:500]))
		} else {
			fmt.Printf("[DEBUG] HTML content: %s\n", string(decompressData))
		}
		return
	}
	content = string(submatch[1])
	json.Unmarshal([]byte(content), &songList)
	for _, song := range songList {
		tStart := time.Now().UnixNano() / 1e6
		//fmt.Println(song.Name, "'s id is ", song.ID)
		go getLyric(lyricAPI+song.ID, lyricChan)

		// check whether album direction exist or not
		if _, err := os.Stat("./" + albumName); os.IsNotExist(err) {
			os.Mkdir(albumName, 0777)
		}

		fileName := albumName + "/" + song.Name + ".lrc"
		file, err := os.Create(fileName)
		if err != nil {
			fmt.Println("create file failed.", err)
			return
		}
		file.Write([]byte(<-lyricChan))
		tEnd := time.Now().UnixNano() / 1e6
		t := fmt.Sprintf("%d", tEnd-tStart)
		fmt.Println(song.Name + " saved in " + t + "ms")
	}
	close(lyricChan)
	return
}

func getLyric(url string, lyricChan chan string) {
	var lyricContent lyric
	req, client := utils.HTTPClient(url, ua)
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("http get error.", err)
		lyricChan <- ""
		return
	}
	defer res.Body.Close()
	data, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println("http read error.", err)
		lyricChan <- ""
		return
	}
	unzipedData, err := utils.ParseGzip(data)
	if err != nil {
		fmt.Println("[getLyric] ParseGzip error:", err)
		lyricChan <- ""
		return
	}
	content := string(unzipedData)

	err = json.Unmarshal([]byte(content), &lyricContent)
	if err != nil {
		fmt.Printf("[getLyric] JSON unmarshal error: %v\n", err)
		lyricChan <- ""
		return
	}
	// 保持原始LRC格式，不移除时间标签
	// lyricContent.Lyric = lyricExp.ReplaceAllString(lyricContent.Lyric, "")
	lyricChan <- lyricContent.Lyric
}
