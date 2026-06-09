/*
 * @Description: 版本号处理工具包
 * @Date: 2024-12-11 16:03:06
 *
 * 支持的版本格式：
 *   - 标准语义版本: 1.2.3, v1.2.3, V1.2.3
 *   - 带后缀版本:   1.2.3-alpha, 1.2.3-beta.1, 1.2.3-rc.1
 *   - 带构建元数据: 1.2.3+build.1（元数据被忽略，不参与比较）
 *   - Maven 风格:  1.2.3-SNAPSHOT, 1.2.3.RELEASE, 1.2.3.Final
 *   - 混合格式:    1.0a1, 2.0b3, 3.0m2
 *
 * 后缀优先级（从低到高）：
 *   alpha(a) < beta(b) < milestone(m) < rc=cr < snapshot < release=final=ga < sp
 */

package versionkit

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Version 结构体表示一个版本号
type Version struct {
	Org    string `json:"org"`              // 原始版本字符串
	Nums   []int  `json:"nums,omitempty"`   // 版本号数字部分（主.次.补丁等）
	Suffix string `json:"suffix,omitempty"` // 版本号后缀（如 alpha、beta）
}

// token 结构体用于解析和比较版本号的各个部分
type token struct {
	link  bool   // 连接符类型：true 代表 '-', false 代表 '.'
	num   int    // 数字值（isnum=true 时有效）
	str   string // 字符串值（isnum=false 时有效）
	isnum bool   // 是否为数字类型的 token
}

var (
	// suffixs 定义了已知版本后缀的优先级权重（数字越大优先级越高）
	suffixs = map[string]int{
		"alpha":     1,
		"beta":      2,
		"milestone": 3,
		"rc":        4,
		"cr":        4,
		"snapshot":  5,
		"release":   6,
		"final":     6,
		"ga":        6,
		"sp":        7,
	}

	// numStrReg 匹配连续的数字或字母序列（用于解析混合格式如 1a2b3）
	numStrReg = regexp.MustCompile(`(\d+|[a-zA-Z]+)`)
)

// String 返回版本的原始字符串表示
func (ver *Version) String() string {
	return ver.Org
}

// Major 返回主版本号（第一位），若不存在返回 0
func (ver *Version) Major() int {
	if len(ver.Nums) > 0 {
		return ver.Nums[0]
	}
	return 0
}

// Minor 返回次版本号（第二位），若不存在返回 0
func (ver *Version) Minor() int {
	if len(ver.Nums) > 1 {
		return ver.Nums[1]
	}
	return 0
}

// Patch 返回补丁版本号（第三位），若不存在返回 0
func (ver *Version) Patch() int {
	if len(ver.Nums) > 2 {
		return ver.Nums[2]
	}
	return 0
}

// Format 以 "主.次.补丁" 格式返回标准化版本字符串
// 例如 "v1.2" 会格式化为 "1.2.0"
func (ver *Version) Format() string {
	nums := make([]int, 3)
	copy(nums, ver.Nums)
	parts := make([]string, 3)
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	result := strings.Join(parts, ".")
	if ver.Suffix != "" {
		result += "-" + ver.Suffix
	}
	return result
}

// compare 比较两个 token 的大小关系
// 返回值：正数表示 t > t2，负数表示 t < t2，零表示相等
func (t token) compare(t2 token) int {
	// 数字与字符串比较：数字 > 字符串
	if t.isnum && !t2.isnum {
		return 1
	}
	if !t.isnum && t2.isnum {
		return -1
	}

	// 都是数字：先比数值，再比连接符
	if t.isnum && t2.isnum {
		if t.num != t2.num {
			return t.num - t2.num
		}
		if t.link != t2.link {
			if !t.link {
				return 1 // '.' 连接的数字优先级更高
			}
			return -1
		}
		return 0
	}

	// 都是字符串：使用后缀优先级表比较，未知后缀按字典序
	if t.str != t2.str {
		w1, ok1 := suffixs[strings.ToLower(t.str)]
		w2, ok2 := suffixs[strings.ToLower(t2.str)]
		if ok1 && ok2 {
			return w1 - w2
		}
		if ok1 {
			return -1 // 已知后缀 < 未知后缀
		}
		if ok2 {
			return 1
		}
		// 都是未知后缀，按字典序
		if t.str > t2.str {
			return 1
		}
		return -1
	}

	// 字符串相同，比较连接符类型
	if t.link != t2.link {
		if t.num != 0 {
			if !t.link {
				return 1
			}
			return -1
		}
		if t.str != "" {
			if t.link {
				return 1 // '-' 连接的字符串优先级更高
			}
			return -1
		}
	}
	return 0
}

