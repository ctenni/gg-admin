package httpTool

import (
	"bytes"
	"io"
	"net/http"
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
