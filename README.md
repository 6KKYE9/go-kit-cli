# go-kit-cli

JSON 美化、JWT 解码、cron 折算……零碎需求装一堆工具又嫌重，一个命令全包了。

## 安装

```bash
go build -o go-kit-cli.exe
```

## 子命令

### base64

```bash
go-kit-cli base64 -e "hello"     # 编码
go-kit-cli base64 -d "aGVsbG8="  # 解码
```

### url

```bash
go-kit-cli url -e "a/b c"        # a%2Fb%20c
go-kit-cli url -d "a%2Fb"        # a/b
```

### hash

```bash
go-kit-cli hash -a sha256 "hello"
go-kit-cli hash -a md5 "hello"
```

### uuid

```bash
go-kit-cli uuid        # 生成一个 RFC 4122 v4 UUID
```

### json

```bash
echo '{"a":1}' | go-kit-cli json          # 美化
go-kit-cli json -c data.json              # 压缩成单行
```

### jwt

```bash
go-kit-cli jwt sign -secret mykey         # 用 HS256 签发
go-kit-cli jwt parse <token> -secret mykey  # 校验签名并解出 claims
```

### diff

```bash
go-kit-cli diff old.txt new.txt           # 行级差异，带 -/+ 前缀
```

### cron

```bash
go-kit-cli cron "0 9 * * 1-5"             # 下次触发时间
go-kit-cli cron "*/15 9 * * *"             # 支持 */n 步长
```

## 说明

零依赖纯 Go，标准库实现。JWT 默认 HS256，cron 表达式支持 `*`、`a-b`、`*/n`、`,` 组合。