// compareToken 比较两组 token 序列的大小
// 逐个比较，长度不同时以较长者为大
func compareToken(a, b []token) int {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		if result := a[i].compare(b[i]); result != 0 {
			return result
		}
	}
	return len(a) - len(b)
}

// parseToken 将版本字符串解析为 token 序列
// 处理分隔符（'.' 和 '-'）、数字、字母、混合格式
func parseToken(ver string) []token {
	ver = strings.ToLower(strings.TrimLeft(ver, "vV"))
	var tokens []token
	t := token{isnum: true}

	for len(ver) > 0 {
		index := strings.IndexAny(ver, `.-`)
		// 跳过连续分隔符
		for index == 0 {
			next := strings.IndexAny(ver[1:], `.-`)
			if next == -1 {
				index = len(ver)
				break
			}
			index = next + 1
		}
		if index == -1 {
			index = len(ver)
		}
		word := ver[:index]
		ver = ver[index:]

		// 遇到分隔符时保存当前 token，开始新 token
		if len(word) > 0 && (word[0] == '.' || word[0] == '-') {
			tokens = append(tokens, t)
			t = token{
				link:  word[0] == '-',
				isnum: word[0] == '.',
			}
			word = word[1:]
		}

		if num, err := strconv.Atoi(word); err == nil {
			// 纯数字
			t.num = num
			t.isnum = true
		} else if !strings.ContainsAny(word, `0123456789`) {
			// 纯字母（后缀）
			t.str = word
		} else {
			// 混合格式（如 1a2、2b3），拆分后逐个处理
			matches := numStrReg.FindAllString(word, -1)
			for i, match := range matches {
				if num, err := strconv.Atoi(match); err == nil {
					t.num = num
					t.isnum = true
				} else {
					// 扩展单字母缩写为完整后缀名
					if len(match) == 1 && i+1 < len(matches) {
						switch match {
						case "a":
							match = "alpha"
						case "b":
							match = "beta"
						case "m":
							match = "milestone"
						}
					}
					t.str = match
					t.isnum = false
				}
				tokens = append(tokens, t)
				t = token{link: true}
			}
			if len(matches) > 0 {
				t.link = false
			}
		}
	}
	tokens = append(tokens, t)

	// 规范化后缀：将 final/ga 视为空（稳定版无后缀）
	for i := range tokens {
		if tokens[i].str != "" {
			s := tokens[i].str
			if s == "final" || s == "ga" {
				s = ""
			}
			tokens[i].str = s
			tokens[i].isnum = false
		}
	}

	// 移除尾部无意义的零值 token
	isZero := true
	for i := len(tokens) - 1; i >= 0; i-- {
		tk := tokens[i]
		if tk.num == 0 && tk.str == "" {
			if isZero || !tk.isnum {
				tokens = append(tokens[:i], tokens[i+1:]...)
			}
		} else if tk.str != "" {
			isZero = true
		} else {
			isZero = false
		}
	}
	return tokens
}

// NewVersion 创建并解析一个新的 Version 对象
// 支持前缀：v、V、^、~、=、<、>
func NewVersion(verStr string) *Version {
	verStr = strings.TrimSpace(verStr)
	ver := &Version{
		Nums: []int{},
		Org:  verStr,
	}

	// 去掉前缀操作符和版本标识符
	clean := strings.TrimLeft(verStr, "vV^~=<>")

	// 提取 '-' 分隔的后缀
	if index := strings.Index(clean, "-"); index != -1 {
		ver.Suffix = clean[index+1:]
		clean = clean[:index]
	}

	// 解析主版本号各段数字
	tags := strings.Split(clean, ".")
	for _, numStr := range tags {
		if num, err := strconv.Atoi(numStr); err == nil {
			ver.Nums = append(ver.Nums, num)
		} else {
			// 遇到非数字段则认为后续都是后缀
			ver.Suffix = strings.Join(tags, ".")
			break
		}
	}

	// 去掉末尾的零（1.2.0 → [1,2]，保留至少一位）
	for len(ver.Nums) > 1 && ver.Nums[len(ver.Nums)-1] == 0 {
		ver.Nums = ver.Nums[:len(ver.Nums)-1]
	}

	return ver
}

