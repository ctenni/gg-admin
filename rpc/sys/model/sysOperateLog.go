package model

import "time"

/*
	Params
	Response
	Status
	DeptName
	UseTime
	Browser
	Os
	IP
	Time
*/
// SysOperateLog 系统操作日志表
type SysOperateLog struct {
	BaseTenantModel
	UserID   int64     `json:"userId" gorm:"not null;comment:用户ID;"`
	Title    string    `json:"title" gorm:"column:title;not null;comment:系统模块"` // 系统模块
	Type     int64     `json:"type" gorm:"comment:操作类型;"`
	Nickname string    `json:"nickname" gorm:"not null;comment:操作人员;"`
	Method   string    `json:"method" gorm:"not null;comment:请求方式"`
	Url      string    `json:"url" gorm:"not null;comment:操作方法"`
	Req      string    `json:"req" gorm:"size:4000;comment:请求参数"`
	Resp     string    `json:"resp" gorm:"size:4000;comment:返回参数"`
	Status   int64     `json:"status" gorm:"comment:操作状态"`
	UseTime  int64     `json:"useTime" gorm:"comment:执行时长(毫秒)"`
	Browser  string    `json:"browser" gorm:"size:255;comment:浏览器"`
	Os       string    `json:"os" gorm:"size:255;comment:操作系统"`
	IP       string    `json:"ip" gorm:"size:255;comment:操作IP"`
	OprTime  time.Time `json:"oprTime" gorm:"comment:操作时间"`
}

// TableName SysOperateLog's table name
func (r SysOperateLog) TableName() string {
	return "sys_operate_log"
}

func (r SysOperateLog) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " COMMENT '系统操作日志表'"
}
