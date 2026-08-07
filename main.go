// go-kit-cli 一个给开发者用的命令行工具箱，把日常零散小工具收进一个二进制里。
// 子命令：
//
//	base64   Base64 编解码
//	url      URL 编解码
//	jwt      解析/签发 JWT（HS256）
//	hash     计算 md5/sha1/sha256 摘要
//	uuid     生成 UUID v4
//	json     美化/压缩 JSON
//	diff     比较两个文本的差异（行级）
//	cron     解释 cron 表达式下次触发时间
//
// 跑 `go-kit-cli help` 看全部子命令。
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		printKitUsage()
		os.Exit(1)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	var err error
	switch cmd {
	case "base64":
		err = kitBase64(args)
	case "url":
		err = kitURL(args)
	case "jwt":
		err = kitJWT(args)
	case "hash":
		err = kitHash(args)
	case "uuid":
		err = kitUUID(args)
	case "json":
		err = kitJSON(args)
	case "diff":
		err = kitDiff(args)
	case "cron":
		err = kitCron(args)
	case "help", "-h", "--help":
		printKitUsage()
	default:
		fmt.Fprintf(os.Stderr, "未知子命令: %s\n", cmd)
		printKitUsage()
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

func printKitUsage() {
	fmt.Println(`go-kit-cli 开发者工具箱

用法:
  go-kit-cli <子命令> [参数]

子命令:
  base64 -d|-e <文本>        Base64 解码/编码
  url    -d|-e <文本>        URL 解码/编码
  jwt    sign|parse <token> [-secret xxx]   签发或解析 JWT
  hash   -a md5|sha1|sha256 <文本>          计算摘要
  uuid                         生成一个 UUID v4
  json   [-c] <文件>           美化(-c 压缩) JSON
  diff   <文件1> <文件2>       行级差异
  cron   "<分 时 日 月 周>"     下次触发时间`)
}

// ----- base64 -----
func kitBase64(args []string) error {
	fs := flag.NewFlagSet("base64", flag.ContinueOnError)
	dec := fs.Bool("d", false, "解码（缺省为编码）")
	_ = fs.Bool("e", false, "编码（默认行为，可省略）")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("需要待处理文本")
	}
	val := strings.Join(rest, " ")
	if *dec {
		b, err := base64.StdEncoding.DecodeString(val)
		if err != nil {
			return err
		}
		fmt.Println(string(b))
	} else {
		fmt.Println(base64.StdEncoding.EncodeToString([]byte(val)))
	}
	return nil
}

// ----- url -----
func kitURL(args []string) error {
	fs := flag.NewFlagSet("url", flag.ContinueOnError)
	dec := fs.Bool("d", false, "解码")
	if err := fs.Parse(args); err != nil {
		return err
	}
	val := strings.Join(fs.Args(), " ")
	if *dec {
		out, err := url.QueryUnescape(val)
		if err != nil {
			return err
		}
		fmt.Println(out)
	} else {
		fmt.Println(url.QueryEscape(val))
	}
	return nil
}

// ----- hash -----
func kitHash(args []string) error {
	fs := flag.NewFlagSet("hash", flag.ContinueOnError)
	algo := fs.String("a", "sha256", "算法: md5|sha1|sha256")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("需要待哈希文本")
	}
	val := []byte(strings.Join(rest, " "))
	var sum []byte
	switch *algo {
	case "md5":
		h := md5.Sum(val)
		sum = h[:]
	case "sha1":
		h := sha1.Sum(val)
		sum = h[:]
	case "sha256":
		h := sha256.Sum256(val)
		sum = h[:]
	default:
		return fmt.Errorf("不支持的算法: %s", *algo)
	}
	fmt.Println(hex.EncodeToString(sum))
	return nil
}

// ----- uuid -----
func kitUUID(args []string) error {
	id, err := newUUID()
	if err != nil {
		return err
	}
	fmt.Println(id)
	return nil
}

// newUUID 生成 RFC 4122 版本 4 的 UUID，第 13 位固定为 4，第 17 位置 8/9/a/b。
func newUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// ----- json -----
func kitJSON(args []string) error {
	fs := flag.NewFlagSet("json", flag.ContinueOnError)
	compress := fs.Bool("c", false, "压缩为单行")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	var raw []byte
	var err error
	if len(rest) > 0 {
		raw, err = os.ReadFile(rest[0])
	} else {
		raw, err = io.ReadAll(os.Stdin)
	}
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if *compress {
		if err := json.Compact(&out, raw); err != nil {
			return err
		}
	} else {
		if err := json.Indent(&out, raw, "", "  "); err != nil {
			return err
		}
	}
	fmt.Println(out.String())
	return nil
}

// ----- jwt -----
// signJWT 用 HS256 对一个 claims 集合签发 token。
func signJWT(claims map[string]any, secret string) (string, error) {
	header := map[string]any{"alg": "HS256", "typ": "JWT"}
	ph, _ := json.Marshal(header)
	pc, _ := json.Marshal(claims)
	seg := func(b []byte) string {
		return base64.RawURLEncoding.EncodeToString(b)
	}
	signing := seg(ph) + "." + seg(pc)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signing + "." + sig, nil
}

