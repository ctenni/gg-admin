package model

type SysMenuBtns struct {
	BmsBaseModel
	Name   string `json:"name" gorm:"size:191;comment:按钮名称"`
	Desc   string `json:"desc" gorm:"size:191;comment:按钮描述"`
	Type   int64  `json:"type" gorm:"size:1;default:1;comment:按钮类型 1 按钮"`
	MenuID int64  `json:"menuId" gorm:"size:191;comment:菜单ID"`
}

func (s SysMenuBtns) TableName() string {
	return "sys_menu_btns"
}
func (s SysMenuBtns) TableComment() string {
	return "ALTER TABLE " + s.TableName() + " COMMENT '菜单-按钮'"
}
