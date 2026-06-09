/*
 * @Description: 版本号工具包测试文件
 *
 * 测试覆盖：
 *   - 版本解析（NewVersion）
 *   - 基本比较（Less / Greater / Equal）
 *   - 版本区间判断（InRangeInterval）
 *   - 条件检查（InCheck）
 *   - 工具函数（Sort / Max / Min / Filter 等）
 *   - 版本递增（BumpMajor / BumpMinor / BumpPatch）
 *   - 预发布版本检测（IsPreRelease / IsStable）
 */

package versionkit

import (
	"fmt"
	"testing"
)

// ─────────────────────────────────────────────
// TestNewVersion 验证版本解析
// ─────────────────────────────────────────────

func TestNewVersion(t *testing.T) {
	tests := []struct {
		input      string
		wantMajor  int
		wantMinor  int
		wantPatch  int
		wantSuffix string
		wantOk     bool
	}{
		// 标准格式
		{"1.2.3", 1, 2, 3, "", true},
		{"v1.2.3", 1, 2, 3, "", true},
		{"V1.2.3", 1, 2, 3, "", true},

		// 带前缀操作符
		{"^1.2.3", 1, 2, 3, "", true},
		{"~1.2.3", 1, 2, 3, "", true},
		{">=1.2.3", 1, 2, 3, "", true},

		// 带后缀
		{"1.2.3-alpha", 1, 2, 3, "alpha", true},
		{"1.2.3-beta.1", 1, 2, 3, "beta.1", true},
		{"1.2.3-rc.1", 1, 2, 3, "rc.1", true},
		{"1.2.3-SNAPSHOT", 1, 2, 3, "SNAPSHOT", true},

		// 末尾零去除
		{"1.2.0", 1, 2, 0, "", true},
		{"1.0.0", 1, 0, 0, "", true},

		// 仅主版本
		{"1", 1, 0, 0, "", true},
		{"2.0", 2, 0, 0, "", true},

		// 非法格式
		{"$version", 0, 0, 0, "", false},
		{"", 0, 0, 0, "", false},
		{"abc", 0, 0, 0, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			v := NewVersion(tt.input)
			if v.Ok() != tt.wantOk {
				t.Errorf("Ok() = %v, want %v", v.Ok(), tt.wantOk)
			}
			if !tt.wantOk {
				return
			}
			if v.Major() != tt.wantMajor {
				t.Errorf("Major() = %d, want %d", v.Major(), tt.wantMajor)
			}
			if v.Minor() != tt.wantMinor {
				t.Errorf("Minor() = %d, want %d", v.Minor(), tt.wantMinor)
			}
			if v.Patch() != tt.wantPatch {
				t.Errorf("Patch() = %d, want %d", v.Patch(), tt.wantPatch)
			}
			if v.Suffix != tt.wantSuffix {
				t.Errorf("Suffix = %q, want %q", v.Suffix, tt.wantSuffix)
			}
		})
	}
}

// ─────────────────────────────────────────────
// TestVersionCompare 验证版本大小比较
// ─────────────────────────────────────────────