// parseJWT 校验签名并解出 claims。
func parseJWT(token, secret string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("token 格式不对")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expect := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expect), []byte(parts[2])) {
		return nil, fmt.Errorf("签名校验失败")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, err
	}
	return claims, nil
}

func kitJWT(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("需要 sign 或 parse")
	}
	mode := args[0]
	fs := flag.NewFlagSet("jwt", flag.ContinueOnError)
	secret := fs.String("secret", "secret", "签名密钥")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	switch mode {
	case "sign":
		claims := map[string]any{
			"iat": time.Now().Unix(),
			"exp": time.Now().Add(time.Hour).Unix(),
			"sub": "go-kit-cli",
		}
		tok, err := signJWT(claims, *secret)
		if err != nil {
			return err
		}
		fmt.Println(tok)
	case "parse":
		rest := fs.Args()
		if len(rest) == 0 {
			return fmt.Errorf("需要 token")
		}
		claims, err := parseJWT(rest[0], *secret)
		if err != nil {
			return err
		}
		b, _ := json.MarshalIndent(claims, "", "  ")
		fmt.Println(string(b))
	default:
		return fmt.Errorf("jwt 子模式仅支持 sign/parse")
	}
	return nil
}

// ----- diff -----
// lineDiff 返回两个字符串数组之间的差异行（带 +/- 前缀）。
func lineDiff(a, b []string) []string {
	// 简单 LCS 行级差异
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < m && j < n {
		if a[i] == b[j] {
			out = append(out, "  "+a[i])
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			out = append(out, "- "+a[i])
			i++
		} else {
			out = append(out, "+ "+b[j])
			j++
		}
	}
	for ; i < m; i++ {
		out = append(out, "- "+a[i])
	}
	for ; j < n; j++ {
		out = append(out, "+ "+b[j])
	}
	return out
}

func kitDiff(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("需要两个文件路径")
	}
	a, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	b, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	la := strings.Split(strings.TrimRight(string(a), "\n"), "\n")
	lb := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	for _, l := range lineDiff(la, lb) {
		fmt.Println(l)
	}
	return nil
}

// ----- cron -----
// cronParts 解析 "分 时 日 月 周" 五个字段。
type cronSpec struct {
	minute, hour, dom, month, dow map[int]bool
}

func parseCron(s string) (cronSpec, error) {
	f := strings.Fields(s)
	if len(f) != 5 {
		return cronSpec{}, fmt.Errorf("cron 需要 5 个字段")
	}
	mk := func(field string, lo, hi int) (map[int]bool, error) {
		set := map[int]bool{}
		for _, part := range strings.Split(field, ",") {
			// 支持 step */n 与 a-b/n
			step := 1
			if slash := strings.Index(part, "/"); slash >= 0 {
				fmt.Sscanf(part[slash+1:], "%d", &step)
				part = part[:slash]
			}
			if part == "*" {
				for i := lo; i <= hi; i += step {
					set[i] = true
				}
				continue
			}
			if dash := strings.Index(part, "-"); dash >= 0 {
				var a, b int
				fmt.Sscanf(part[:dash], "%d", &a)
				fmt.Sscanf(part[dash+1:], "%d", &b)
				for i := a; i <= b; i += step {
					set[i] = true
				}
			} else {
				var v int
				fmt.Sscanf(part, "%d", &v)
				set[v] = true
			}
		}
		return set, nil
	}
	var c cronSpec
	var err error
	if c.minute, err = mk(f[0], 0, 59); err != nil {
		return c, err
	}
	if c.hour, err = mk(f[1], 0, 23); err != nil {
		return c, err
	}
	if c.dom, err = mk(f[2], 1, 31); err != nil {
		return c, err
	}
	if c.month, err = mk(f[3], 1, 12); err != nil {
		return c, err
	}
	if c.dow, err = mk(f[4], 0, 6); err != nil {
		return c, err
	}
	return c, nil
}

// nextCron 从 now 起找下一个满足条件的时刻（最多往后探 4 年）。
func nextCron(c cronSpec, now time.Time) (time.Time, bool) {
	t := now.Add(time.Minute).Truncate(time.Minute)
	limit := t.AddDate(4, 0, 0)
	for t.Before(limit) {
		if c.minute[t.Minute()] && c.hour[t.Hour()] && c.dom[t.Day()] &&
			c.month[int(t.Month())] && c.dow[int(t.Weekday())] {
			return t, true
		}
		t = t.Add(time.Minute)
	}
	return t, false
}

func kitCron(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("需要 cron 表达式，如 \"0 9 * * 1-5\"")
	}
	c, err := parseCron(strings.Join(args, " "))
	if err != nil {
		return err
	}
	t, ok := nextCron(c, time.Now())
	if !ok {
		return fmt.Errorf("4 年内找不到匹配时间")
	}
	fmt.Println(t.Format("2006-01-02 15:04"))
	return nil
}
