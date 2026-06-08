### 1. "验证码"

1. route definition

- Url: /admin-api/authHub/user/captcha
- Method: POST
- Request: `CaptchaReq`
- Response: `CaptchaResp`

2. request definition



```golang
type CaptchaReq struct {
}
```


3. response definition



```golang
type CaptchaResp struct {
	CaptchaId string `json:"captchaId"`
	PicPath string `json:"picPath"`
	CaptchaLength int64 `json:"captchaLength"`
	OpenCaptcha bool `json:"openCaptcha"`
}
```

### 2. "login"

1. route definition

- Url: /admin-api/authHub/user/login
- Method: POST
- Request: `LoginReq`
- Response: `LoginResp`

2. request definition



```golang
type LoginReq struct {
	Mobile string `json:"mobile"`
	Password string `json:"password"`
	CaptchaId string `json:"captchaId"`
	CaptchaVal string `json:"captchaVal"`
	SysType int64 `json:"sysType,options=1"`
}
```


3. response definition



```golang
type LoginResp struct {
	AccessToken string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	AccessExpire int64 `json:"accessExpire"`
	RefreshAfter int64 `json:"refreshAfter"`
	SysUserInfo SysUserInfo `json:"sysUserInfo"`
}

type SysUserInfo struct {
	UserID int64 `json:"userId"`
	Nickname string `json:"nickname"`
	MobileCountryCode string `json:"mobileCountryCode"`
	Email string `json:"email"`
	Age int64 `json:"age"`
	Sex int64 `json:"sex"`
	Avatar string `json:"avatar"`
}
```

### 3. "xcx login"

1. route definition

- Url: /admin-api/authHub/user/loginXcx
- Method: POST
- Request: `LoginXcxReq`
- Response: `LoginXcxResp`

2. request definition



```golang
type LoginXcxReq struct {
	Code string `json:"code"`
	SysType int64 `json:"sysType,options=3"`
}
```


3. response definition



```golang
type LoginXcxResp struct {
	AccessToken string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	AccessExpire int64 `json:"accessExpire"`
	RefreshAfter int64 `json:"refreshAfter"`
	SysUserInfo SysUserInfo `json:"sysUserInfo"`
}

type SysUserInfo struct {
	UserID int64 `json:"userId"`
	Nickname string `json:"nickname"`
	MobileCountryCode string `json:"mobileCountryCode"`
	Email string `json:"email"`
	Age int64 `json:"age"`
	Sex int64 `json:"sex"`
	Avatar string `json:"avatar"`
}
```

### 4. "注册"

1. route definition

- Url: /admin-api/authHub/user/register
- Method: POST
- Request: `RegisterReq`
- Response: `RegisterResp`

2. request definition



```golang
type RegisterReq struct {
	Mobile string `json:"mobile"`
	Password string `json:"password"`
	CaptchaId string `json:"captchaId"`
	CaptchaVal string `json:"captchaVal"`
	SysType int64 `json:"sysType,options=1|2|3"`
}
```


3. response definition



```golang
type RegisterResp struct {
	AccessToken string `json:"accessToken"`
	AccessExpire int64 `json:"accessExpire"`
	RefreshAfter int64 `json:"refreshAfter"`
	SysUserInfo SysUserInfo `json:"sysUserInfo"`
}

type SysUserInfo struct {
	UserID int64 `json:"userId"`
	Nickname string `json:"nickname"`
	MobileCountryCode string `json:"mobileCountryCode"`
	Email string `json:"email"`
	Age int64 `json:"age"`
	Sex int64 `json:"sex"`
	Avatar string `json:"avatar"`
}
```

### 5. "GetPodsByNs"

1. route definition

- Url: /admin-api/k8sApi/ns/GetPodsByNs
- Method: GET
- Request: `GetPodsByNsReq`
- Response: `GetPodsByNsResp`

2. request definition



```golang
type GetPodsByNsReq struct {
	Namespace string `json:"namespace"`
}
```


3. response definition



```golang
type GetPodsByNsResp struct {
	Pods []string `json:"pods"`
}
```

### 6. "api创建"

1. route definition

