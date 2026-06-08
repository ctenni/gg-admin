package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"gg-admin/api/admin/internal/config"
	"gg-admin/common/jwtTool"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/metadata"
	"io"
	"net/http"
	"strconv"
)

type UserTenantMiddleware struct {
}

func NewUserTenantMiddleware(c config.Config) *UserTenantMiddleware {
	return &UserTenantMiddleware{}
}

func (m *UserTenantMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//根据请求中的userId,调用UserClient获取用户上一次关联的学校信息，将tenantId存入上下文中
		//从r的post请求的请求体中，获取userId值
		token := r.Header.Get("Authorization")
		logx.Debugf("token:%v", token)
		userJwtInfoStr := r.Context().Value("userJwtInfo")
		userJwtInfo := &jwtTool.UserJwtInfo{}
		err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
		if err != nil {
			logx.Error(r.Context(), "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
		} else {
			logx.Debugf("从请求体的上下文中获取 userJwtInfo 成功 %+v", userJwtInfo)
		}

		ctx := context.Background()
		if userJwtInfo.RoleID == 1 && userJwtInfo.TenantID == 1 {
			var tenantId int64

			//超管一些接口需要获取自己的租户信息，从登录信息中获取
			getSelfTenantIDList := []string{
				"/admin-api/sys/user/getInfo",
				"/admin-api/sys/user/getMenu",
				"/admin-api/sys/user/changePassword",
			}
			isGetSelf := false
			for _, v := range getSelfTenantIDList {
				if v == r.URL.Path {
					isGetSelf = true
					break
				}
			}

			if isGetSelf {
				tenantId = userJwtInfo.TenantID
			} else {
				//从求参数中获取tenantID参数，放入到上下文中，并返回
				t1 := r.PathValue("tenantID")
				t2 := r.FormValue("tenantID")
				t3 := r.PostFormValue("tenantID")
				logx.Debugf("请求参数:PathValue t1:%+v,FormValue t2:%+v,PostFormValue t3:%+v", t1, t2, t3)
				if "POST" == r.Method {
					tenantModel := struct {
						TenantID int64 `json:"tenantId"`
					}{}
					bodyBytes, _ := io.ReadAll(r.Body)
					r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
					json.Unmarshal(bodyBytes, &tenantModel)

					logx.Debugf("superadmin，将请求参数中的tenantID参数，放入到上下文中,请求参数:tenantModel:%+v", tenantModel)
					tenantId = tenantModel.TenantID

				} else if "GET" == r.Method {
					tenantId, err1 := strconv.ParseInt(r.PathValue("tenantID"), 10, 64)
					if err1 != nil {
						logx.Error(r.Context(), "从请求参数中获取 tenantID 失败 ", err1.Error())
						w.WriteHeader(http.StatusInternalServerError)
						httpx.ErrorCtx(r.Context(), w, err1)
						return
					} else {
						logx.Debugf("从请求参数中获取 tenantID 成功 tenantId:%+v", tenantId)
					}
				}
			}

			ctx = context.WithValue(r.Context(), "tenantID", tenantId)
			ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("tenantID", strconv.FormatInt(tenantId, 10)))
		} else {
			//如果不是superAdmin，将jwt中的用户的tenantId 放入到上下文中，并返回
			ctx = context.WithValue(r.Context(), "tenantID", userJwtInfo.TenantID)
			ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("tenantID", strconv.FormatInt(userJwtInfo.TenantID, 10)))
		}
		r = r.WithContext(ctx)
		next(w, r)

	}
}
