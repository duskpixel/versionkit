// Package versionkit 是一个 Go 语言版本号解析、比较与区间判断工具库。
//
// 支持语义版本（SemVer）、Maven 风格版本及多种混合格式，零外部依赖。
//
// 主要功能：
//   - 解析多种格式的版本字符串（SemVer、Maven、混合格式等）
//   - 版本比较（数字语义，非字典序）
//   - 区间判断（支持数学区间语法与 || 连接）
//   - 条件检查（>=、<、!= 等操作符）
//   - 版本递增（Major / Minor / Patch）
//   - 集合操作（排序、过滤、最大/最小、最新稳定版）
//
// 基本用法：
//
//	v := versionkit.NewVersion("v1.2.3-beta.1")
//	fmt.Println(v.Major(), v.Minor(), v.Patch()) // 1 2 3
//	fmt.Println(v.IsPreRelease())                // true
package versionkit
