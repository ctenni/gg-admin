package model

type SysApi struct {
	BaseModel
	ParentID int64  `json:"parentId" gorm:"default:0;comment:父ID"`
	Name     string `json:"name" gorm:"size:500;comment:api父级名称"`
	Path     string `json:"path" gorm:"size:500;comment:api路径"`
	Desc     string `json:"desc" gorm:"size:500;comment:api描述"`
	Method   string `json:"method" gorm:"size:255;comment:方法"`
}

func (r SysApi) TableName() string {
	return "sys_api"
}
func (r SysApi) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment 'api接口表'"
}

const (
	SysApiDescSuperAdmin = "superAdmin"
)
