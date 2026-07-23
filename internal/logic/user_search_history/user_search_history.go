package user_search_history

import (
	"context"
	"database/sql"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sUserSearchHistory struct{}

func init() {
	service.RegisterUserSearchHistory(&sUserSearchHistory{})
}

// List 查询用户搜索历史列表
func (s *sUserSearchHistory) List(ctx context.Context, req *api.UserSearchHistoryListReq) (res *api.UserSearchHistoryListRes, err error) {
	m := dao.UserSearchHistory.Ctx(ctx).Where("user_id", getUserId(ctx))
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserSearchHistoryItem
	err = m.Page(req.Page, req.Size).OrderDesc("search_nums").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserSearchHistoryListRes{
		Items: items,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// Add 新增搜索历史
func (s *sUserSearchHistory) Add(ctx context.Context, req *api.UserSearchHistoryAddReq) (res *api.UserSearchHistoryAddRes, err error) {
	_, err = dao.UserSearchHistory.Ctx(ctx).Data(g.Map{
		"user_id":        getUserId(ctx),
		"search_keyword": req.SearchKeyword,
		"search_nums":    1,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.UserSearchHistoryAddRes{}, nil
}

// Remove 删除搜索记录
func (s *sUserSearchHistory) Remove(ctx context.Context, req *api.UserSearchHistoryRemoveReq) (res *api.UserSearchHistoryRemoveRes, err error) {
	var result sql.Result
	var affected int64
	result, err = dao.UserSearchHistory.Ctx(ctx).Where("search_id", req.SearchId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ = result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("搜索记录不存在或已删除")
	}
	return &api.UserSearchHistoryRemoveRes{}, nil
}

// Clear 清空用户所有搜索历史
func (s *sUserSearchHistory) Clear(ctx context.Context, req *api.UserSearchHistoryClearReq) (res *api.UserSearchHistoryClearRes, err error) {
	_, err = dao.UserSearchHistory.Ctx(ctx).Where("user_id", getUserId(ctx)).Delete()
	if err != nil {
		return nil, err
	}
	return &api.UserSearchHistoryClearRes{}, nil
}
