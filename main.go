package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var 全局_IP地址 = "http://192.168.10.200:5244"
var 全局_Token = "alist-37338c31-91b4-4833-847e-b94415d253b4Q6s7FbEO0h2oWiS9GS7NejVqzcCIv3UBtGnGMtPJxxiClH4aUB2eRQJwhb1nbQDg"
var 全局_上传目录 = "/123"

type Config struct {
	IP地址  string `json:"ip_address"`
	Token string `json:"token"`
	上传目录  string `json:"upload_directory"`
}

type TaskResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Task struct {
			ID         string  `json:"id"`
			Name       string  `json:"name"`
			State      int     `json:"state"`
			Status     string  `json:"status"`
			Progress   float64 `json:"progress"`
			TotalBytes int64   `json:"total_bytes"`
			Error      string  `json:"error"`
		} `json:"task"`
	} `json:"data"`
}

func main() {
	// 检查并加载配置文件
	checkAndLoadConfig()

	// 检查命令行参数
	if len(os.Args) < 2 {
		fmt.Println("使用方法: ./openlist_api <文件路径>")
		return
	}

	// 获取要上传的文件路径
	filePath := os.Args[1]

	// 将相对路径转换为绝对路径
	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		fmt.Printf("警告: 无法获取绝对路径: %v，将使用原始路径\n", err)
	} else {
		filePath = absFilePath
		fmt.Printf("使用绝对路径: %s\n", filePath)
	}

	// 检查文件是否存在和可访问
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		fmt.Printf("错误: 无法访问文件 %s: %v\n", filePath, err)
		return
	}

	if fileInfo.IsDir() {
		fmt.Printf("错误: %s 是一个目录，不是文件\n", filePath)
		return
	}

	fileSize := fileInfo.Size()
	fmt.Printf("文件大小: %d 字节\n", fileSize)

	// 获取文件名
	fileName := filepath.Base(filePath)

	// 构建目标路径并进行URL编码
	targetPath := 全局_上传目录 + "/" + fileName
	fmt.Println("上传的文件保存到：", targetPath)
	encodedPath := urlEncode(targetPath)

	// 开始计时
	startTime := time.Now()

	// 上传文件
	uploadFile(filePath, encodedPath, fileSize)

	// 计算并显示用时
	duration := time.Since(startTime)
	fmt.Printf("上传完成，总用时: %v\n", duration)
}

// 获取用户配置目录
func getUserConfigDir() (string, error) {
	var configDir string

	// 根据不同操作系统获取合适的配置目录
	switch runtime.GOOS {
	case "windows":
		// 在Windows上使用"我的文档"目录
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		// 我的文档通常在 %USERPROFILE%\Documents
		configDir = filepath.Join(home, "Documents", "OpenlistAPI")
	case "darwin":
		// macOS上使用Library/Application Support目录
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(home, "Library", "Application Support", "OpenlistAPI")
	default:
		// Linux和其他系统使用~/.config目录
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(home, ".config", "OpenlistAPI")
	}

	// 确保目录存在
	err := os.MkdirAll(configDir, 0755)
	if err != nil {
		return "", err
	}

	return configDir, nil
}

func checkAndLoadConfig() {
	// 获取配置目录
	configDir, err := getUserConfigDir()
	if err != nil {
		fmt.Printf("获取配置目录失败: %v，将使用当前目录\n", err)
		configDir = "."
	}

	configFile := filepath.Join(configDir, "config.json")

	// 检查配置文件是否存在
	_, err = os.Stat(configFile)
	if os.IsNotExist(err) {
		// 直接硬编码JSON字符串确保格式正确
		jsonContent := `{
  "ip_address": "` + 全局_IP地址 + `",
  "token": "` + 全局_Token + `",
  "upload_directory": "` + 全局_上传目录 + `"
}`

		// 使用os.WriteFile直接写入字符串
		err = os.WriteFile(configFile, []byte(jsonContent), 0644)
		if err != nil {
			fmt.Printf("保存配置文件时出错: %v\n", err)
			return
		}

		fmt.Printf("已创建默认配置文件: %s\n", configFile)
		fmt.Println("请对其进行必要的修改后重新运行程序。")

	} else if err == nil {
		// 读取现有配置文件
		configData, err := os.ReadFile(configFile)
		if err != nil {
			fmt.Printf("读取配置文件时出错: %v\n", err)
			return
		}

		// 使用map来解析，验证JSON内容
		var configMap map[string]interface{}
		err = json.Unmarshal(configData, &configMap)
		if err != nil {
			fmt.Printf("解析配置文件JSON格式时出错: %v\n", err)
			return
		}

		var config Config
		err = json.Unmarshal(configData, &config)
		if err != nil {
			fmt.Printf("解析配置文件时出错: %v\n", err)
			return
		}

		// 手动设置上传目录，如果为空
		if config.上传目录 == "" {
			if uploadDir, ok := configMap["upload_directory"].(string); ok {
				config.上传目录 = uploadDir
			}
		}

		// 输出调试信息
		fmt.Printf("Openlist服务器地址=%s\nOpenList令牌=%s\n存储库目录=%s\n",
			config.IP地址, config.Token, config.上传目录)

		// 更新全局变量
		全局_IP地址 = config.IP地址
		全局_Token = config.Token
		全局_上传目录 = config.上传目录

		// 如果配置文件中没有upload_directory，则更新配置文件
		if _, ok := configMap["upload_directory"]; !ok {
			// 添加upload_directory字段
			configMap["upload_directory"] = 全局_上传目录

			// 重新写入配置文件
			updatedData, err := json.MarshalIndent(configMap, "", "  ")
			if err != nil {
				fmt.Printf("更新配置文件时出错: %v\n", err)
			} else {
				err = os.WriteFile(configFile, updatedData, 0644)
				if err != nil {
					fmt.Printf("保存更新后的配置文件时出错: %v\n", err)
				} else {
					fmt.Println("已更新配置文件，添加了upload_directory字段")
				}
			}
		}

		fmt.Printf("使用配置文件: %s\n", configFile)
	} else {
		fmt.Printf("检查配置文件时出错: %v\n", err)
	}
}

