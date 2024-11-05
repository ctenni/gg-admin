package model

type SysRole struct {
	BmsBaseModel
	Name     string `json:"name" gorm:"column:name;comment:角色名称"`
	ParentID int64  `json:"parentId" gorm:"column:parent_id;comment:父角色ID"`
	//DataRoleId    []*SysRole `json:"dataRoleId" gorm:"many2many:sys_data_role_id;"`
	DefaultRouter string        `json:"defaultRouter" gorm:"comment:默认路由"`
	TenantID      int64         `json:"tenantCode" gorm:"comment:租户ID"`
	Children      []*SysRole    `json:"children" gorm:"-:migration;foreignKey:ParentID"`
	SysMenus      []*SysMenu    `json:"sysMenus" gorm:"-:migration;many2many:sys_role_menu;foreignKey:ID;joinForeignKey:RoleID;References:ID;joinReferences:MenuID"`
	SysUsers      []*SysUser    `json:"sysUsers" gorm:"-:migration;many2many:sys_user_role;foreignKey:ID;joinForeignKey:RoleID;References:ID;joinReferences:UserID"`
	SysMenuBtns   []*SysMenuBtn `json:"sysMenuBtns" gorm:"-:migration;many2many:sys_role_btn;foreignKey:ID;joinForeignKey:RoleID;References:ID;joinReferences:BtnID"`
}

func (m *SysRole) TableName() string {
	return "sys_role"
}

func (r SysRole) TableComment() string {
	return "ALTER TABLE " + r.TableName() + " comment '角色表'"
}
