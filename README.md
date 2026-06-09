# versionkit

[![Go Reference](https://pkg.go.dev/badge/github.com/duskpixel/versionkit.svg)](https://pkg.go.dev/github.com/duskpixel/versionkit)
[![Go Report Card](https://goreportcard.com/badge/github.com/duskpixel/versionkit)](https://goreportcard.com/report/github.com/duskpixel/versionkit)

Go 语言版本号解析、比较与区间判断工具，支持语义版本（SemVer）、Maven 风格版本及多种混合格式，零外部依赖。

---

## 目录

- [安装](#安装)
- [快速开始](#快速开始)
- [支持的版本格式](#支持的版本格式)
- [API 文档](#api-文档)
    - [解析版本](#解析版本)
    - [读取版本信息](#读取版本信息)
    - [版本比较](#版本比较)
    - [区间判断](#区间判断)
    - [条件检查](#条件检查)
    - [版本递增](#版本递增)
    - [集合操作](#集合操作)
- [后缀优先级说明](#后缀优先级说明)
- [⚠️ 重要行为说明](#️-重要行为说明)
- [运行测试](#运行测试)

---

## 安装

```bash
go get github.com/duskpixel/versionkit
```

**要求：** Go 1.21+，无任何外部依赖。

---

## 快速开始

```go
import "github.com/duskpixel/versionkit"

// 解析版本
v := versionkit.NewVersion("v1.2.3-beta.1")
fmt.Println(v.Major(), v.Minor(), v.Patch()) // 1 2 3
fmt.Println(v.IsPreRelease())                // true

// 版本比较（数字语义，非字典序）
a := versionkit.NewVersion("1.9.0")
b := versionkit.NewVersion("1.10.0")
fmt.Println(a.Less(b)) // true

// 区间判断
v2 := versionkit.NewVersion("1.5.0")
fmt.Println(versionkit.InRangeInterval(v2, "[1.0.0,2.0.0)")) // true

// 条件检查
fmt.Println(versionkit.InCheck(v2, ">=1.0.0")) // true

// 版本排序
versions := []*versionkit.Version{
    versionkit.NewVersion("3.0.0"),
    versionkit.NewVersion("1.0.0"),
    versionkit.NewVersion("2.0.0"),
}
versionkit.SortVersions(versions)
// versions: 1.0.0, 2.0.0, 3.0.0
```

---

## 支持的版本格式

| 格式 | 示例 | 说明 |
|------|------|------|
| 标准语义版本 | `1.2.3` | 主.次.补丁 |
| 带版本前缀 | `v1.2.3`、`V1.2.3` | 忽略前缀 `v`/`V` |
| 带操作符前缀 | `>=1.2.3`、`^1.0.0`、`~2.0` | 忽略 `^~=<>` |
| 连字符后缀 | `1.2.3-alpha`、`1.2.3-rc.1` | SemVer 预发布标识 |
| 点号后缀（Maven）| `1.2.3.Final`、`1.2.3.RELEASE` | Maven 风格 |
| SNAPSHOT | `1.2.3-SNAPSHOT` | 快照版本 |
| 混合格式 | `1.0a1`、`2.0b3`、`3.0m2` | 数字字母混合 |
| 不完整版本 | `1`、`1.2` | 缺失位补零处理 |

---

## API 文档

### 解析版本

#### `NewVersion(verStr string) *Version`

解析版本字符串，无论输入格式如何都不会 panic，无效版本可通过 `Ok()` 检测。

```go
v := versionkit.NewVersion("v1.2.3-alpha")
v := versionkit.NewVersion(">=2.0.0")
v := versionkit.NewVersion("1.0.0.Final")
```

#### `MustVersion(verStr string) *Version`

解析版本字符串，若无效则 panic。适用于硬编码的常量版本。

```go
v := versionkit.MustVersion("1.0.0") // 确定合法时使用
```

#### `(*Version) Ok() bool`

判断版本是否合法（含数字部分、不含变量占位符 `$`）。

```go
versionkit.NewVersion("1.0.0").Ok()   // true
versionkit.NewVersion("$version").Ok() // false
versionkit.NewVersion("abc").Ok()     // false
```

---

### 读取版本信息

```go
v := versionkit.NewVersion("1.2.3-beta.1")

v.Major()  // 1          — 主版本号
v.Minor()  // 2          — 次版本号
v.Patch()  // 3          — 补丁版本号
v.Suffix   // "beta.1"   — 后缀字符串
v.Org      // "1.2.3-beta.1" — 原始输入
v.Nums     // []int{1,2,3}   — 数字段切片
v.String() // "1.2.3-beta.1" — 同 Org
v.Format() // "1.2.3-beta.1" — 标准化为三段格式
```

`Format()` 始终输出三段式，不足时补零：

```go
versionkit.NewVersion("1.2").Format()  // "1.2.0"
versionkit.NewVersion("v1").Format()   // "1.0.0"
```

---

### 版本比较

所有比较均支持前缀忽略（`v`/`V`/`^`/`~`等）、末尾零等价（`1.0 == 1.0.0`）、数字语义（`1.10 > 1.9`）。

| 方法 | 说明 |
|------|------|
| `Compare(other) int` | 返回负/零/正，通用比较 |
| `Less(other) bool` | `ver < other` |
| `Greater(other) bool` | `ver > other` |
| `Equal(other) bool` | `ver == other` |
| `LessOrEqual(other) bool` | `ver <= other` |
| `GreaterOrEqual(other) bool` | `ver >= other` |

```go
a := versionkit.NewVersion("1.10.0")
b := versionkit.NewVersion("1.9.0")
a.Greater(b) // true — 数字比较，非字典序

versionkit.NewVersion("v1.0.0").Equal(versionkit.NewVersion("1.0.0")) // true
versionkit.NewVersion("1.0").Equal(versionkit.NewVersion("1.0.0"))    // true
```

---

### 区间判断

#### `InRangeInterval(ver *Version, interval string) bool`

判断版本是否在区间内，支持 `||` 连接多个区间。

**区间格式：**

| 格式 | 含义 |
|------|------|
| `[a,b]` | `a <= ver <= b`（双闭区间）|
| `[a,b)` | `a <= ver < b`（左闭右开）|
| `(a,b]` | `a < ver <= b`（左开右闭）|
| `(a,b)` | `a < ver < b`（双开区间）|
| `(a,)` | `ver > a`（无右边界）|
| `A\|\|B` | 满足区间 A 或区间 B |

```go
v := versionkit.NewVersion("1.5.0")

versionkit.InRangeInterval(v, "[1.0.0,2.0.0)")               // true
versionkit.InRangeInterval(v, "(1.5.0,2.0.0)")               // false（左开不含边界）
versionkit.InRangeInterval(v, "[1.0.0,1.3.0)||(1.4.0,2.0.0]") // true

// 漏洞版本检查
log4j := versionkit.NewVersion("2.14.1")
versionkit.InRangeInterval(log4j, "[2.0.0,2.15.0)") // true — 受影响
```

---

### 条件检查

#### `InCheck(ver *Version, condition string) bool`

判断版本是否满足比较条件，支持 `||` 连接多个条件。

**条件格式：**

| 格式 | 含义 |
|------|------|
| `<1.0.0` | 小于 |
| `<=1.0.0` | 小于等于 |
| `>1.0.0` | 大于 |
| `>=1.0.0` | 大于等于 |
| `==1.0.0` 或 `1.0.0` | 等于（可省略 `==`）|
| `!=1.0.0` | 不等于 |
| `A\|\|B` | 满足条件 A 或条件 B |

```go
v := versionkit.NewVersion("2.0.0")

versionkit.InCheck(v, ">=1.0.0")        // true
versionkit.InCheck(v, "!=2.0.0")        // false
versionkit.InCheck(v, "<1.0.0||>3.0.0") // false
```

---

### 版本递增

| 方法 | 示例（基于 `1.2.3`）| 结果 |
|------|------|------|
| `BumpMajor()` | 主版本 +1，次/补丁归零 | `2.0.0` |
| `BumpMinor()` | 次版本 +1，补丁归零 | `1.3.0` |
| `BumpPatch()` | 补丁版本 +1 | `1.2.4` |

```go
v := versionkit.NewVersion("1.2.3")
v.BumpMajor().Org // "2.0.0"
v.BumpMinor().Org // "1.3.0"
v.BumpPatch().Org // "1.2.4"
```

---

### 集合操作

#### `SortVersions(versions []*Version)`

原地升序排序。

```go
versions := []*versionkit.Version{
    versionkit.NewVersion("3.0.0"),
    versionkit.NewVersion("1.0.0"),
    versionkit.NewVersion("2.0.0"),
}
versionkit.SortVersions(versions)
// 结果：1.0.0, 2.0.0, 3.0.0
```

#### `MaxVersion / MinVersion`

```go
max := versionkit.MaxVersion(versions) // 返回最大版本，空列表返回 nil
min := versionkit.MinVersion(versions) // 返回最小版本，空列表返回 nil
```

#### `FilterVersions(versions []*Version, predicate func(*Version) bool) []*Version`

```go
threshold := versionkit.NewVersion("2.0.0")
result := versionkit.FilterVersions(all, func(v *versionkit.Version) bool {
    return v.GreaterOrEqual(threshold)
})
```

#### `LatestStable(versions []*Version) *Version`

返回列表中最新的稳定版本（排除预发布版本），不存在时返回 `nil`。

```go
versions := []*versionkit.Version{
    versionkit.NewVersion("1.5.0"),
    versionkit.NewVersion("2.0.0-alpha"),
    versionkit.NewVersion("2.0.0-rc.1"),
}
versionkit.LatestStable(versions).Org // "1.5.0"
```

#### `IsPreRelease() / IsStable()`

```go
versionkit.NewVersion("1.0.0-alpha").IsPreRelease()   // true
versionkit.NewVersion("1.0.0-SNAPSHOT").IsPreRelease() // true
versionkit.NewVersion("1.0.0").IsStable()             // true
versionkit.NewVersion("1.0.0.Final").IsStable()       // true
```

---

## 后缀优先级说明

| 后缀 | 别名 | 权重 | 说明 |
|------|------|:----:|------|
| `alpha` | `a` | 1 | Alpha 测试版 |
| `beta` | `b` | 2 | Beta 测试版 |
| `milestone` | `m` | 3 | 里程碑版本 |
| `rc` | `cr` | 4 | Release Candidate |
| `snapshot` | — | 5 | 快照版本 |
| `release` | `final`、`ga` | 6 | 正式发布版 |
| `sp` | — | 7 | Service Pack（高于正式版）|

---

## ⚠️ 重要行为说明

### 连字符后缀的排序语义（Maven vs SemVer）

本工具的 token 算法采用 **Maven 区间语义**，与 SemVer 预发布语义相反：

| 比较 | 本库结果 | SemVer 标准 |
|------|:---:|:---:|
| `1.0.0-alpha` vs `1.0.0` | `-alpha` **>** 正式版 | `-alpha` **<** 正式版 |
| `1.0.0-rc.1` vs `1.0.0` | `-rc.1` **>** 正式版 | `-rc.1` **<** 正式版 |

若需要 SemVer 预发布语义，可在业务层结合 `IsPreRelease()` 先行过滤：

```go
// 找出低于 2.0.0 的最新稳定版
candidates := versionkit.FilterVersions(versions, func(v *versionkit.Version) bool {
    return v.IsStable() && v.Less(versionkit.NewVersion("2.0.0"))
})
latest := versionkit.MaxVersion(candidates)
```

### 点号后缀规范化

`Final`、`GA` 在点号连接时被规范化为空，等价于无后缀正式版：

```go
versionkit.NewVersion("1.0.0.Final").Equal(versionkit.NewVersion("1.0.0")) // true
versionkit.NewVersion("1.0.0.GA").Equal(versionkit.NewVersion("1.0.0"))    // true
```

### 末尾零等价

```go
versionkit.NewVersion("1.0").Equal(versionkit.NewVersion("1.0.0")) // true
versionkit.NewVersion("2").Equal(versionkit.NewVersion("2.0.0"))   // true
```

---

## 运行测试

```bash
# 克隆库
git clone https://github.com/duskpixel/versionkit.git
cd versionkit

# 运行所有测试
go test ./... -v

# 查看覆盖率
go test ./... -cover

# 运行指定测试
go test -run TestVersionCompare -v
```

---

## 本地开发引用

在发布到 GitHub 之前，可以用 `replace` 指令将模块映射到本地路径：

```go
// go.mod
require github.com/duskpixel/versionkit v0.1.0

replace github.com/duskpixel/versionkit => ../versionkit
```

发布后删除 `replace` 行，执行 `go get github.com/duskpixel/versionkit@latest` 即可切换到远程版本。