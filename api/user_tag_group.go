package api

import "github.com/gogf/gf/v2/frame/g"

// 用户标签分组模块：管理标签分组
type UserTagGroup struct {
	List      UserTagGroupListReq
	ListRes   UserTagGroupListRes
	Add       UserTagGroupAddReq
	AddRes    UserTagGroupAddRes
	Edit      UserTagGroupEditReq
	EditRes   UserTagGroupEditRes
	Remove    UserTagGroupRemoveReq
	RemoveRes UserTagGroupRemoveRes
}

// --- 列出所有分组（分页） ---
type UserTagGroupListReq struct {
	g.Meta `path:"/api/user/tag/group/list" method:"GET" tags:"标签分组"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserTagGroupListRes struct {
	Items []UserTagGroupItem `json:"items"`
	Total int                `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

type UserTagGroupItem struct {
	TagGroupId      uint   `json:"tagGroupId"`
	TagGroupName    string `json:"tagGroupName"`
	TagGroupSort    uint   `json:"tagGroupSort"`
	TagGroupEnable  int    `json:"tagGroupEnable"`
	TagGroupBuildin int    `json:"tagGroupBuildin"`
	UpdateTime      string `json:"updateTime"`
	CreateTime      string `json:"createTime"`
}

// --- 新增分组 ---
type UserTagGroupAddReq struct {
	g.Meta       `path:"/api/user/tag/group/add" method:"POST" tags:"标签分组"`
	TagGroupName string `json:"tagGroupName" v:"required#分组名称不能为空"`
	TagGroupSort uint   `json:"tagGroupSort" d:"0"`
}

type UserTagGroupAddRes struct {
	TagGroupId uint `json:"tagGroupId"`
}

// --- 编辑分组 ---
type UserTagGroupEditReq struct {
	g.Meta         `path:"/api/user/tag/group/edit" method:"POST" tags:"标签分组"`
	TagGroupId     uint   `json:"tagGroupId" v:"required#分组ID不能为空"`
	TagGroupName   string `json:"tagGroupName"`
	TagGroupSort   uint   `json:"tagGroupSort"`
	TagGroupEnable int    `json:"tagGroupEnable"`
}

type UserTagGroupEditRes struct{}

// --- 删除分组 ---
type UserTagGroupRemoveReq struct {
	g.Meta     `path:"/api/user/tag/group/remove" method:"POST" tags:"标签分组"`
	TagGroupId uint `json:"tagGroupId" v:"required#分组ID不能为空"`
}

type UserTagGroupRemoveRes struct{}