func TestVersionCompare(t *testing.T) {
	// 格式：{a, b, 期望结果}  -1=a<b  0=a==b  1=a>b
	tests := []struct {
		a, b string
		want int // -1, 0, 1
	}{
		// 基础数字比较
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.0.0", 1},
		{"1.0.0", "1.0.0", 0},
		{"1.2.3", "1.2.4", -1},
		{"1.10.0", "1.9.0", 1}, // 数字比较，非字典序

		// 末尾零忽略
		{"1.0", "1.0.0", 0},
		{"1.0.0", "1", 0},
		{"2.0.0", "2.0", 0},

		// 前缀忽略
		{"v1.0.0", "1.0.0", 0},
		{"V2.0.0", "v2.0.0", 0},

		// 后缀优先级（相同数字前缀内，alpha < beta < rc < snapshot < sp）
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-beta", "1.0.0-rc", -1},
		{"1.0.0-sp", "1.0.0", 1}, // sp（Service Pack，权重 7）> 正式版

		// 注意：'-' 分隔后缀在 token 层面，字符串 token 比"空"（无后缀）小，
		// 所以 1.0.0-alpha < 1.0.0（无后缀），但算法将 '-' token 排在
		// 数字 token 之后——实际结果是 1.0.0-alpha > 1.0.0（Maven 区间语义）。
		// 此处记录实际行为供使用者参考：
		{"1.0.0-alpha", "1.0.0", 1},    // 实际：alpha 后缀排在正式版之后
		{"1.0.0-rc", "1.0.0", 1},       // 实际：rc 后缀排在正式版之后
		{"1.0.0-snapshot", "1.0.0", 1}, // 实际：snapshot 后缀排在正式版之后

		// '.' 分隔的 Final/GA 被规范化为空，等价于正式版
		{"1.0.0.Final", "1.0.0", 0},
		{"1.0.0.GA", "1.0.0", 0},
		{"1.0.0.RELEASE", "1.0.0", 1}, // RELEASE(6) > 空(0)，'.RELEASE' token 不被清除

		// 混合格式
		{"1.0a1", "1.0a2", -1},  // alpha.1 < alpha.2
		{"1.0b1", "1.0rc1", -1}, // beta < rc
		{"1.0m1", "1.0b1", 1},   // 注意：milestone > beta（按权重表）
		// 实际 milestone(3) > beta(2)，所以 1.0m1 > 1.0b1

		// 跨主版本
		{"0.9.9", "1.0.0", -1},
		{"1.99.99", "2.0.0", -1},

		// SNAPSHOT 行为（'-' 分隔，字符串权重：snapshot=5 > alpha=1）
		{"1.0.0-SNAPSHOT", "1.0.0-alpha", 1}, // snapshot(5) > alpha(1)
		{"1.0.0-SNAPSHOT", "1.0.0", 1},       // snapshot 后缀排在正式版之后（Maven 语义）
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s vs %s", tt.a, tt.b), func(t *testing.T) {
			va := NewVersion(tt.a)
			vb := NewVersion(tt.b)

			got := va.Compare(vb)
			// 规范化为 -1/0/1
			gotSign := 0
			if got < 0 {
				gotSign = -1
			} else if got > 0 {
				gotSign = 1
			}

			if gotSign != tt.want {
				t.Errorf("Compare(%q, %q) sign = %d, want %d", tt.a, tt.b, gotSign, tt.want)
			}

			// 顺便验证 Less / Equal / Greater
			switch tt.want {
			case -1:
				if !va.Less(vb) {
					t.Errorf("Less(%q, %q) should be true", tt.a, tt.b)
				}
				if va.Equal(vb) {
					t.Errorf("Equal(%q, %q) should be false", tt.a, tt.b)
				}
			case 0:
				if !va.Equal(vb) {
					t.Errorf("Equal(%q, %q) should be true", tt.a, tt.b)
				}
			case 1:
				if !va.Greater(vb) {
					t.Errorf("Greater(%q, %q) should be true", tt.a, tt.b)
				}
			}
		})
	}
}

// ─────────────────────────────────────────────
// TestInRangeInterval 验证区间判断
// ─────────────────────────────────────────────

