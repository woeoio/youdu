package youdu

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	// MaxAppMsgUsers 单次发送应用消息最多支持的用户数（官方限制）。
	MaxAppMsgUsers = 1000
	// MaxAppMsgDepts 单次发送应用消息最多支持的部门数（官方限制）。
	MaxAppMsgDepts = 100
	// MaxAppMsgTextLen 文本/短信消息内容最大字符数（超出将被截取）。
	MaxAppMsgTextLen = 600
	// MaxMpnewsItems 单条图文消息最多包含的图文条数。
	MaxMpnewsItems = 5
	// MaxExlinkItems 单条外链消息最多包含的外链条数。
	MaxExlinkItems = 5
)

// Receiver 应用消息接收者：用户账号与部门 ID 列表。
// 与直接拼接 "u1|u2" 字符串相比，Receiver 会自动去重，并在发送时按官方限制
// （用户 ≤1000、部门 ≤100，单次 toDept=0 表示全员）自动分批调用发送接口。
type Receiver struct {
	Users []string // 接收用户账号
	Depts []int    // 接收部门 ID；填 0 表示组织架构全员
}

// IsEmpty 判断接收者是否为空。
func (r Receiver) IsEmpty() bool {
	return len(r.cleanUsers()) == 0 && len(r.cleanDepts()) == 0
}

func (r Receiver) cleanUsers() []string {
	if len(r.Users) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(r.Users))
	out := make([]string, 0, len(r.Users))
	for _, u := range r.Users {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	return out
}

func (r Receiver) cleanDepts() []int {
	if len(r.Depts) == 0 {
		return nil
	}
	seen := make(map[int]struct{}, len(r.Depts))
	out := make([]int, 0, len(r.Depts))
	for _, d := range r.Depts {
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		out = append(out, d)
	}
	return out
}

func (r Receiver) toUserString() string {
	return strings.Join(r.cleanUsers(), "|")
}

func (r Receiver) toDeptString() string {
	depts := r.cleanDepts()
	if len(depts) == 0 {
		return ""
	}
	parts := make([]string, len(depts))
	for i, d := range depts {
		parts[i] = strconv.Itoa(d)
	}
	return strings.Join(parts, "|")
}

// Batches 按官方单次上限拆分接收者：每批用户 ≤1000、部门 ≤100。
// 当用户与部门都需要多批时，批次数取两者所需批次的较大值，每批尽量同时携带用户与部门分片。
func (r Receiver) Batches() ([]Receiver, error) {
	users := r.cleanUsers()
	depts := r.cleanDepts()
	if len(users) == 0 && len(depts) == 0 {
		return nil, fmt.Errorf("接收者不能为空：Receiver.Users 与 Receiver.Depts 至少提供一个")
	}
	userBatches := (len(users) + MaxAppMsgUsers - 1) / MaxAppMsgUsers
	deptBatches := (len(depts) + MaxAppMsgDepts - 1) / MaxAppMsgDepts
	n := userBatches
	if deptBatches > n {
		n = deptBatches
	}
	if n == 0 {
		n = 1
	}
	batches := make([]Receiver, 0, n)
	for i := 0; i < n; i++ {
		var b Receiver
		uStart, uEnd := i*MaxAppMsgUsers, (i+1)*MaxAppMsgUsers
		if uStart < len(users) {
			if uEnd > len(users) {
				uEnd = len(users)
			}
			b.Users = users[uStart:uEnd]
		}
		dStart, dEnd := i*MaxAppMsgDepts, (i+1)*MaxAppMsgDepts
		if dStart < len(depts) {
			if dEnd > len(depts) {
				dEnd = len(depts)
			}
			b.Depts = depts[dStart:dEnd]
		}
		if len(b.Users) == 0 && len(b.Depts) == 0 {
			continue
		}
		batches = append(batches, b)
	}
	return batches, nil
}

// countTargets 统计以 | 分隔的目标数量（忽略空段与首尾空白）。
func countTargets(s string) int {
	if strings.TrimSpace(s) == "" {
		return 0
	}
	n := 0
	for _, p := range strings.Split(s, "|") {
		if strings.TrimSpace(p) != "" {
			n++
		}
	}
	return n
}

// validateTargets 校验直接以字符串传入的 toUser/toDept 是否超过单次上限。
func validateTargets(toUser, toDept string) error {
	if n := countTargets(toUser); n > MaxAppMsgUsers {
		return fmt.Errorf("toUser 数量 %d 超过单次上限 %d，请使用 Receiver 自动分批发送", n, MaxAppMsgUsers)
	}
	if n := countTargets(toDept); n > MaxAppMsgDepts {
		return fmt.Errorf("toDept 数量 %d 超过单次上限 %d，请使用 Receiver 自动分批发送", n, MaxAppMsgDepts)
	}
	return nil
}
