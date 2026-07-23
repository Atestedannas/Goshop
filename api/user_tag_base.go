package api

import "github.com/gogf/gf/v2/frame/g"

// 用户标签基础模块：管理标签定义
type UserTagBase struct {
	List      UserTagBaseListReq
	ListRes   UserTagBaseListRes
	Add       UserTagBaseAddReq
	AddRes    UserTagBaseAddRes
	Edit      UserTagBaseEditReq
	EditRes   UserTagBaseEditRes
	Remove    UserTagBaseRemoveReq
	RemoveRes UserTagBaseRemoveRes
}

// --- 列出所有标签（可按分组筛选） ---
type UserTagBaseListReq struct {
	g.Meta     `path:"/api/user/tag/list" method:"GET" tags:"用户标签"`
	TagGroupId uint `json:"tagGroupId"`
	Page       int  `json:"page" d:"1"`
	Size       int  `json:"size" d:"20"`
}

type UserTagBaseListRes struct {
	Items []UserTagBaseItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type UserTagBaseItem struct {
	TagId      uint   `json:"tagId"`
	TagTitle   string `json:"tagTitle"`
	TagGroupId uint   `json:"tagGroupId"`
	TagSort    uint   `json:"tagSort"`
	TagEnable  int    `json:"tagEnable"`
	TagBuildin int    `json:"tagBuildin"`
}

// --- 新增标签 ---
type UserTagBaseAddReq struct {
	g.Meta     `path:"/api/user/tag/add" method:"POST" tags:"用户标签"`
	TagTitle   string `json:"tagTitle" v:"required#标签标题不能为空"`
	TagGroupId uint   `json:"tagGroupId" d:"0"`
	TagSort    uint   `json:"tagSort" d:"0"`
}

type UserTagBaseAddRes struct {
	TagId uint `json:"tagId"`
}

// --- 编辑标签 ---
type UserTagBaseEditReq struct {
	g.Meta     `path:"/api/user/tag/edit" method:"POST" tags:"用户标签"`
	TagId      uint   `json:"tagId" v:"required#标签ID不能为空"`
	TagTitle   string `json:"tagTitle"`
	TagGroupId uint   `json:"tagGroupId"`
	TagSort    uint   `json:"tagSort"`
	TagEnable  int    `json:"tagEnable"`
}

type UserTagBaseEditRes struct{}

// --- 删除标签 ---
type UserTagBaseRemoveReq struct {
	g.Meta `path:"/api/user/tag/remove" method:"POST" tags:"用户标签"`
	TagId  uint `json:"tagId" v:"required#标签ID不能为空"`
}

type UserTagBaseRemoveRes struct{}
