package tool

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

/*
参数验证工具
*/
func RequestBody[T any](ctx *gin.Context, param T) (T, error) {
	if err := ctx.ShouldBind(&param); err != nil {
		return param, errors.New("参数错误")
	}
	return param, nil
}

func Body[T any](ctx *gin.Context) (T, error) {
	var param T
	if err := ctx.ShouldBind(&param); err != nil {
		return param, errors.New("参数错误")
	}

	return param, nil
}

func Param(ctx *gin.Context, name string) string {
	return ctx.Param(name)
}

func ParamInt(ctx *gin.Context, name string) (int, error) {
	return strconv.Atoi(ctx.Param(name))
}

func ParamInt64(ctx *gin.Context, name string) (int64, error) {
	return strconv.ParseInt(ctx.Param(name), 10, 64)
}

func Query(ctx *gin.Context, name string) string {
	return ctx.Query(name)
}

func QueryInt(ctx *gin.Context, name string) (int, error) {
	return strconv.Atoi(ctx.Query(name))
}

func QueryInt64(ctx *gin.Context, name string) (int64, error) {
	return strconv.ParseInt(ctx.Query(name), 10, 64)
}