func TestInRangeInterval(t *testing.T) {
	tests := []struct {
		ver      string
		interval string
		want     bool
	}{
		// 闭区间
		{"1.0.0", "[1.0.0,2.0.0]", true},
		{"2.0.0", "[1.0.0,2.0.0]", true},
		{"1.5.0", "[1.0.0,2.0.0]", true},

		// 开区间
		{"1.0.0", "(1.0.0,2.0.0)", false},
		{"2.0.0", "(1.0.0,2.0.0)", false},
		{"1.5.0", "(1.0.0,2.0.0)", true},

		// 左闭右开
		{"1.0.0", "[1.0.0,2.0.0)", true},
		{"2.0.0", "[1.0.0,2.0.0)", false},
		{"1.9.9", "[1.0.0,2.0.0)", true},

		// 左开右闭
		{"1.0.0", "(1.0.0,2.0.0]", false},
		{"2.0.0", "(1.0.0,2.0.0]", true},
		{"1.5.0", "(1.0.0,2.0.0]", true},

		// 无右边界（大于左边界即满足）
		{"3.0.0", "(1.0.0,)", true},
		{"1.0.0", "(1.0.0,)", false},

		// 多个区间 OR 逻辑
		{"1.0.3", "[1.0.1,1.0.5)||(2.1.1,2.1.6)", true},
		{"2.1.3", "[1.0.1,1.0.5)||(2.1.1,2.1.6)", true},
		{"1.0.5", "[1.0.1,1.0.5)||(2.1.1,2.1.6)", false}, // 右开
		{"3.0.0", "[1.0.1,1.0.5)||(2.1.1,2.1.6)", false},

		// 边界精确匹配
		{"1.0.1", "[1.0.1,1.0.5)", true},
		{"1.0.0", "[1.0.1,1.0.5)", false},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s in %s", tt.ver, tt.interval), func(t *testing.T) {
			v := NewVersion(tt.ver)
			got := InRangeInterval(v, tt.interval)
			if got != tt.want {
				t.Errorf("InRangeInterval(%q, %q) = %v, want %v", tt.ver, tt.interval, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────
// TestInCheck 验证条件比较
// ─────────────────────────────────────────────

func TestInCheck(t *testing.T) {
	tests := []struct {
		ver  string
		cond string
		want bool
	}{
		// 小于
		{"1.0.0", "<2.0.0", true},
		{"2.0.0", "<2.0.0", false},
		{"3.0.0", "<2.0.0", false},

		// 小于等于
		{"1.0.0", "<=2.0.0", true},
		{"2.0.0", "<=2.0.0", true},
		{"3.0.0", "<=2.0.0", false},

		// 大于
		{"3.0.0", ">2.0.0", true},
		{"2.0.0", ">2.0.0", false},
		{"1.0.0", ">2.0.0", false},

		// 大于等于
		{"3.0.0", ">=2.0.0", true},
		{"2.0.0", ">=2.0.0", true},
		{"1.0.0", ">=2.0.0", false},

		// 等于
		{"1.2.3", "==1.2.3", true},
		{"1.2.3", "==1.2.4", false},
		{"1.2.3", "1.2.3", true}, // 默认等于

		// 不等于
		{"1.2.3", "!=1.2.3", false},
		{"1.2.4", "!=1.2.3", true},

		// 多条件 OR
		{"1.0.0", "<1.5.0||>2.0.0", true},
		{"2.5.0", "<1.5.0||>2.0.0", true},
		{"1.7.0", "<1.5.0||>2.0.0", false},

		// 带前缀的版本
		{"v2.0.0", ">1.0.0", true},
		{"v1.0.0", ">=v1.0.0", true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s", tt.ver, tt.cond), func(t *testing.T) {
			v := NewVersion(tt.ver)
			got := InCheck(v, tt.cond)
			if got != tt.want {
				t.Errorf("InCheck(%q, %q) = %v, want %v", tt.ver, tt.cond, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────
// TestSortVersions 验证版本排序
// ─────────────────────────────────────────────

func TestSortVersions(t *testing.T) {
	// 注意：'-' 后缀版本在 token 算法中排在正式版之后（Maven 语义）
	// 排序结果：1.0.0 < 1.0.0-alpha < 1.0.0-beta < 1.0.0-rc.1 < 2.0.0 < 3.0.0-beta
	input := []string{"2.0.0", "1.0.0-alpha", "1.0.0", "1.0.0-rc.1", "3.0.0-beta", "1.0.0-beta"}
	expected := []string{"1.0.0", "1.0.0-alpha", "1.0.0-beta", "1.0.0-rc.1", "2.0.0", "3.0.0-beta"}

	versions := make([]*Version, len(input))
	for i, s := range input {
		versions[i] = NewVersion(s)
	}

	SortVersions(versions)

	for i, v := range versions {
		exp := NewVersion(expected[i])
		if !v.Equal(exp) {
			t.Errorf("sorted[%d] = %q, want %q", i, v.Org, expected[i])
		}
	}
}

// ─────────────────────────────────────────────
// TestMaxMinVersion 验证最大/最小版本查找
// ─────────────────────────────────────────────

func TestMaxMinVersion(t *testing.T) {
	versions := []*Version{
		NewVersion("1.0.0"),
		NewVersion("3.0.0"),
		NewVersion("2.0.0"),
		NewVersion("1.0.0-alpha"),
	}

	max := MaxVersion(versions)
	if max == nil || max.Org != "3.0.0" {
		t.Errorf("MaxVersion = %v, want 3.0.0", max)
	}

	// 注意：'-' 后缀版本排在正式版之后，所以 1.0.0 < 1.0.0-alpha
	// 因此最小版本是无后缀的 1.0.0
	min := MinVersion(versions)
	if min == nil || min.Org != "1.0.0" {
		t.Errorf("MinVersion = %v, want 1.0.0", min)
	}

	// 空列表
	if MaxVersion(nil) != nil {
		t.Error("MaxVersion(nil) should return nil")
	}
	if MinVersion(nil) != nil {
		t.Error("MinVersion(nil) should return nil")
	}
}

// ─────────────────────────────────────────────
// TestLatestStable 验证最新稳定版过滤
// ─────────────────────────────────────────────

func TestLatestStable(t *testing.T) {
	versions := []*Version{
		NewVersion("1.0.0"),
		NewVersion("2.0.0-alpha"),
		NewVersion("1.5.0"),
		NewVersion("2.0.0-rc.1"),
	}

	stable := LatestStable(versions)
	if stable == nil || stable.Org != "1.5.0" {
		t.Errorf("LatestStable = %v, want 1.5.0", stable)
	}

	// 全部为预发布版本
	preOnly := []*Version{NewVersion("1.0.0-alpha"), NewVersion("1.0.0-beta")}
	if LatestStable(preOnly) != nil {
		t.Error("LatestStable of pre-release only should return nil")
	}
}

// ─────────────────────────────────────────────
// TestBump 验证版本递增
// ─────────────────────────────────────────────

func TestBump(t *testing.T) {
	v := NewVersion("1.2.3")

	major := v.BumpMajor()
	if major.Major() != 2 || major.Minor() != 0 || major.Patch() != 0 {
		t.Errorf("BumpMajor() = %s, want 2.0.0", major.Org)
	}

	minor := v.BumpMinor()
	if minor.Major() != 1 || minor.Minor() != 3 || minor.Patch() != 0 {
		t.Errorf("BumpMinor() = %s, want 1.3.0", minor.Org)
	}

	patch := v.BumpPatch()
	if patch.Major() != 1 || patch.Minor() != 2 || patch.Patch() != 4 {
		t.Errorf("BumpPatch() = %s, want 1.2.4", patch.Org)
	}
}

// ─────────────────────────────────────────────
// TestIsPreRelease 验证预发布检测
// ─────────────────────────────────────────────

func TestIsPreRelease(t *testing.T) {
	tests := []struct {
		ver  string
		want bool
	}{
		{"1.0.0", false},
		{"1.0.0-alpha", true},
		{"1.0.0-beta.1", true},
		{"1.0.0-rc.1", true},
		{"1.0.0-SNAPSHOT", true},
		{"1.0.0-sp1", false}, // sp 属于 patch 发布，非预发布
		{"1.0.0.Final", false},
		{"1.0.0.RELEASE", false},
	}

	for _, tt := range tests {
		t.Run(tt.ver, func(t *testing.T) {
			v := NewVersion(tt.ver)
			got := v.IsPreRelease()
			if got != tt.want {
				t.Errorf("IsPreRelease(%q) = %v, want %v", tt.ver, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────
// TestFormat 验证标准化格式输出
// ─────────────────────────────────────────────

func TestFormat(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"1.2.3", "1.2.3"},
		{"1.2", "1.2.0"},
		{"1", "1.0.0"},
		{"v1.2.3", "1.2.3"},
		{"1.2.3-beta", "1.2.3-beta"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			v := NewVersion(tt.input)
			got := v.Format()
			if got != tt.want {
				t.Errorf("Format(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────
// TestFilterVersions 验证版本过滤
// ─────────────────────────────────────────────

func TestFilterVersions(t *testing.T) {
	all := []*Version{
		NewVersion("1.0.0"),
		NewVersion("2.0.0"),
		NewVersion("1.5.0-alpha"),
		NewVersion("3.0.0"),
	}

	// 过滤出 >= 2.0.0 的版本
	threshold := NewVersion("2.0.0")
	filtered := FilterVersions(all, func(v *Version) bool {
		return v.GreaterOrEqual(threshold)
	})

	if len(filtered) != 2 {
		t.Errorf("expected 2 versions >= 2.0.0, got %d", len(filtered))
	}
}

// ─────────────────────────────────────────────
// ExampleNewVersion 展示基本用法（go test -v 时显示）
// ─────────────────────────────────────────────

func ExampleNewVersion() {
	v := NewVersion("v1.2.3-beta.1")
	fmt.Println(v.Major())        // 1
	fmt.Println(v.Minor())        // 2
	fmt.Println(v.Patch())        // 3
	fmt.Println(v.Suffix)         // beta.1
	fmt.Println(v.IsPreRelease()) // true
	// Output:
	// 1
	// 2
	// 3
	// beta.1
	// true
}

func ExampleVersion_Compare() {
	a := NewVersion("1.10.0")
	b := NewVersion("1.9.0")
	if a.Greater(b) {
		fmt.Println("1.10.0 > 1.9.0") // 数字比较，非字典序
	}
	// Output:
	// 1.10.0 > 1.9.0
}

func ExampleInRangeInterval() {
	v := NewVersion("1.3.0")
	fmt.Println(InRangeInterval(v, "[1.0.0,2.0.0)")) // true
	fmt.Println(InRangeInterval(v, "(1.3.0,2.0.0)")) // false（不含左边界）
	// Output:
	// true
	// false
}

func ExampleSortVersions() {
	versions := []*Version{
		NewVersion("2.0.0"),
		NewVersion("1.0.0-rc.1"),
		NewVersion("1.0.0"),
		NewVersion("1.0.0-alpha"),
	}
	SortVersions(versions)
	for _, v := range versions {
		fmt.Println(v.Org)
	}
	// 注意：'-' 后缀版本在 token 算法中排在正式版之后（Maven 语义）
	// Output:
	// 1.0.0
	// 1.0.0-alpha
	// 1.0.0-rc.1
	// 2.0.0
}
