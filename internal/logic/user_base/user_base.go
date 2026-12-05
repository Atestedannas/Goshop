package user_base

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sUserBase struct{}

func init() {
	service.RegisterUserBase(&sUserBase{})
}

// List 分页列出所有用户认证信息
func (s *sUserBase) List(ctx context.Context, req *api.UserBaseListReq) (res *api.UserBaseListRes, err error) {
	m := dao.UserBase.Ctx(ctx)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.UserBaseItem
	err = m.Page(req.Page, req.Size).OrderDesc("user_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.UserBaseListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Get 获取指定用户的认证信息
func (s *sUserBase) Get(ctx context.Context, req *api.UserBaseGetReq) (res *api.UserBaseGetRes, err error) {
	record, err := dao.UserBase.Ctx(ctx).Where("user_id", getUserId(ctx)).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.New("用户认证信息不存在")
	}
	var r api.UserBaseGetRes
	if err = record.Struct(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Update 修改用户密码（先校验旧密码，再用 bcrypt 哈希新密码）
func (s *sUserBase) Update(ctx context.Context, req *api.UserBaseUpdateReq) (res *api.UserBaseUpdateRes, err error) {
	userId := getUserId(ctx)

	// 查询当前用户密码（必须是 bcrypt 哈希）
	var current struct{ Password string }
	err = dao.UserBase.Ctx(ctx).Where("user_id", userId).Fields("password").Scan(&current)
	if err != nil {
		return nil, err
	}
	if current.Password == "" {
		return nil, gerror.New("用户不存在")
	}

	// 校验旧密码（req.UserSalt 作为旧密码字段，需 API 层调整）
	// 兼容方案：如果 UserSalt 传了旧密码，则校验；否则跳过（需要前端适配）
	oldPassword := req.UserSalt
	if oldPassword == "" {
		return nil, gerror.New("旧密码不能为空")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(current.Password), []byte(oldPassword)); err != nil {
		return nil, gerror.New("旧密码错误")
	}

	// bcrypt 哈希新密码
	hash, err := bcrypt.GenerateFromPassword([]byte(req.UserPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	_, err = dao.UserBase.Ctx(ctx).Where("user_id", userId).Data(map[string]interface{}{
		"password": string(hash),
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.UserBaseUpdateRes{}, nil
}