- Url: /admin-api/superAdmin/api/create
- Method: POST
- Request: `SysApiCreatReq`
- Response: `SysApiCreateResp`

2. request definition



```golang
type SysApiCreatReq struct {
	ParentID int64 `json:"parentId"`
	Name string `json:"name"`
	Path string `json:"path"`
	Desc string `json:"desc"`
	Method string `json:"method,options=POST|GET|DELETE|PUT"`
}
```


3. response definition



```golang
type SysApiCreateResp struct {
	ID uint `json:"id"`
}
```

### 7. "api父级创建"

1. route definition

- Url: /admin-api/superAdmin/api/createParent
- Method: POST
- Request: `SysApiCreateParentReq`
- Response: `SysApiCreateParentResp`

2. request definition



```golang
type SysApiCreateParentReq struct {
	ParentID int64 `json:"parentId,options=0"`
	Name string `json:"name"`
}
```


3. response definition



```golang
type SysApiCreateParentResp struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
}
```

### 8. "api删除"

1. route definition

- Url: /admin-api/superAdmin/api/delete
- Method: POST
- Request: `SysApiDeleteReq`
- Response: `SysApiDeleteResp`

2. request definition



```golang
type SysApiDeleteReq struct {
	IDs []int64 `json:"ids"`
}
```


3. response definition



```golang
type SysApiDeleteResp struct {
}
```

### 9. "api获取"

1. route definition

- Url: /admin-api/superAdmin/api/get
- Method: POST
- Request: `SysApiGetReq`
- Response: `SysApiGetResp`

2. request definition



```golang
type SysApiGetReq struct {
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysApiGetResp struct {
	SysApi SysApi `json:"sysApi"`
}

type SysApi struct {
	ID int64 `json:"id"`
	ParentID int64 `json:"parentId"`
	Name string `json:"name"`
	Path string `json:"path,options=POST|GET|DELETE|PUT"`
	Desc string `json:"desc"`
	Method string `json:"method"`
}
```

### 10. "api列表"

1. route definition

- Url: /admin-api/superAdmin/api/list
- Method: POST
- Request: `SysApiListReq`
- Response: `SysApiListResp`

2. request definition



```golang
type SysApiListReq struct {
}
```


3. response definition



```golang
type SysApiListResp struct {
	List []SysApi `json:"list"`
}
```

### 11. "api父级列表获取"

1. route definition

- Url: /admin-api/superAdmin/api/listParent
- Method: POST
- Request: `SysApiListParentReq`
- Response: `SysApiListParentResp`

2. request definition



```golang
type SysApiListParentReq struct {
}
```


3. response definition



```golang
type SysApiListParentResp struct {
	List []SysApi `json:"list"`
}
```

### 12. "api分页列表"

1. route definition

- Url: /admin-api/superAdmin/api/page
- Method: POST
- Request: `SysApiPageReq`
- Response: `SysApiPageResp`

2. request definition



```golang
type SysApiPageReq struct {
	PageNum int `json:"pageNum"`
	PageSize int `json:"pageSize"`
	Desc string `json:"desc"`
	Path string `json:"path"`
	Method string `json:"method,options=POST|GET|DELETE|PUT"`
}
```


3. response definition



```golang
type SysApiPageResp struct {
	List []SysApi `json:"list"`
	Total int64 `json:"total"`
}
```

### 13. "api租户列表"

1. route definition

- Url: /admin-api/superAdmin/api/tenantList
- Method: POST
- Request: `SysApiTenantListReq`
- Response: `SysApiTenantListResp`

2. request definition



```golang
type SysApiTenantListReq struct {
}
```


3. response definition



```golang
type SysApiTenantListResp struct {
	List []SysApi `json:"list"`
}
```

### 14. "api修改"

1. route definition

- Url: /admin-api/superAdmin/api/update
- Method: POST
- Request: `SysApiUpdateReq`
- Response: `SysApiUpdateResp`

2. request definition



```golang
type SysApiUpdateReq struct {
	ID int64 `json:"id"`
	ParentID int64 `json:"parentId"`
	Name string `json:"name"`
	Path string `json:"path"`
	Desc string `json:"desc"`
	Method string `json:"method,options=POST|GET|DELETE|PUT"`
}
```


