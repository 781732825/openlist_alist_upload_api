# OpenList 文件上传工具

这是一个使用 Go 语言编写的简单命令行工具，用于登录 OpenList/AList 服务并上传文件。

## 功能

- 使用令牌进行身份验证
- 上传文件到指定目录
- 显示上传进度
- 自动计算文件MD5、SHA1和SHA256哈希值

## 使用方法

1. 编译程序：
   ```
   go build -o openlist_uploader
   ```

2. 运行程序：
   ```
   ./openlist_uploader
   ```

3. 按照提示选择操作并输入文件路径进行上传


Linux环境下建议的完整步骤

   ```
   mv openlist_upload  /usr/bin/openlist_upload
   cd /usr/bin/
   chmod +x openlist_upload
   ./openlist_upload
   cd ~/.config/OpenlistAPI/
   nano config.json
   ```
   1、编辑config.json中的服务器IP、令牌、上传目录后进行保存。
   2、随后在需要任意需要上传目录的文件中，使用 openlist_upload xxxxx.zip 即可上传。

## 配置

主要配置参数在程序开头的常量中定义：

- `serverURL`: OpenList 服务器地址
- `token`: 认证令牌
- `uploadDir`: 上传目标目录 【请注意：不建议使用中文目录，使用中文目录可能导致上传问题。】

## 注意事项

- 【重要】：确保文件路径正确
- 【重要】：确保要上传的openlist服务器的目录不存在中文
- 【重要】：确保openlist网盘服务器不对外公开，避免数据被其他用户下载。
- 【重要】：确保openlist的令牌正确，可在【设置】->【其他】->【令牌】进行查看令牌。
- 大文件上传可能需要较长时间
- 默认上传路径为 "/123/{文件名}"
- 如果遇到上传问题，请检查 AList 服务器配置和存储路径是否匹配
- 程序会自动计算文件哈希值，这可能会对大文件产生额外的处理时间
- 【重要】：docker版的openlist的版本建议使用 【openlist:v4.0.2-aria2】/【openlistteam/openlist:v4.0.2-aria2】，使用宝塔默认的openlist版本可能会导致实际上传到openlist的文件为 0 KB。



## 编译程序

- 提供常用系统已编译好的 二进制程序 ，可在build目录内直接进行下载执行即可。
