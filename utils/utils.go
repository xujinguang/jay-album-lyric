package utils

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io/ioutil"
	"net/http"
)

// ParseGzip decompress gzip
func ParseGzip(data []byte) ([]byte, error) {
	b := new(bytes.Buffer)
	binary.Write(b, binary.LittleEndian, data)
	r, err := gzip.NewReader(b)
	if err != nil {
		//fmt.Printf("[ParseGzip] NewReader error: %v, maybe data is ungzip, using raw data\n", err)
		return data, nil // 返回原始数据而不是错误
	} else {
		defer r.Close()
		undatas, err := ioutil.ReadAll(r)
		if err != nil {
			fmt.Printf("[ParseGzip] ioutil.ReadAll error: %v, using raw data\n", err)
			return data, nil // 返回原始数据而不是错误
		}
		return undatas, nil
	}
}

// HTTPClient simple httpClient with minimal headers
func HTTPClient(url, ua string) (*http.Request, *http.Client) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", ua)
	// 移除可能导致问题的压缩和其他头部
	// req.Header.Set("Accept-Encoding", "gzip, deflate")
	return req, http.DefaultClient
}
