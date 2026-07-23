package api

import "github.com/gogf/gf/v2/frame/g"

// UserLevel 用户等级 API
type UserLevel struct {
	ListReq   UserLevelListReq
	ListRes   UserLevelListRes
	AddReq    UserLevelAddReq
	AddRes    UserLevelAddRes
	EditReq   UserLevelEditReq
	EditRes   UserLevelEditRes
	RemoveReq UserLevelRemoveReq
	RemoveRes UserLevelRemoveRes
}

// --- 列表 ---
type UserLevelListReq struct {
	g.Meta        `path:"/api/user/level/list" method:"GET" tags:"用户等级"`
	UserLevelName string `json:"userLevelName"` // 等级名称，模糊搜索
	Page          int    `json:"page" d:"1"`
	Size          int    `json:"size" d:"20"`
}

type UserLevelListRes struct {
	Items []UserLevelItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type UserLevelItem struct {
	UserLevelId        uint   `json:"userLevelId"`
	UserLevelName      string `json:"userLevelName"`
	UserLevelExp       uint   `json:"userLevelExp"`
	UserLevelSpend     uint   `json:"userLevelSpend"`
	UserLevelLogo      string `json:"userLevelLogo"`
	UserLevelRate      uint   `json:"userLevelRate"`
	UserLevelTime      uint64 `json:"userLevelTime"`
	UserLevelIsBuildin uint   `json:"userLevelIsBuildin"`
}

// --- 新增 ---
type UserLevelAddReq struct {
	g.Meta             `path:"/api/user/level/add" method:"POST" tags:"用户等级"`
	UserLevelName      string `json:"userLevelName" v:"required#等级名称不能为空"`
	UserLevelExp       uint   `json:"userLevelExp" v:"required#升级经验值不能为空"`
	UserLevelSpend     uint   `json:"userLevelSpend" v:"required#累计消费不能为空"`
	UserLevelLogo      string `json:"userLevelLogo"`
	UserLevelRate      uint   `json:"userLevelRate" d:"100"`
	UserLevelIsBuildin uint   `json:"userLevelIsBuildin"`
}

type UserLevelAddRes struct {
	UserLevelId uint `json:"userLevelId"`
}

// --- 编辑 ---
type UserLevelEditReq struct {
	g.Meta             `path:"/api/user/level/edit" method:"POST" tags:"用户等级"`
	UserLevelId        uint   `json:"userLevelId" v:"required#等级ID不能为空"`
	UserLevelName      string `json:"userLevelName"`
	UserLevelExp       uint   `json:"userLevelExp"`
	UserLevelSpend     uint   `json:"userLevelSpend"`
	UserLevelLogo      string `json:"userLevelLogo"`
	UserLevelRate      uint   `json:"userLevelRate"`
	UserLevelIsBuildin uint   `json:"userLevelIsBuildin"`
}

type UserLevelEditRes struct {
	UserLevelId uint `json:"userLevelId"`
}

// --- 删除 ---
type UserLevelRemoveReq struct {
	g.Meta      `path:"/api/user/level/remove" method:"POST" tags:"用户等级"`
	UserLevelId uint `json:"userLevelId" v:"required#等级ID不能为空"`
}

type UserLevelRemoveRes struct{}
