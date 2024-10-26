package timeTool

import (
	"context"
	"github.com/zeromicro/go-zero/core/logc"
	"regexp"
	"strconv"
	"strings"
	"time"
)

/*
AddDurationFromString

从当前时间开始，根据字符串时间间隔，增加时间间隔，返回新的时间对象

@Param *time.Time

如果为nil，则默认当前时间

@Param string

时间间隔字符串，如1h,1d,1w,1m,1y 表示1小时、1天、1周、1月、1年

@return time.Time,error
*/
func AddDurationFromString(t *time.Time, str string) (newTime time.Time, err error) {
	// 使用正则表达式解析字符串
	re := regexp.MustCompile(`(\d+)([hdwmy])`)
	matches := re.FindStringSubmatch(str)

	if len(matches) < 3 {
		logc.Errorf(context.Background(), "invalid duration string: %s", str)
		return
	}

	// 提取数值和单位
	valueStr, unitStr := matches[1], matches[2]
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		logc.Errorf(context.Background(), "error parsing duration: %v", err)
		return
	}

	// 获取当前时间并加上时间间隔
	if t == nil {
		now := time.Now()
		t = &now
	}
	// 根据单位转换成时间间隔
	switch strings.ToLower(unitStr) {
	case "h":
		newTime = t.Add(time.Duration(value) * time.Hour)
	case "d":
		newTime = t.AddDate(0, 0, 1*value)
	case "w":
		newTime = t.AddDate(0, 0, 7*value)
	case "m":
		newTime = t.AddDate(0, 1*value, 0)
	case "y":
		newTime = t.AddDate(1*value, 0, 0)
	default:
		logc.Errorf(context.Background(), "invalid duration 根据单位转换成时间间隔,字符格式不正确 ERRunitStr: %s", unitStr)
		return
	}
	return
}