func urlEncode(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "%2F")
}

func uploadFile(filePath, encodedPath string, fileSize int64) {
	// 测试文件是否可读
	testFile, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("打开文件失败: %v\n", err)
		return
	}

	// 读取前10个字节来测试文件可读性
	testBuf := make([]byte, 10)
	_, err = testFile.Read(testBuf)
	testFile.Close()

	if err != nil && err != io.EOF {
		fmt.Printf("文件读取测试失败: %v\n", err)
		return
	}

	// 重新打开文件用于上传
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("重新打开文件失败: %v\n", err)
		return
	}
	defer file.Close()

	// 使用缓冲读取器
	bufReader := bufio.NewReaderSize(file, 1024*1024) // 1MB 缓冲区

	url := 全局_IP地址 + "/api/fs/put"
	method := "PUT"

	// 创建请求，使用缓冲读取器
	req, err := http.NewRequest(method, url, createProgressReader(bufReader, fileSize))
	if err != nil {
		fmt.Printf("创建请求失败: %v\n", err)
		return
	}

	req.Header.Add("Authorization", 全局_Token)
	req.Header.Add("File-Path", encodedPath)
	req.Header.Add("As-Task", "true")
	req.Header.Add("Content-Length", fmt.Sprintf("%d", fileSize))
	req.Header.Add("Content-Type", "application/octet-stream")

	// 设置较长的超时时间
	client := &http.Client{
		Timeout: 30 * time.Minute,
	}

	res, err := client.Do(req)
	if err != nil {
		fmt.Printf("发送请求失败: %v\n", err)
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("读取响应失败: %v\n", err)
		return
	}

	// 打印响应状态码和原始内容
	fmt.Printf("HTTP状态码: %d\n", res.StatusCode)

	// 解析并简化输出上传结果
	var response TaskResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Printf("解析响应失败: %v\n原始响应: %s\n", err, string(body))
		return
	}

	// 格式化输出结果
	if response.Code == 200 {
		fmt.Printf("上传状态: %s\n", response.Message)
		fmt.Printf("任务ID: %s\n", response.Data.Task.ID)
		fmt.Printf("任务名称: %s\n", response.Data.Task.Name)
		fmt.Printf("文件大小: %d 字节\n", response.Data.Task.TotalBytes)

		// 检查文件大小是否为0
		if response.Data.Task.TotalBytes == 0 {
			fmt.Println("警告: 服务器报告上传的文件大小为0字节!")
		}
	} else {
		fmt.Printf("上传失败: %s\n", string(body))
	}
}

// 创建带进度显示的读取器
type progressReader struct {
	io.Reader
	total    int64
	read     int64
	lastTime time.Time
	lastRead int64
}

func createProgressReader(reader io.Reader, total int64) io.Reader {
	return &progressReader{
		Reader:   reader,
		total:    total,
		lastTime: time.Now(),
		lastRead: 0,
	}
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.Reader.Read(p)
	pr.read += int64(n)

	now := time.Now()
	if now.Sub(pr.lastTime) >= time.Second {
		// 计算速度
		bytesPerSecond := float64(pr.read-pr.lastRead) / now.Sub(pr.lastTime).Seconds()
		percentage := float64(pr.read) / float64(pr.total) * 100

		fmt.Printf("\r上传进度: %.2f%% (%d/%d 字节, %.2f KB/秒)",
			percentage, pr.read, pr.total, bytesPerSecond/1024)

		pr.lastTime = now
		pr.lastRead = pr.read
	}

	if err == io.EOF {
		fmt.Println() // 换行
	}

	return n, err
}
