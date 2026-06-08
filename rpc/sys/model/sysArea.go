package model

type SysArea struct {
	BaseTenantModel
	Name     string `json:"name" gorm:"type:varchar(50);comment:地区名称"`
	ParentID int64  `json:"parentId" gorm:"type:bigint;comment:上级ID"`
	Level    int64  `json:"level" gorm:"type:bigint;comment:等级（从0开始）"`
}

func (m *SysArea) TableName() string {
	return "sys_area"
}

func (r SysArea) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '行政区域表'"
}