// MustVersion 解析版本字符串，若无效则 panic（适合常量版本字符串）
func MustVersion(verStr string) *Version {
	v := NewVersion(verStr)
	if !v.Ok() {
		panic(fmt.Sprintf("invalid version string: %q", verStr))
	}
	return v
}

// Compare 比较两个版本的大小
// 返回值：正数表示 ver > other，负数表示 ver < other，零表示相等
func (ver *Version) Compare(other *Version) int {
	va := strings.TrimLeft(ver.Org, "vV^<>=~!, ")
	vb := strings.TrimLeft(other.Org, "vV^<>=~!, ")
	return compareToken(parseToken(va), parseToken(vb))
}

// Less 判断当前版本是否严格小于另一个版本
func (ver *Version) Less(other *Version) bool {
	return ver.Compare(other) < 0
}

// Greater 判断当前版本是否严格大于另一个版本
func (ver *Version) Greater(other *Version) bool {
	return ver.Compare(other) > 0
}

// Equal 判断两个版本是否相等
func (ver *Version) Equal(other *Version) bool {
	if len(ver.Nums) != len(other.Nums) {
		// 长度不同时仍需走 token 比较（如 1.0 == 1.0.0）
		va := strings.TrimLeft(ver.Org, "vV^<>=~!, ")
		vb := strings.TrimLeft(other.Org, "vV^<>=~!, ")
		return compareToken(parseToken(va), parseToken(vb)) == 0
	}
	va := strings.TrimLeft(ver.Org, "vV^<>=~!, ")
	vb := strings.TrimLeft(other.Org, "vV^<>=~!, ")
	return compareToken(parseToken(va), parseToken(vb)) == 0
}

// LessOrEqual 判断当前版本是否小于等于另一个版本
func (ver *Version) LessOrEqual(other *Version) bool {
	return ver.Compare(other) <= 0
}

// GreaterOrEqual 判断当前版本是否大于等于另一个版本
func (ver *Version) GreaterOrEqual(other *Version) bool {
	return ver.Compare(other) >= 0
}

// Ok 检查版本号是否合法（包含数字部分且不含变量占位符）
func (v *Version) Ok() bool {
	return !strings.Contains(v.Org, "$") && len(v.Nums) > 0
}

// IsPreRelease 判断是否为预发布版本（带 alpha/beta/rc/snapshot 后缀）
func (ver *Version) IsPreRelease() bool {
	if ver.Suffix == "" {
		return false
	}
	suffix := strings.ToLower(ver.Suffix)
	preReleaseSuffixes := []string{"alpha", "beta", "milestone", "rc", "cr", "snapshot"}
	for _, s := range preReleaseSuffixes {
		if strings.HasPrefix(suffix, s) {
			return true
		}
	}
	return false
}

// IsStable 判断是否为稳定版本（无预发布后缀）
func (ver *Version) IsStable() bool {
	return ver.Ok() && !ver.IsPreRelease()
}

// BumpMajor 返回主版本号 +1 的新版本（次版本和补丁版本重置为 0）
func (ver *Version) BumpMajor() *Version {
	return NewVersion(fmt.Sprintf("%d.0.0", ver.Major()+1))
}

// BumpMinor 返回次版本号 +1 的新版本（补丁版本重置为 0）
func (ver *Version) BumpMinor() *Version {
	return NewVersion(fmt.Sprintf("%d.%d.0", ver.Major(), ver.Minor()+1))
}

// BumpPatch 返回补丁版本号 +1 的新版本
func (ver *Version) BumpPatch() *Version {
	return NewVersion(fmt.Sprintf("%d.%d.%d", ver.Major(), ver.Minor(), ver.Patch()+1))
}

// SortVersions 对版本切片进行升序排序（原地修改）
func SortVersions(versions []*Version) {
	sort.Slice(versions, func(i, j int) bool {
		return versions[i].Less(versions[j])
	})
}

// MaxVersion 从版本列表中返回最大版本，列表为空时返回 nil
func MaxVersion(versions []*Version) *Version {
	if len(versions) == 0 {
		return nil
	}
	max := versions[0]
	for _, v := range versions[1:] {
		if max.Less(v) {
			max = v
		}
	}
	return max
}