3. response definition



```golang
type SysApiUpdateResp struct {
}
```

### 15. "添加菜单"

1. route definition

- Url: /admin-api/superAdmin/menu/create
- Method: POST
- Request: `SysMenuCreateReq`
- Response: `SysMenuCreateResp`

2. request definition



```golang
type SysMenuCreateReq struct {
	MenuLevel int64 `json:"menuLevel,optional,"` // 菜单层级
	ParentID int64 `json:"parentId"` // 父菜单ID
	Path string `json:"path"` // 路由path
	Name string `json:"name"` // 路由name
	Hidden int64 `json:"hidden"` // 是否在列表隐藏
	Component string `json:"component"` // 对应前端文件路径
	Sort int64 `json:"sort"` // 排序标记
	Meta Meta `json:"meta"`
	SysMenuBtns []SysMenuBtn `json:"sysMenuBtns"`
}

type Meta struct {
	ActiveName string `json:"activeName,optional"`
	KeepAlive int64 `json:"keepAlive,options=1|2"`
	DefaultMenu int64 `json:"defaultMenu,options=1|2"`
	Title string `json:"title,optional"`
	Icon string `json:"icon,optional"`
	CloseTab int64 `json:"closeTab,options=1|2"`
}
```


3. response definition



```golang
type SysMenuCreateResp struct {
	ID int64 `json:"id"`
}
```

### 16. "删除菜单"

1. route definition

- Url: /admin-api/superAdmin/menu/delete
- Method: POST
- Request: `SysMenuDeleteReq`
- Response: `SysMenuDeleteResp`

2. request definition



```golang
type SysMenuDeleteReq struct {
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysMenuDeleteResp struct {
}
```

### 17. "获取菜单"

1. route definition

- Url: /admin-api/superAdmin/menu/get
- Method: POST
- Request: `SysMenuGetReq`
- Response: `SysMenuGetResp`

2. request definition



```golang
type SysMenuGetReq struct {
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysMenuGetResp struct {
	SysMenu SysMenu `json:"menu"`
}

type SysMenu struct {
	ID int64 `json:"id"`
	MenuLevel int64 `json:"menuLevel"` // 菜单层级
	ParentID int64 `json:"parentId"` // 父菜单ID
	Path string `json:"path"` // 路由path
	Name string `json:"name"` // 路由name
	Hidden int64 `json:"hidden"` // 是否在列表隐藏
	Component string `json:"component"` // 对应前端文件路径
	Sort int64 `json:"sort"` // 排序标记
	Meta Meta `json:"meta"`
	Children []SysMenu `json:"children"`
	SysMenuBtns []SysMenuBtn `json:"sysMenuBtns"`
}

type Meta struct {
}
```

### 18. "获取菜单列表"

1. route definition

- Url: /admin-api/superAdmin/menu/list
- Method: POST
- Request: `SysMenuListReq`
- Response: `SysMenuListResp`

2. request definition



```golang
type SysMenuListReq struct {
}
```


3. response definition



```golang
type SysMenuListResp struct {
	List []SysMenu `json:"list"`
}
```

### 19. "获取租户菜单列表"

1. route definition

- Url: /admin-api/superAdmin/menu/tenantList
- Method: POST
- Request: `SysMenuTenantListReq`
- Response: `SysMenuTenantListResp`

2. request definition



```golang
type SysMenuTenantListReq struct {
}
```


3. response definition



```golang
type SysMenuTenantListResp struct {
	List []SysMenu `json:"list"`
}
```

### 20. "更新菜单"

1. route definition

- Url: /admin-api/superAdmin/menu/update
- Method: POST
- Request: `SysMenuUpdateReq`
- Response: `SysMenuUPdateResp`

2. request definition



