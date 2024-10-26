package httpTool

import (
	"bytes"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"zsbxxxt-hd/common/errorx"
)

func GetFile2Reader(url string) (reader io.Reader) {
	// 使用http.Get下载图片
	resp, err := http.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	// 检查HTTP响应状态码
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	// 读取响应体到byte切片
	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, resp.Body); err != nil {
		return nil
	}

	// 将byte切片转换为io.Reader
	reader = bytes.NewReader(buf.Bytes())

	// 接下来你可以使用reader来进行后续的操作，比如保存到本地文件
	// 这里演示如何将reader的内容写入本地文件
	//file, err := os.Create("local_image.jpg")
	//if err != nil {
	//	return nil
	//}
	//defer file.Close()
	//
	//if _, err := io.Copy(file, reader); err != nil {
	//	return nil
	//}
	//
	//// 如果需要再次使用reader，你需要重新创建一个新的reader，因为之前的reader已经被读取完毕
	//reader = bytes.NewReader(buf.Bytes())

	return
}

// 获取请求中的IP
func GetRemoteIp(req *http.Request) string {

	//写一个正则表达式 匹配ip:port字符串 ,类似：255.255.255.255:65535 1.1.1.1:1
	// 定义正则表达式
	ipRegex := `^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`
	ipPortRegex := `^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?):([0-9]{1,5})$`
	// 编译正则表达式
	reIp := regexp.MustCompile(ipRegex)
	reIpPort := regexp.MustCompile(ipPortRegex)

	var remoteAddr string
	// RemoteAddr
	//从header中获取 ipv4 XForwardedFor X-Forwarded-For X-Real-Ip X-Real-Ip
	logx.Debugf("《req.RemoteAddr:%v》《Header ipv4:%v》《Header XForwardedFor:%v》《Header X-Forwarded-For:%v》《Header X-Real-Ip:%v》", req.RemoteAddr, req.Header.Get("ipv4"), req.Header.Get("XForwardedFor"), req.Header.Get("X-Forwarded-For"), req.Header.Get("X-Real-Ip"))

	remoteAddr = req.RemoteAddr
	//如果以127.0.0.1 或 ::开头，或者不是ipv4或ip:port格式，则继续从header中获取
	if "" == remoteAddr || strings.Index(remoteAddr, "127.0.0.1") >= 0 || strings.Index(remoteAddr, "::") >= 0 {
		// ipv4
		remoteAddr = req.Header.Get("ipv4")
		if "" == remoteAddr || strings.Index(remoteAddr, "127.0.0.1") >= 0 || strings.Index(remoteAddr, "::") >= 0 {
			remoteAddr = req.Header.Get("XForwardedFor")
			if "" == remoteAddr || strings.Index(remoteAddr, "127.0.0.1") >= 0 || strings.Index(remoteAddr, "::") >= 0 {
				// X-Forwarded-For
				remoteAddr = req.Header.Get("X-Forwarded-For")
				if "" == remoteAddr || strings.Index(remoteAddr, "127.0.0.1") >= 0 || strings.Index(remoteAddr, "::") >= 0 {
					// X-Real-Ip
					remoteAddr = req.Header.Get("X-Real-Ip")
				}
			}
		}
	}

	// 使用正则表达式匹配字符串
	if reIp.MatchString(remoteAddr) {
		logx.Debugf("ip:port正则匹配成功》：remoteAddr:%v", remoteAddr)
	} else if strings.Index(remoteAddr, ":") > 0 && reIpPort.MatchString(remoteAddr) {
		remoteAddr = remoteAddr[:strings.LastIndex(remoteAddr, ":")]
	} else {
		logx.Debugf("ip:port正则匹配失败：remoteAddr:%v", remoteAddr)
	}
	return remoteAddr
}

/*
从redis中获取ip的上次请求毫秒数，与当前时间比较，检查ip请求时间间隔
@param redisClit *redis.Redis redis客户端
@param redisDataKey string 要检查的数据的key(应该村塾13为的毫秒值)
@param intervalTime int64 单位毫秒
*/
func CheckRedisTheKeyRequestMilliSecond(redisClit *redis.Redis, redisDataKey string, intervalTime int64) (ok bool, err error) {
	//ip请求时间间隔是否符合配置，true时才方形
	ok = false
	requestMillisecondStr, err := redisClit.Get(redisDataKey)
	if err != nil {
		logx.Errorf("redis get%v error: %v", redisDataKey, errorx.REDIS_GET_DATA_ERROR)
		err = errorx.SERVER_COMMON_ERROR
		//redis组件存在问题，需要重试
		ok = false
	}
	requestMillisecondStr = strings.TrimSpace(requestMillisecondStr)
	if requestMillisecondStr == "" {
		//没有请求ip时间记录，添加记录 ok=true
		requestMillisecondStr = strconv.FormatInt(time.Now().UnixMilli(), 10)
		err = redisClit.Setex(redisDataKey, requestMillisecondStr, int(intervalTime))
		if err != nil {
			logx.Errorf("redis添加ip请求时间异常setex %v error: %v", redisDataKey, errorx.REDIS_SET_DATA_ERROR)
			err = errorx.SERVER_COMMON_ERROR
			ok = false
		}
		ok = true
	} else {
		nowMillisecond := time.Now().UnixMilli()
		requestMillisecond, err1 := strconv.ParseInt(requestMillisecondStr, 10, 64)
		if err1 != nil {
			logx.Errorf("解析redis中获取的ip的上次请求时间为int64错误：requestMillisecondStr%v,error: %v", requestMillisecondStr, errorx.REDIS_DATA_TYPE_NOT_MATCH_ERROR)
			err = errorx.SERVER_COMMON_ERROR
			ok = false
		}
		//logx.Debugf("nowMillisecond:%d,requestMillisecond:%d,nowMillisecond-requestMillisecond:%d,intervalTime:%d", nowMillisecond, requestMillisecond, nowMillisecond-requestMillisecond, intervalTime)
		logx.Debugf("redisDataKey:%v nowMillisecond-requestMillisecond:%d <= intervalTime * 1000:%d,是否小于间隔时间：%v", redisDataKey, nowMillisecond-requestMillisecond, intervalTime*1000, nowMillisecond-requestMillisecond <= intervalTime*1000)
		if nowMillisecond-requestMillisecond <= intervalTime*1000 {
			err = errorx.STUDENT_REGISTER_INFO_GET_IP_REQUEST_TOO_FREQUENTLY
			//请求时间间隔大于配置时间，ok=false
			ok = false
		} else {
			err = redisClit.Setex(redisDataKey, strconv.FormatInt(nowMillisecond, 10), -1)
			if err != nil {
				logx.Errorf("redis添加ip请求时间数据，异常setex %v error: %v", redisDataKey, errorx.REDIS_SET_DATA_ERROR)
				err = errorx.SERVER_COMMON_ERROR
				ok = false
			}
			//请求时间间隔大于配置时间，ok=true
			ok = true
		}
	}
	return
}
