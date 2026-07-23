package user_resource

import (
	"context"

	"goshop/internal/dao"
	"goshop/internal/service"

	"goshop/api"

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

type sUserResource struct{}

func init() {
	service.RegisterUserResource(&sUserResource{})
}

// Get 查询指定用户的资源信息
func (s *sUserResource) Get(ctx context.Context, req *api.UserResourceGetReq) (res *api.UserResourceGetRes, err error) {
	record, err := dao.UserResource.Ctx(ctx).Where("user_id", getUserId(ctx)).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.New("用户资源不存在")
	}
	var r api.UserResourceGetRes
	if err = record.Struct(&r); err != nil {
		return nil, err
	}
	return &r, nil
}