```golang
type SysMenuUpdateReq struct {
	ID int64 `json:"id"`
	MenuLevel int64 `json:"menuLevel,optional,"` // 菜单层级
	ParentID int64 `json:"parentId"` // 父菜单ID
	Path string `json:"path"` // 路由path
	Name string `json:"name"` // 路由name
	Hidden int64 `json:"hidden"` // 是否在列表隐藏
	Component string `json:"component"` // 对应前端文件路径
	Sort int64 `json:"sort"` // 排序标记
	Meta Meta `json:"meta"`
	SysMenuBtns []SysMenuBtn `json:"sysMenuBtns"`
}

type Meta struct {
	ActiveName string `json:"activeName,optional"`
	KeepAlive int64 `json:"keepAlive,options=1|2"`
	DefaultMenu int64 `json:"defaultMenu,options=1|2"`
	Title string `json:"title,optional"`
	Icon string `json:"icon,optional"`
	CloseTab int64 `json:"closeTab,options=1|2"`
}
```


3. response definition



```golang
type SysMenuUPdateResp struct {
}
```

### 21. "租户新增"

1. route definition

- Url: /admin-api/superAdmin/tenant/create
- Method: POST
- Request: `SysTenantCreateReq`
- Response: `SysTenantCreateResp`

2. request definition



```golang
type SysTenantCreateReq struct {
	Name string `json:"name"`
}
```


3. response definition



```golang
type SysTenantCreateResp struct {
}
```

### 22. "租户删除"

1. route definition

- Url: /admin-api/superAdmin/tenant/delete
- Method: POST
- Request: `SysTenantDeleteReq`
- Response: `SysTenantDeleteResp`

2. request definition



```golang
type SysTenantDeleteReq struct {
	IDs []int64 `json:"ids"`
}
```


3. response definition



```golang
type SysTenantDeleteResp struct {
}
```

### 23. "租户详情"

1. route definition

- Url: /admin-api/superAdmin/tenant/get
- Method: POST
- Request: `SysTenantGetReq`
- Response: `SysTenantGetResp`

2. request definition



```golang
type SysTenantGetReq struct {
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysTenantGetResp struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	SysRoles []*SysRole `json:"sysRoles"`
}

type SysTenant struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	SysRoles []*SysRole `json:"sysRoles"`
}
```

### 24. "租户列表"

1. route definition

- Url: /admin-api/superAdmin/tenant/list
- Method: POST
- Request: `SysTenantListReq`
- Response: `SysTenantListResp`

2. request definition



```golang
type SysTenantListReq struct {
}
```


3. response definition



```golang
type SysTenantListResp struct {
	List []*SysTenant `json:"list"`
}
```

### 25. "租户分页"

1. route definition

- Url: /admin-api/superAdmin/tenant/page
- Method: POST
- Request: `SysTenantPageReq`
- Response: `SysTenantPageResp`

2. request definition



```golang
type SysTenantPageReq struct {
	PageNum int `json:"pageNum"`
	PageSize int `json:"pageSize"`
	Name string `json:"name"`
}
```


3. response definition



```golang
type SysTenantPageResp struct {
	List []*SysTenant `json:"list"`
	Total int64 `json:"total"`
}
```

### 26. "租户更新"

1. route definition

- Url: /admin-api/superAdmin/tenant/update
- Method: POST
- Request: `SysTenantUpdateReq`
- Response: `SysTenantUpdateResp`

2. request definition



```golang
type SysTenantUpdateReq struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
}
```


3. response definition



```golang
type SysTenantUpdateResp struct {
}
```

### 27. "删除"

1. route definition

- Url: /admin-api/sys/operateLog/delete
- Method: POST
- Request: `SysOperateLogDeleteReq`
- Response: `SysOperateLogDeleteResp`

2. request definition



```golang
type SysOperateLogDeleteReq struct {
	IDs []int64 `json:"ids"`
}
```


3. response definition



```golang
type SysOperateLogDeleteResp struct {
}
```

### 28. "分页查询"

1. route definition

- Url: /admin-api/sys/operateLog/page
- Method: POST
- Request: `SysOperateLogPageReq`
- Response: `SysOperateLogPageResp`

2. request definition



```golang
type SysOperateLogPageReq struct {
	TenantID int64 `json:"tenantID,optional,"`
	PageNum int64 `json:"pageNum"`
	PageSize int64 `json:"pageSize"`
	Title string `json:"title,optional,"`
	Nickname string `json:"nickname,optional,"`
	Url string `json:"url,optional,"`
	Req string `json:"req,optional,"`
	Resp string `json:"resp,optional,"`
	OprTimeStart string `json:"oprTimeStart,optional,"`
	OprTimeEnd string `json:"oprTimeEnd,optional,"`
}
```


