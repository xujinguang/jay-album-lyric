package utils

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"log"
	"net/http"
	"time"
)

// ParseGzip 尝试解压GZIP数据，如果不是GZIP格式则返回原始数据
func ParseGzip(data []byte) ([]byte, error) {
	// 创建字节缓冲区
	buffer := new(bytes.Buffer)
	if err := binary.Write(buffer, binary.LittleEndian, data); err != nil {
		log.Printf("写入二进制数据失败: %v, 使用原始数据", err)
		return data, nil
	}
	
	// 尝试创建GZIP读取器
	gzipReader, err := gzip.NewReader(buffer)
	if err != nil {
		// 不是GZIP格式，返回原始数据
		return data, nil
	}
	defer gzipReader.Close()
	
	// 读取解压后的数据
	decompressedData, err := io.ReadAll(gzipReader)
	if err != nil {
		log.Printf("读取GZIP数据失败: %v, 使用原始数据", err)
		return data, nil
	}
	
	return decompressedData, nil
}

// HTTPClient 创建配置好的HTTP客户端和请求
func HTTPClient(url, userAgent string) (*http.Request, *http.Client) {
	// 创建HTTP请求
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("创建HTTP请求失败: %v", err)
		return nil, nil
	}
	
	// 设置请求头
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.8,en;q=0.6")
	request.Header.Set("Cache-Control", "no-cache")
	
	// 创建HTTP客户端，设置超时
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	
	return request, client
}
