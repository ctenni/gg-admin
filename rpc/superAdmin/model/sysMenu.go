package model

type SysMenu struct {
	BaseModel
	MenuLevel   int64  `json:"menuLevel" gorm:"comment:菜单层级"`
	ParentID    int64  `json:"parentId" gorm:"comment:父菜单ID"`
	Path        string `json:"path" gorm:"size:191;comment:路由path"`
	Name        string `json:"name" gorm:"size:191;comment:路由name"`
	Hidden      int64  `json:"hidden" gorm:"size:1;comment:是否在列表隐藏 1是 2否"`
	Component   string `json:"component" gorm:"size:191;comment:对应前端文件路径"`
	Sort        int64  `json:"sort" gorm:"comment:排序标记"`
	Meta        `json:"meta"`
	Children    []*SysMenu    `json:"children" gorm:"-:migration;foreignKey:ParentID;references:ID"`
	SysMenuBtns []*SysMenuBtn `json:"sysMenuBtns" gorm:"-:migration;foreignKey:MenuID;References:ID;"`
}

type Meta struct {
	ActiveName  string `json:"activeName" gorm:"type:text;comment:附加属性"`
	KeepAlive   int64  `json:"keepAlive" gorm:"comment:附加属性，1是 2否"`
	DefaultMenu int64  `json:"defaultMenu" gorm:"comment:附加属性，1是 2否 4 superAdmin"`
	Title       string `json:"title" gorm:"size:191;comment:菜单名"`
	Icon        string `json:"icon" gorm:"size:191;comment:菜单图标"`
	CloseTab    int64  `json:"closeTab" gorm:"size:1;comment:附加属性，1是 2否"`
}

func (SysMenu) TableName() string {
	return "sys_menu"
}
func (s SysMenu) TableComment() string {
	return "ALTER TABLE " + s.TableName() + " COMMENT '菜单管理'"
}

const (
	//自增原子计数 从0 开始
	SysMenuDefaultMenuYes = iota + 1
	SysMenuDefaultMenuNo
	SysMenuDefaultMenuOther
	SysMenuDefaultMenuSuperAdmin
)
