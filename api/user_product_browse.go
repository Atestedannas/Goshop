package api

import "github.com/gogf/gf/v2/frame/g"

// UserProductBrowse 用户浏览记录 API
type UserProductBrowse struct {
	List      UserProductBrowseListReq
	ListRes   UserProductBrowseListRes
	Add       UserProductBrowseAddReq
	AddRes    UserProductBrowseAddRes
	Remove    UserProductBrowseRemoveReq
	RemoveRes UserProductBrowseRemoveRes
}

// --- 列表 ---
type UserProductBrowseListReq struct {
	g.Meta `path:"/api/user/browse/list" method:"GET" tags:"浏览记录"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
	Page   int  `json:"page" d:"1"`
	Size   int  `json:"size" d:"20"`
}

type UserProductBrowseListRes struct {
	Items []UserProductBrowseItem `json:"items"`
	Total int                     `json:"total"`
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
}

type UserProductBrowseItem struct {
	ProductBrowseId uint64 `json:"productBrowseId"`
	ItemId          uint64 `json:"itemId"`
	UserId          uint   `json:"userId"`
	BrowseDate      string `json:"browseDate"`
	BrowseTime      int64  `json:"browseTime"`
	CategoryId      uint   `json:"categoryId"`
}

// --- 新增 ---
type UserProductBrowseAddReq struct {
	g.Meta     `path:"/api/user/browse/add" method:"POST" tags:"浏览记录"`
	ItemId     uint64 `json:"itemId" v:"required#商品SKU不能为空"`
	CategoryId uint   `json:"categoryId"`
}

type UserProductBrowseAddRes struct{}

// --- 删除 ---
type UserProductBrowseRemoveReq struct {
	g.Meta `path:"/api/user/browse/remove" method:"POST" tags:"浏览记录"`
	ItemId uint64 `json:"itemId" v:"required#商品SKU不能为空"`
}

type UserProductBrowseRemoveRes struct{}