3. response definition



```golang
type SysOperateLogPageResp struct {
	List []*SysOperateLog `json:"list"`
	Total int64 `json:"total"`
}
```

### 29. "创建角色"

1. route definition

- Url: /admin-api/sys/role/create
- Method: POST
- Request: `SysRoleCreateReq`
- Response: `SysRoleCreateResp`

2. request definition



```golang
type SysRoleCreateReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	Name string `json:"name"`
	ParentID int64 `json:"parentId"`
}
```


3. response definition



```golang
type SysRoleCreateResp struct {
}
```

### 30. "删除角色"

1. route definition

- Url: /admin-api/sys/role/delete
- Method: POST
- Request: `SysRoleDeleteReq`
- Response: `SysRoleDeleteResp`

2. request definition



```golang
type SysRoleDeleteReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysRoleDeleteResp struct {
}
```

### 31. "获取角色详情"

1. route definition

- Url: /admin-api/sys/role/get
- Method: POST
- Request: `SysRoleGetReq`
- Response: `SysRoleGetResp`

2. request definition



```golang
type SysRoleGetReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysRoleGetResp struct {
	SysRole SysRole `json:"sysRole"`
}

type SysRole struct {
	ID int64 `json:"id"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	DeletedAt string `json:"deletedAt"`
	Name string `json:"name"`
	ParentID int64 `json:"parentId"`
	DefaultRouter string `json:"defaultRouter"`
	Children []*SysRole `json:"children"`
	SysMenus []*SysMenu `json:"sysMenus"`
	SysUsers []*SysUser `json:"sysUsers"`
}
```

### 32. "获取角色api权限"

1. route definition

- Url: /admin-api/sys/role/getApi
- Method: POST
- Request: `SysRoleGetApiReq`
- Response: `SysRoleGetApiResp`

2. request definition



```golang
type SysRoleGetApiReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	RoleID int64 `json:"roleId"`
}
```


3. response definition



```golang
type SysRoleGetApiResp struct {
	RbacApis []RbacApi `json:"rbacApis"`
}
```

### 33. "获取角色菜单"

1. route definition

- Url: /admin-api/sys/role/getMenu
- Method: POST
- Request: `SysRoleGetMenuReq`
- Response: `SysRoleGetMenuResp`

2. request definition



```golang
type SysRoleGetMenuReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	RoleID int64 `json:"roleId"`
}
```


3. response definition



```golang
type SysRoleGetMenuResp struct {
	SysMenus []*SysMenu `json:"sysMenus"`
}
```

### 34. "获取角色菜单按钮权限"

1. route definition

- Url: /admin-api/sys/role/getMenuBtn
- Method: POST
- Request: `SysRoleGetMenuBtnReq`
- Response: `SysRoleGetMenuBtnResp`

2. request definition



```golang
type SysRoleGetMenuBtnReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	RoleID int64 `json:"roleId"`
	MenuID int64 `json:"menuId"`
}
```


3. response definition



```golang
type SysRoleGetMenuBtnResp struct {
	SysMenuBtns []SysMenuBtn `json:"sysMenuBtns"`
}
```

### 35. "获取角色列表"

1. route definition

- Url: /admin-api/sys/role/list
- Method: POST
- Request: `SysRoleListReq`
- Response: `SysRoleListResp`

2. request definition



```golang
type SysRoleListReq struct {
	TenantID int64 `json:"tenantId,optional,"`
}
```


3. response definition



```golang
type SysRoleListResp struct {
	List []*SysRole `json:"list"`
}
```

### 36. "更新角色"

1. route definition

- Url: /admin-api/sys/role/update
- Method: POST
- Request: `SysRoleUpdateReq`
- Response: `SysRoleUpdateResp`

2. request definition



```golang
type SysRoleUpdateReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	ID int64 `json:"id"`
	Name string `json:"name"`
}
```


3. response definition



```golang
type SysRoleUpdateResp struct {
}
```

### 37. "设置角色菜单关联"

1. route definition

- Url: /admin-api/sys/roleApi/setRoleApi
- Method: POST
- Request: `SetSysRoleApiReq`
- Response: `SetSysRoleApiResp`

2. request definition



```golang
type SetSysRoleApiReq struct {
	TenantID int64 `json:"tenantId,optional,"`
	UserID int64 `json:"userId,optional,"`
	RoleID int64 `json:"roleId"`
	RbacApis []RbacApi `json:"rbacApis"`
}
```


3. response definition



```golang
type SetSysRoleApiResp struct {
}
```

### 38. "设置角色按钮关联"

1. route definition

- Url: /admin-api/sys/roleBtn/setRoleBtn
- Method: POST
- Request: `SetRoleBtnReq`
- Response: `SetRoleBtnResp`

2. request definition



```golang
type SetRoleBtnReq struct {
	TenantId int64 `json:"tenantId,optional,"`
	RoleID int64 `json:"roleId"`
	MenuID int64 `json:"menuId"`
	BtnIDs []int64 `json:"btnIds"`
}
```


3. response definition



```golang
type SetRoleBtnResp struct {
}
```

### 39. "新增信息"

1. route definition

- Url: /admin-api/sys/user/create
- Method: POST
- Request: `SysuserCreateReq`
- Response: `SysuserCreateResp`

2. request definition



```golang
type SysuserCreateReq struct {
	Mobile string `json:"mobile"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Email string `json:"email,optional,"`
	Age int64 `json:"age,optional,"`
	Sex int64 `json:"sex,optional,"`
	Avatar string `json:"avatar,optional,"`
	RoleIDS []int64 `json:"roleIds,optional"`
	Satus int64 `json:"status"`
	SysType int64 `json:"sysType"`
}
```


3. response definition



```golang
type SysuserCreateResp struct {
}
```

### 40. "删除"

1. route definition

- Url: /admin-api/sys/user/delete
- Method: POST
- Request: `SysuserDeleteReq`
- Response: `SysuserDeleteResp`

2. request definition



```golang
type SysuserDeleteReq struct {
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysuserDeleteResp struct {
}
```

### 41. "获取信息"

1. route definition

- Url: /admin-api/sys/user/get
- Method: POST
- Request: `SysUserGetReq`
- Response: `SysUserGetResp`

2. request definition



```golang
type SysUserGetReq struct {
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysUserGetResp struct {
	SysUser SysUser `json:"sysUser"`
}

type SysUser struct {
	ID int64 `json:"id"`
	Mobile string `json:"mobile"`
	SysType int64 `json:"sysType"`
	OpenID string `json:"openID"`
	UnionID string `json:"unionID"`
	IsFirstLogin int64 `json:"isFirstLogin"`
	Status int64 `json:"status"`
	DeptID int64 `json:"deptID"`
	Remark string `json:"remark"`
	LoginTime string `json:"loginTime"`
	LoginIp string `json:"loginIp"`
	LoginOs string `json:"loginOs"`
	LoginBrowser string `json:"loginBrowser"`
	CreatedBy string `json:"createdBy"`
	UpdatedBy string `json:"updatedBy"`
	TenantID int64 `json:"tenantId" gorm:"comment:用户所属租户id"`
	RoleID int64 `json:"roleID"`
	SysUserInfo SysUserInfo `json:"sysUserInfo"`
	SysTenant SysTenant `json:"sysTenant"`
	SysRole SysRole `json:"sysRole"`
	SysRoles []SysRole `json:"sysRoles"`
}

type SysUserInfo struct {
}

type SysTenant struct {
}

type SysRole struct {
}
```

### 42. "获取当前用户信息"

1. route definition

- Url: /admin-api/sys/user/getInfo
- Method: POST
- Request: `SysUserGetInfoReq`
- Response: `SysUserGetInfoResp`

2. request definition



```golang
type SysUserGetInfoReq struct {
	UserID int64 `json:"userId,optional,"`
}
```


3. response definition



```golang
type SysUserGetInfoResp struct {
	SysUser SysUser `json:"sysUser"`
}

type SysUser struct {
	ID int64 `json:"id"`
	Mobile string `json:"mobile"`
	SysType int64 `json:"sysType"`
	OpenID string `json:"openID"`
	UnionID string `json:"unionID"`
	IsFirstLogin int64 `json:"isFirstLogin"`
	Status int64 `json:"status"`
	DeptID int64 `json:"deptID"`
	Remark string `json:"remark"`
	LoginTime string `json:"loginTime"`
	LoginIp string `json:"loginIp"`
	LoginOs string `json:"loginOs"`
	LoginBrowser string `json:"loginBrowser"`
	CreatedBy string `json:"createdBy"`
	UpdatedBy string `json:"updatedBy"`
	TenantID int64 `json:"tenantId" gorm:"comment:用户所属租户id"`
	RoleID int64 `json:"roleID"`
	SysUserInfo SysUserInfo `json:"sysUserInfo"`
	SysTenant SysTenant `json:"sysTenant"`
	SysRole SysRole `json:"sysRole"`
	SysRoles []SysRole `json:"sysRoles"`
}

type SysUserInfo struct {
}

type SysTenant struct {
}

type SysRole struct {
}
```

### 43. "获取当前用户菜单列表"

1. route definition

- Url: /admin-api/sys/user/getMenu
- Method: POST
- Request: `SysUserGetMenuReq`
- Response: `SysUserGetMenuResp`

2. request definition



```golang
type SysUserGetMenuReq struct {
	UserID int64 `json:"userId,optional,"`
	RoleID int64 `json:"roleId,optional,"`
}
```


3. response definition



```golang
type SysUserGetMenuResp struct {
	SysMenus []SysMenu `json:"sysMenus"`
}
```

### 44. "获取用户列表"

1. route definition

- Url: /admin-api/sys/user/list
- Method: POST
- Request: `SysUserListReq`
- Response: `SysUserListResp`

2. request definition



```golang
type SysUserListReq struct {
	PageNum int64 `json:"pageNum"`
	PageSize int64 `json:"pageSize"`
	Mobile string `json:"mobile,optional,"`
	Nickname string `json:"nickname,optional,"`
	Email string `json:"email,optional,"`
	Status int64 `json:"status,options=1|2"`
}
```


3. response definition



```golang
type SysUserListResp struct {
	List []SysUser `json:"list"`
	Total int64 `json:"total"`
}
```

### 45. "重置密码"

1. route definition

- Url: /admin-api/sys/user/resetPassword
- Method: POST
- Request: `SysuserResetPasswordReq`
- Response: `SysuserResetPasswordResp`

2. request definition



```golang
type SysuserResetPasswordReq struct {
	ID int64 `json:"id"`
}
```


3. response definition



```golang
type SysuserResetPasswordResp struct {
}
```

### 46. "修改信息"

1. route definition

- Url: /admin-api/sys/user/update
- Method: POST
- Request: `SysuserUpdateReq`
- Response: `SysuserUpdateResp`

2. request definition



```golang
type SysuserUpdateReq struct {
	ID int64 `json:"id"`
	Nickname string `json:"nickname"`
	Email string `json:"email,optional,"`
	Age int64 `json:"age,optional,`
	Sex int64 `json:"sex,optional,"`
	Avatar string `json:"avatar,optional,"`
	RoleIDS []int64 `json:"roleIds,optional"`
	Status int64 `json:"status"`
}
```


3. response definition



```golang
type SysuserUpdateResp struct {
}
```

### 47. "修改密码"

1. route definition

- Url: /admin-api/sys/user/changePassword
- Method: POST
- Request: `ChangePasswordReq`
- Response: `ChangePasswordResp`

2. request definition



```golang
type ChangePasswordReq struct {
	UserID int64 `json:"userID,optional,"`
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}
```


3. response definition



```golang
type ChangePasswordResp struct {
}
```

### 48. "退出登录"

1. route definition

- Url: /admin-api/sys/user/logout
- Method: POST
- Request: `LogoutReq`
- Response: `LogoutResp`

2. request definition



```golang
type LogoutReq struct {
}
```


3. response definition



```golang
type LogoutResp struct {
}
```

