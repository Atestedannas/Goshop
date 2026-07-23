package user

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
	"golang.org/x/crypto/bcrypt"

	"goshop/internal/dao"
	"goshop/internal/model/entity"
	"goshop/internal/service"
)

type sUser struct{}

const (
	loginMaxFail  = 5
	loginLockTime = 900
)

func init() {
	service.RegisterUser(&sUser{})
}

// Login 用户登录：校验账号密码，Redis 防暴力破解，返回 Token
func (s *sUser) Login(ctx context.Context, account, password string) (*entity.UserBase, string, error) {
	failKey := fmt.Sprintf("goshop:login:fail:%s", account)
	ip := g.RequestFromCtx(ctx).GetClientIp()
	ipKey := "goshop:login:ip:" + ip

	// IP 维度限流
	if cached, err := g.Redis().Get(ctx, ipKey); err == nil && !cached.IsNil() && !cached.IsEmpty() {
		if cached.Int64() >= 5 {
			ttl, _ := g.Redis().TTL(ctx, ipKey)
			return nil, "", gerror.Newf("尝试次数过多，请等待 %d 秒后重试", ttl)
		}
	}

	// 账号维度锁定检查
	if count, err := g.Redis().Get(ctx, failKey); err == nil && !count.IsNil() && !count.IsEmpty() {
		if n, _ := strconv.Atoi(count.String()); n >= loginMaxFail {
			return nil, "", gerror.Newf("登录失败次数过多，请 %d 分钟后重试", loginMaxFail/60*loginLockTime/60)
		}
	}

	// 查询用户
	var user entity.UserBase
	err := dao.UserBase.Ctx(ctx).Where("user_account", account).Scan(&user)
	if err != nil {
		return nil, "", err
	}
	if user.UserId == 0 {
		s.recordLoginFail(ctx, failKey, ipKey)
		return nil, "", gerror.New("账号或密码错误")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		s.recordLoginFail(ctx, failKey, ipKey)
		return nil, "", gerror.New("账号或密码错误")
	}

	// 登录成功：清除失败计数
	_, _ = g.Redis().Del(ctx, failKey)
	_, _ = g.Redis().Del(ctx, ipKey)

	// 生成 Token 存入 Redis
	token := grand.S(32)
	_ = g.Redis().SetEX(ctx, "goshop:token:"+token, user.UserId, 7200)

	// 不返回密码
	user.Password = ""
	return &user, token, nil
}

func (s *sUser) recordLoginFail(ctx context.Context, failKey, ipKey string) {
	newCount, _ := g.Redis().Incr(ctx, failKey)
	if newCount == 1 {
		_, _ = g.Redis().Expire(ctx, failKey, int64(loginLockTime))
	}
	ipCount, _ := g.Redis().Incr(ctx, ipKey)
	if ipCount == 1 {
		_, _ = g.Redis().Expire(ctx, ipKey, 300)
	}
	if ipCount >= 5 {
		_, _ = g.Redis().Expire(ctx, ipKey, 900)
	}
}

// Register 用户注册：检查唯一性，bcrypt 哈希密码
func (s *sUser) Register(ctx context.Context, account, password string) (uint, error) {
	count, err := dao.UserBase.Ctx(ctx).Where("user_account", account).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.New("账号已存在")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	id, err := dao.UserBase.Ctx(ctx).Data(g.Map{
		"user_account": account,
		"password":     string(hash),
		"nickname":     account,
	}).InsertAndGetId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// Info 获取当前登录用户信息（userId 从 Context 注入）
func (s *sUser) Info(ctx context.Context) (*entity.UserBase, error) {
	userId := g.RequestFromCtx(ctx).GetCtxVar("userId").Uint()

	key := fmt.Sprintf("userinfo:%d", userId)
	if cached, err := g.Redis().Get(ctx, key); err == nil && !cached.IsNil() && !cached.IsEmpty() {
		var user entity.UserBase
		if json.Unmarshal(cached.Bytes(), &user) == nil {
			user.Password = ""
			return &user, nil
		}
		_, _ = g.Redis().Del(ctx, key)
	}

	var user entity.UserBase
	err := dao.UserBase.Ctx(ctx).Where("user_id", userId).Scan(&user)
	if err != nil {
		return nil, err
	}
	if user.UserId == 0 {
		return nil, gerror.New("用户不存在")
	}

	user.Password = ""
	if data, err := json.Marshal(user); err == nil {
		_ = g.Redis().SetEX(ctx, key, string(data), 300)
	}

	return &user, nil
}