// MinVersion 从版本列表中返回最小版本，列表为空时返回 nil
func MinVersion(versions []*Version) *Version {
	if len(versions) == 0 {
		return nil
	}
	min := versions[0]
	for _, v := range versions[1:] {
		if v.Less(min) {
			min = v
		}
	}
	return min
}

// FilterVersions 过滤版本列表，返回满足 predicate 条件的版本
func FilterVersions(versions []*Version, predicate func(*Version) bool) []*Version {
	var result []*Version
	for _, v := range versions {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// LatestStable 从版本列表中返回最新的稳定版本，不存在时返回 nil
func LatestStable(versions []*Version) *Version {
	stable := FilterVersions(versions, func(v *Version) bool {
		return v.IsStable()
	})
	return MaxVersion(stable)
}

// InRangeInterval 判断一个版本是否在指定的版本区间内
//
// interval 格式：
//   - "[1.0.0,2.0.0)"  — 左闭右开区间
//   - "(1.0.0,2.0.0]"  — 左开右闭区间
//   - "[1.0.0,2.0.0]"  — 闭区间
//   - "(1.0.0,)"       — 大于 1.0.0（无右边界）
//   - 多个区间用 "||" 连接："[1.0.1,1.0.5)||(2.1.1,2.1.6)"
func InRangeInterval(ver *Version, interval string) bool {
	for _, part := range strings.Split(interval, "||") {
		part = strings.TrimSpace(part)
		if len(part) < 2 {
			continue
		}
		leftClosed := part[0] == '['
		rightClosed := part[len(part)-1] == ']'

		index := strings.Index(part, ",")
		if index == -1 || index < 1 || index >= len(part)-1 {
			continue
		}

		leftStr := part[1:index]
		rightStr := part[index+1 : len(part)-1]

		leftVer := NewVersion(leftStr)
		rightVer := NewVersion(rightStr)

		// 检查是否等于边界值
		if (leftClosed && ver.Equal(leftVer)) || (rightClosed && ver.Equal(rightVer)) {
			return true
		}

		// 检查是否在区间内部
		if leftVer.Less(ver) && (len(rightVer.Nums) == 0 || ver.Less(rightVer)) {
			return true
		}
	}
	return false
}

// InCheck 判断一个版本是否符合指定的比较条件
//
// interval 格式：
//   - "<1.0.1"   — 小于
//   - "<=1.0.1"  — 小于等于
//   - ">1.0.1"   — 大于
//   - ">=1.0.1"  — 大于等于
//   - "!=1.2.3"  — 不等于
//   - "==1.2.3"  — 等于（也可省略 ==）
//   - 多个条件用 "||" 连接：">1.0.0||<2.0.0"
func InCheck(ver *Version, interval string) bool {
	conditions := strings.Split(interval, "||")
	for _, cond := range conditions {
		cond = strings.TrimSpace(cond)
		var tag, value string

		switch {
		case strings.HasPrefix(cond, "<="):
			tag, value = "<=", strings.TrimSpace(cond[2:])
		case strings.HasPrefix(cond, ">="):
			tag, value = ">=", strings.TrimSpace(cond[2:])
		case strings.HasPrefix(cond, "<"):
			tag, value = "<", strings.TrimSpace(cond[1:])
		case strings.HasPrefix(cond, ">"):
			tag, value = ">", strings.TrimSpace(cond[1:])
		case strings.HasPrefix(cond, "!="):
			tag, value = "!=", strings.TrimSpace(cond[2:])
		case strings.HasPrefix(cond, "=="):
			tag, value = "==", strings.TrimSpace(cond[2:])
		default:
			tag, value = "==", cond
		}

		cmpVer := NewVersion(value)
		switch tag {
		case "<":
			if ver.Less(cmpVer) {
				return true
			}
		case "<=":
			if ver.LessOrEqual(cmpVer) {
				return true
			}
		case ">":
			if ver.Greater(cmpVer) {
				return true
			}
		case ">=":
			if ver.GreaterOrEqual(cmpVer) {
				return true
			}
		case "!=":
			if !ver.Equal(cmpVer) {
				return true
			}
		case "==":
			if ver.Equal(cmpVer) {
				return true
			}
		}
	}
	return false
}
