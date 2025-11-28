package zentao

// 通用类型定义

type User struct {
	ID       int    `json:"id,omitempty"`
	Account  string `json:"account,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	Realname string `json:"realname,omitempty"`
}

// CreateTokensRequest 获取Token请求
type CreateTokensRequest struct {
	Account string `json:"account,omitempty"` // 登录名
	Password string `json:"password,omitempty"` // 密码
}

// CreateTokensResponse 获取Token响应
type CreateTokensResponse struct {
	Token string `json:"token,omitempty"`
}

// GetUserResponse 获取用户信息响应
type GetUserResponse struct {
	ID int `json:"id,omitempty"`
	Company int `json:"company,omitempty"`
	Type string `json:"type,omitempty"`
	Dept int `json:"dept,omitempty"`
	Account string `json:"account,omitempty"`
	Role string `json:"role,omitempty"`
	Realname string `json:"realname,omitempty"`
	Nickname interface{} `json:"nickname,omitempty"`
	Commiter interface{} `json:"commiter,omitempty"`
	Avatar interface{} `json:"avatar,omitempty"`
	Birthday string `json:"birthday,omitempty"`
	Gender string `json:"gender,omitempty"`
	Email interface{} `json:"email,omitempty"`
	Skype interface{} `json:"skype,omitempty"`
	Qq interface{} `json:"qq,omitempty"`
	Mobile interface{} `json:"mobile,omitempty"`
	Phone interface{} `json:"phone,omitempty"`
	Weixin interface{} `json:"weixin,omitempty"`
	Dingding interface{} `json:"dingding,omitempty"`
	Slack interface{} `json:"slack,omitempty"`
	Whatsapp interface{} `json:"whatsapp,omitempty"`
	Address interface{} `json:"address,omitempty"`
	Zipcode interface{} `json:"zipcode,omitempty"`
	Nature interface{} `json:"nature,omitempty"`
	Analysis interface{} `json:"analysis,omitempty"`
	Strategy interface{} `json:"strategy,omitempty"`
	Join string `json:"join,omitempty"`
	Visits int `json:"visits,omitempty"`
	Ip string `json:"ip,omitempty"`
	Last string `json:"last,omitempty"`
	Fails int `json:"fails,omitempty"`
	Locked string `json:"locked,omitempty"`
	Ranzhi interface{} `json:"ranzhi,omitempty"`
	Score int `json:"score,omitempty"`
	Scorelevel int `json:"scoreLevel,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

// ListUserResponse 获取我的个人信息响应
type ListUserResponse struct {
	Profile Profile `json:"profile,omitempty"`
}

// DeleteUsersResponse 删除用户响应
type DeleteUsersResponse struct {
	Message string `json:"message,omitempty"`
}

// CreateUsersRequest 创建用户请求
type CreateUsersRequest struct {
	Account string `json:"account,omitempty"` // 账号
	Password string `json:"password,omitempty"` // 密码
	Realname string `json:"realname,omitempty"` // 真实姓名
	Visions []interface{} `json:"visions,omitempty"` // 界面 [“rnd”, “lite”]，(研发综合界面 rnd, 运营管理界面 lite)。默认是rnd
}

// CreateUsersResponse 创建用户响应
type CreateUsersResponse struct {
	ID int `json:"id,omitempty"`
	Company int `json:"company,omitempty"`
	Type string `json:"type,omitempty"`
	Dept int `json:"dept,omitempty"`
	Account string `json:"account,omitempty"`
	Role interface{} `json:"role,omitempty"`
	Realname string `json:"realname,omitempty"`
	Pinyin interface{} `json:"pinyin,omitempty"`
	Nickname interface{} `json:"nickname,omitempty"`
	Commiter interface{} `json:"commiter,omitempty"`
	Avatar interface{} `json:"avatar,omitempty"`
	Birthday string `json:"birthday,omitempty"`
	Gender string `json:"gender,omitempty"`
	Email interface{} `json:"email,omitempty"`
	Skype interface{} `json:"skype,omitempty"`
	Qq interface{} `json:"qq,omitempty"`
	Mobile interface{} `json:"mobile,omitempty"`
	Phone interface{} `json:"phone,omitempty"`
	Weixin interface{} `json:"weixin,omitempty"`
	Dingding interface{} `json:"dingding,omitempty"`
	Slack interface{} `json:"slack,omitempty"`
	Whatsapp interface{} `json:"whatsapp,omitempty"`
	Address interface{} `json:"address,omitempty"`
	Zipcode interface{} `json:"zipcode,omitempty"`
	Nature interface{} `json:"nature,omitempty"`
	Analysis interface{} `json:"analysis,omitempty"`
	Strategy interface{} `json:"strategy,omitempty"`
	Join string `json:"join,omitempty"`
	Visits int `json:"visits,omitempty"`
	Visions string `json:"visions,omitempty"`
	Ip interface{} `json:"ip,omitempty"`
	Last string `json:"last,omitempty"`
	Fails int `json:"fails,omitempty"`
	Locked interface{} `json:"locked,omitempty"`
	Feedback string `json:"feedback,omitempty"`
	Ranzhi interface{} `json:"ranzhi,omitempty"`
	Ldap interface{} `json:"ldap,omitempty"`
	Score int `json:"score,omitempty"`
	Scorelevel int `json:"scoreLevel,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Clientstatus string `json:"clientStatus,omitempty"`
	Clientlang string `json:"clientLang,omitempty"`
}

// UpdateUsersRequest 修改用户信息请求
type UpdateUsersRequest struct {
	Dept int `json:"dept,omitempty"` // 所属部门
	Role string `json:"role,omitempty"` // 角色
	Mobile string `json:"mobile,omitempty"` // 手机号
	Realname string `json:"realname,omitempty"` // 真实姓名
	Email string `json:"email,omitempty"` // 邮箱
	Phone string `json:"phone,omitempty"` // 电话号码
}

// UpdateUsersResponse 修改用户信息响应
type UpdateUsersResponse struct {
	ID int `json:"id,omitempty"`
	Company int `json:"company,omitempty"`
	Type string `json:"type,omitempty"`
	Dept int `json:"dept,omitempty"`
	Account string `json:"account,omitempty"`
	Role string `json:"role,omitempty"`
	Realname string `json:"realname,omitempty"`
	Nickname interface{} `json:"nickname,omitempty"`
	Commiter interface{} `json:"commiter,omitempty"`
	Avatar interface{} `json:"avatar,omitempty"`
	Birthday string `json:"birthday,omitempty"`
	Gender string `json:"gender,omitempty"`
	Email interface{} `json:"email,omitempty"`
	Skype interface{} `json:"skype,omitempty"`
	Qq interface{} `json:"qq,omitempty"`
	Mobile interface{} `json:"mobile,omitempty"`
	Phone interface{} `json:"phone,omitempty"`
	Weixin interface{} `json:"weixin,omitempty"`
	Dingding interface{} `json:"dingding,omitempty"`
	Slack interface{} `json:"slack,omitempty"`
	Whatsapp interface{} `json:"whatsapp,omitempty"`
	Address interface{} `json:"address,omitempty"`
	Zipcode interface{} `json:"zipcode,omitempty"`
	Nature interface{} `json:"nature,omitempty"`
	Analysis interface{} `json:"analysis,omitempty"`
	Strategy interface{} `json:"strategy,omitempty"`
	Join string `json:"join,omitempty"`
	Visits int `json:"visits,omitempty"`
	Ip string `json:"ip,omitempty"`
	Last string `json:"last,omitempty"`
	Fails int `json:"fails,omitempty"`
	Locked string `json:"locked,omitempty"`
	Ranzhi interface{} `json:"ranzhi,omitempty"`
	Score int `json:"score,omitempty"`
	Scorelevel int `json:"scoreLevel,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

// ListUsersResponse 获取用户列表响应
type ListUsersResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Users []User `json:"users,omitempty"`
}

// ListProgramsResponse 获取项目集列表响应
type ListProgramsResponse struct {
	Programs []Program `json:"programs,omitempty"`
}

// UpdateProgramsRequest 修改项目集请求
type UpdateProgramsRequest struct {
	Name string `json:"name,omitempty"` // 项目名称
	Parent string `json:"parent,omitempty"` // 父项目集，0表示没有父项目集
	PM string `json:"PM,omitempty"` // 项目负责人
	Budget int `json:"budget,omitempty"` // 预算金额
	Budgetunit string `json:"budgetUnit,omitempty"` // 预算币种(CNY | USD)
	Desc string `json:"desc,omitempty"` // 项目集描述
	Begin string `json:"begin,omitempty"` // 预计开始日期
	End string `json:"end,omitempty"` // 预计结束日期
	Acl string `json:"acl,omitempty"` // 访问控制(open 公开 | private 私有)
	Whitelist []interface{} `json:"whitelist,omitempty"` // 白名单
}

// UpdateProgramsResponse 修改项目集响应
type UpdateProgramsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model interface{} `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget interface{} `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth string `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan string `json:"realBegan,omitempty"`
	Realend string `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion interface{} `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

// GetProgramResponse 获取项目集详情响应
type GetProgramResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model interface{} `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth interface{} `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code interface{} `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan interface{} `json:"realBegan,omitempty"`
	Realend interface{} `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion interface{} `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

// DeleteProgramsResponse 删除项目集响应
type DeleteProgramsResponse struct {
	Message string `json:"message,omitempty"`
}

// CreateProgramsRequest 创建项目集请求
type CreateProgramsRequest struct {
	Name string `json:"name,omitempty"` // 项目名称
	Parent string `json:"parent,omitempty"` // 父项目集，0表示没有父项目集
	PM string `json:"PM,omitempty"` // 项目负责人
	Budget int `json:"budget,omitempty"` // 预算金额
	Budgetunit string `json:"budgetUnit,omitempty"` // 预算币种(CNY | USD)
	Desc string `json:"desc,omitempty"` // 项目集描述
	Begin string `json:"begin,omitempty"` // 预计开始日期
	End string `json:"end,omitempty"` // 预计结束日期
	Acl string `json:"acl,omitempty"` // 访问控制(open 公开 | private 私有)
	Whitelist []interface{} `json:"whitelist,omitempty"` // 白名单，只有acl = private才生效
}

// CreateProgramsResponse 创建项目集响应
type CreateProgramsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model interface{} `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth interface{} `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code interface{} `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan interface{} `json:"realBegan,omitempty"`
	Realend interface{} `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion interface{} `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

// CreateProductsRequest 创建产品请求
type CreateProductsRequest struct {
	Name string `json:"name,omitempty"` // 产品名称
	Program int `json:"program,omitempty"` // 所属项目集
	Code int `json:"code,omitempty"` // 产品代号
	Line int `json:"line,omitempty"` // 所属产品线
	PO User `json:"PO,omitempty"` // 产品负责人
	QD User `json:"QD,omitempty"` // 测试负责人
	RD User `json:"RD,omitempty"` // 发布负责人
	Type string `json:"type,omitempty"` // 产品类型(normal 正常 | branch 多分支 | )
	Desc string `json:"desc,omitempty"` // 产品描述
	Acl string `json:"acl,omitempty"` // 访问控制（open 公开 | private 私有）
	Whitelist []interface{} `json:"whitelist,omitempty"` // 白名单
}

// CreateProductsResponse 创建产品响应
type CreateProductsResponse struct {
	Total int `json:"total,omitempty"`
	Products []Product `json:"products,omitempty"`
}

// ListProductsResponse 获取产品列表响应
type ListProductsResponse struct {
	Total int `json:"total,omitempty"`
	Products []Product `json:"products,omitempty"`
}

// GetProductResponse 获取产品详情响应
type GetProductResponse struct {
	ID int `json:"id,omitempty"`
	Program int `json:"program,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Bind string `json:"bind,omitempty"`
	Line int `json:"line,omitempty"`
	Type string `json:"type,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Desc string `json:"desc,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Reviewer interface{} `json:"reviewer,omitempty"` // 可能是多种类型
	Createdby interface{} `json:"createdBy,omitempty"` // 可能是多种类型
	Createddate string `json:"createdDate,omitempty"`
	Createdversion interface{} `json:"createdVersion,omitempty"`
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Plans int `json:"plans,omitempty"`
	Releases int `json:"releases,omitempty"`
	Builds int `json:"builds,omitempty"`
	Cases int `json:"cases,omitempty"`
	Projects int `json:"projects,omitempty"`
	Executions int `json:"executions,omitempty"`
	Bugs int `json:"bugs,omitempty"`
	Docs int `json:"docs,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
	Casereview bool `json:"caseReview,omitempty"`
}

// UpdateProductRequest 编辑产品请求
type UpdateProductRequest struct {
	Name string `json:"name,omitempty"` // 产品名称
	Code string `json:"code,omitempty"` // 产品代号
	Type string `json:"type,omitempty"` // 产品类型(normal 正常 | branch 多分支 | platform 多平台)
	Line int `json:"line,omitempty"` // 所属产品线
	Program int `json:"program,omitempty"` // 所属项目集
	Status string `json:"status,omitempty"` // 产品状态(normal 正常 | closed 已关闭)
	Desc string `json:"desc,omitempty"` // 产品描述，富文本
}

// UpdateProductResponse 编辑产品响应
type UpdateProductResponse struct {
	ID int `json:"id,omitempty"`
	Program int `json:"program,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Bind string `json:"bind,omitempty"`
	Line int `json:"line,omitempty"`
	Type string `json:"type,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Desc string `json:"desc,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Reviewer interface{} `json:"reviewer,omitempty"` // 可能是多种类型
	Createdby interface{} `json:"createdBy,omitempty"` // 可能是多种类型
	Createddate string `json:"createdDate,omitempty"`
	Createdversion interface{} `json:"createdVersion,omitempty"`
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Plans int `json:"plans,omitempty"`
	Releases int `json:"releases,omitempty"`
	Builds int `json:"builds,omitempty"`
	Cases int `json:"cases,omitempty"`
	Projects int `json:"projects,omitempty"`
	Executions int `json:"executions,omitempty"`
	Bugs int `json:"bugs,omitempty"`
	Docs int `json:"docs,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
	Casereview bool `json:"caseReview,omitempty"`
}

// DeleteProductResponse 删除产品响应
type DeleteProductResponse struct {
	Message string `json:"message,omitempty"`
}

// CreateProductsPlansRequest 创建计划请求
type CreateProductsPlansRequest struct {
	Branch int `json:"branch,omitempty"` // 所属分支
	Title string `json:"title,omitempty"` // 计划名称
	Begin string `json:"begin,omitempty"` // 计划开始日期
	End string `json:"end,omitempty"` // 计划结束日期
	Desc string `json:"desc,omitempty"` // 计划描述
	Parent int `json:"parent,omitempty"` // 所属父计划
}

// CreateProductsPlansResponse 创建计划响应
type CreateProductsPlansResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []Bug `json:"bugs,omitempty"`
}

// GetProductsPlanResponse 获取产品计划列表响应
type GetProductsPlanResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Plans []Plan `json:"plans,omitempty"`
}

// GetProductplanResponse 获取计划详情响应
type GetProductplanResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []Bug `json:"bugs,omitempty"`
}

// UpdateProductplansRequest 修改计划请求
type UpdateProductplansRequest struct {
	Branch int `json:"branch,omitempty"` // 所属分支
	Title string `json:"title,omitempty"` // 计划名称
	Begin string `json:"begin,omitempty"` // 计划开始日期
	End string `json:"end,omitempty"` // 计划结束日期
	Desc string `json:"desc,omitempty"` // 计划描述
}

// UpdateProductplansResponse 修改计划响应
type UpdateProductplansResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []Bug `json:"bugs,omitempty"`
}

// DeleteProductsplanResponse 删除计划响应
type DeleteProductsplanResponse struct {
	Message string `json:"message,omitempty"`
}

// CreateProductplansLinkstoriesRequest 产品计划关联需求请求
type CreateProductplansLinkstoriesRequest struct {
	Stories []interface{} `json:"stories,omitempty"` // 新增关联的需求，比如 [1, 2]
}

// CreateProductplansLinkstoriesResponse 产品计划关联需求响应
type CreateProductplansLinkstoriesResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []interface{} `json:"bugs,omitempty"`
}

// CreateProductplansUnlinkstoriesRequest 产品计划取消关联需求请求
type CreateProductplansUnlinkstoriesRequest struct {
	Stories []interface{} `json:"stories,omitempty"` // 取消关联的需求ID，比如 [1, 2]
}

// CreateProductplansUnlinkstoriesResponse 产品计划取消关联需求响应
type CreateProductplansUnlinkstoriesResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []interface{} `json:"bugs,omitempty"`
}

// CreateProductsLinkbugsRequest 产品计划关联Bug请求
type CreateProductsLinkbugsRequest struct {
	Bugs []interface{} `json:"bugs,omitempty"` // 关联的Bug ID，比如 [1, 2]
}

// CreateProductsLinkbugsResponse 产品计划关联Bug响应
type CreateProductsLinkbugsResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []Bug `json:"bugs,omitempty"`
}

// CreateProductplansUnlinkbugsRequest 产品计划取消关联Bug请求
type CreateProductplansUnlinkbugsRequest struct {
	Bugs []interface{} `json:"bugs,omitempty"` // 取消关联的Bug ID，比如 [1, 2]
}

// CreateProductplansUnlinkbugsResponse 产品计划取消关联Bug响应
type CreateProductplansUnlinkbugsResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []interface{} `json:"bugs,omitempty"`
}

// GetProjectsReleaseResponse 获取项目发布列表响应
type GetProjectsReleaseResponse struct {
	Total int `json:"total,omitempty"`
	Releases []Release `json:"releases,omitempty"`
}

// GetProductsReleaseResponse 获取产品发布列表响应
type GetProductsReleaseResponse struct {
	Total int `json:"total,omitempty"`
	Releases []Release `json:"releases,omitempty"`
}

// GetProjectsStorieResponse 获取项目需求列表响应
type GetProjectsStorieResponse struct {
	Page int `json:"page,omitempty"` // 当前页面
	Total int `json:"total,omitempty"` // 需求总数
	Limit int `json:"limit,omitempty"` // 每页需求数
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
}

// CreateStoriesChangeRequest 变更需求请求
type CreateStoriesChangeRequest struct {
	Title string `json:"title,omitempty"` // 需求标题
	Spec string `json:"spec,omitempty"` // 需求描述
	Verify string `json:"verify,omitempty"` // 验收标准
}

// CreateStoriesChangeResponse 变更需求响应
type CreateStoriesChangeResponse struct {
	ID int `json:"id,omitempty"`
	Parent int `json:"parent,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Plan string `json:"plan,omitempty"`
	Source string `json:"source,omitempty"`
	Sourcenote interface{} `json:"sourceNote,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Type string `json:"type,omitempty"`
	Category string `json:"category,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Stage string `json:"stage,omitempty"`
	Stagedby interface{} `json:"stagedBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate interface{} `json:"assignedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Tobug int `json:"toBug,omitempty"`
	Childstories interface{} `json:"childStories,omitempty"`
	Linkstories interface{} `json:"linkStories,omitempty"`
	Duplicatestory int `json:"duplicateStory,omitempty"`
	Version int `json:"version,omitempty"`
	Urchanged string `json:"URChanged,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Spec string `json:"spec,omitempty"`
	Verify string `json:"verify,omitempty"`
	Executions Executions `json:"executions,omitempty"`
	Tasks Tasks `json:"tasks,omitempty"`
	Stages []interface{} `json:"stages,omitempty"`
	Plantitle Plantitle `json:"planTitle,omitempty"`
	Children []interface{} `json:"children,omitempty"`
}

// GetProductsStorieResponse 获取产品需求列表响应
type GetProductsStorieResponse struct {
	Page int `json:"page,omitempty"` // 当前页面
	Total int `json:"total,omitempty"` // 需求总数
	Limit int `json:"limit,omitempty"` // 每页需求数
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
}

// CreateStoriesRequest 创建需求请求
type CreateStoriesRequest struct {
	Title string `json:"title,omitempty"` // 需求标题
	Product int `json:"product,omitempty"` // 所属产品
	Pri int `json:"pri,omitempty"` // 优先级
	Category string `json:"category,omitempty"` // 需求类型
	Spec string `json:"spec,omitempty"` // 需求描述
	Verify string `json:"verify,omitempty"` // 验收标准
	Source string `json:"source,omitempty"` // 需求来源
	Sourcenote string `json:"sourceNote,omitempty"` // 来源备注
	Estimate float64 `json:"estimate,omitempty"` // 预计工时
	Keywords string `json:"keywords,omitempty"` // 关键词
}

// CreateStoriesResponse 创建需求响应
type CreateStoriesResponse struct {
	ID int `json:"id,omitempty"`
	Parent int `json:"parent,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Plan interface{} `json:"plan,omitempty"`
	Source interface{} `json:"source,omitempty"`
	Sourcenote interface{} `json:"sourceNote,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Type string `json:"type,omitempty"`
	Category string `json:"category,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Stage string `json:"stage,omitempty"`
	Stagedby interface{} `json:"stagedBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate interface{} `json:"assignedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Tobug int `json:"toBug,omitempty"`
	Childstories interface{} `json:"childStories,omitempty"`
	Linkstories interface{} `json:"linkStories,omitempty"`
	Duplicatestory int `json:"duplicateStory,omitempty"`
	Version int `json:"version,omitempty"`
	Urchanged string `json:"URChanged,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Spec string `json:"spec,omitempty"`
	Verify interface{} `json:"verify,omitempty"`
	Executions []interface{} `json:"executions,omitempty"`
	Tasks []interface{} `json:"tasks,omitempty"`
	Stages []interface{} `json:"stages,omitempty"`
	Children []interface{} `json:"children,omitempty"`
}

// GetExecutionsStorieResponse 获取执行需求列表响应
type GetExecutionsStorieResponse struct {
	Page int `json:"page,omitempty"` // 当前页面
	Total int `json:"total,omitempty"` // 需求总数
	Limit int `json:"limit,omitempty"` // 每页需求数
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
}

// GetStorieResponse 获取需求详情响应
type GetStorieResponse struct {
	ID int `json:"id,omitempty"`
	Parent int `json:"parent,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Plan interface{} `json:"plan,omitempty"`
	Source interface{} `json:"source,omitempty"`
	Sourcenote interface{} `json:"sourceNote,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Type string `json:"type,omitempty"`
	Category string `json:"category,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Stage string `json:"stage,omitempty"`
	Stagedby interface{} `json:"stagedBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate interface{} `json:"assignedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Tobug int `json:"toBug,omitempty"`
	Childstories interface{} `json:"childStories,omitempty"`
	Linkstories interface{} `json:"linkStories,omitempty"`
	Duplicatestory int `json:"duplicateStory,omitempty"`
	Version int `json:"version,omitempty"`
	Urchanged string `json:"URChanged,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Spec string `json:"spec,omitempty"`
	Verify interface{} `json:"verify,omitempty"`
	Executions []interface{} `json:"executions,omitempty"`
	Tasks []interface{} `json:"tasks,omitempty"`
	Stages []interface{} `json:"stages,omitempty"`
	Children []interface{} `json:"children,omitempty"`
}

// DeleteStoriesResponse 删除需求响应
type DeleteStoriesResponse struct {
	Message string `json:"message,omitempty"`
}

// UpdateStoriesRequest 修改需求其他字段请求
type UpdateStoriesRequest struct {
	Module int `json:"module,omitempty"` // 所属模块
	Source string `json:"source,omitempty"` // 来源
	Sourcenote string `json:"sourceNote,omitempty"` // 来源备注
	Pri int `json:"pri,omitempty"` // 优先级
	Category string `json:"category,omitempty"` // 类型(feature 功能 | interface 接口 | performance 性能 | safe 安全 | experience 体验 | improve 改进 | other 其他)
	Estimate float64 `json:"estimate,omitempty"` // 预计工时
	Keywords string `json:"keywords,omitempty"` // 关键词
}

// UpdateStoriesResponse 修改需求其他字段响应
type UpdateStoriesResponse struct {
	ID int `json:"id,omitempty"`
	Parent int `json:"parent,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Plan interface{} `json:"plan,omitempty"`
	Source interface{} `json:"source,omitempty"`
	Sourcenote interface{} `json:"sourceNote,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Type string `json:"type,omitempty"`
	Category string `json:"category,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Stage string `json:"stage,omitempty"`
	Stagedby interface{} `json:"stagedBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate interface{} `json:"assignedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Tobug int `json:"toBug,omitempty"`
	Childstories interface{} `json:"childStories,omitempty"`
	Linkstories interface{} `json:"linkStories,omitempty"`
	Duplicatestory int `json:"duplicateStory,omitempty"`
	Version int `json:"version,omitempty"`
	Urchanged string `json:"URChanged,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Spec string `json:"spec,omitempty"`
	Verify interface{} `json:"verify,omitempty"`
	Executions []interface{} `json:"executions,omitempty"`
	Tasks []interface{} `json:"tasks,omitempty"`
	Stages []interface{} `json:"stages,omitempty"`
	Children []interface{} `json:"children,omitempty"`
}

// CreateProjectsRequest 创建项目请求
type CreateProjectsRequest struct {
	Name string `json:"name,omitempty"` // 项目名称
	Begin string `json:"begin,omitempty"` // 计划开始日期
	End string `json:"end,omitempty"` // 计划结束日期
	Products []interface{} `json:"products,omitempty"` // 关联产品，比如 [1, 2]，不能为空。
	Code string `json:"code,omitempty"` // 项目编号
	Model string `json:"model,omitempty"` // 项目模型，默认为scrum
	Parent int `json:"parent,omitempty"` // 所属项目集，默认为0
}

// CreateProjectsResponse 创建项目响应
type CreateProjectsResponse struct {
	ID int `json:"id,omitempty"`
	Model string `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth interface{} `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan string `json:"realBegan,omitempty"`
	Realend string `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion interface{} `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

// ListProjectsResponse 获取项目列表响应
type ListProjectsResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Projects []Project `json:"projects,omitempty"`
}

// GetProjectResponse 获取项目详情响应
type GetProjectResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model string `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime string `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth string `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code interface{} `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan interface{} `json:"realBegan,omitempty"`
	Realend interface{} `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion string `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Casereview bool `json:"caseReview,omitempty"`
}

// UpdateProjectsRequest 修改项目请求
type UpdateProjectsRequest struct {
	Name string `json:"name,omitempty"` // 项目名称
	Code string `json:"code,omitempty"` // 项目代号
	Parent int `json:"parent,omitempty"` // 所属项目集
	PM int `json:"PM,omitempty"` // 项目负责人
	Budget int `json:"budget,omitempty"` // 项目预算金额
	Budgetunit string `json:"budgetUnit,omitempty"` // 预算币种(CNY | USD)
	Days int `json:"days,omitempty"` // 可用工作日
	Desc string `json:"desc,omitempty"` // 项目描述
	Acl string `json:"acl,omitempty"` // 访问控制(open 公开 | private 私有)
	Whitelist []interface{} `json:"whitelist,omitempty"` // 白名单
	Auth string `json:"auth,omitempty"` // 权限控制(extend 继承 | reset 重新定义)
}

// UpdateProjectsResponse 修改项目响应
type UpdateProjectsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model string `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget interface{} `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth string `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan string `json:"realBegan,omitempty"`
	Realend string `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion interface{} `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

// DeleteProjectsResponse 删除项目响应
type DeleteProjectsResponse struct {
	Message string `json:"message,omitempty"`
}

// GetProjectsBuildResponse 获取项目版本列表响应
type GetProjectsBuildResponse struct {
	Total int `json:"total,omitempty"`
	Builds []Build `json:"builds,omitempty"`
}

// GetExecutionsBuildResponse 获取执行版本列表响应
type GetExecutionsBuildResponse struct {
	Total int `json:"total,omitempty"`
	Builds []Build `json:"builds,omitempty"`
}

// UpdateBuildsResponse 修改版本响应
type UpdateBuildsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Execution int `json:"execution,omitempty"`
	Name string `json:"name,omitempty"`
	Scmpath interface{} `json:"scmPath,omitempty"`
	Filepath interface{} `json:"filePath,omitempty"`
	Date string `json:"date,omitempty"`
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs interface{} `json:"bugs,omitempty"`
	Builder string `json:"builder,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Productname string `json:"productName,omitempty"`
	Producttype string `json:"productType,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// CreateProjectsBuildsRequest 创建版本请求
type CreateProjectsBuildsRequest struct {
	Execution int `json:"execution,omitempty"` // 所属执行
	Product int `json:"product,omitempty"` // 所属产品
	Branch int `json:"branch,omitempty"` // 所属分支
	Name string `json:"name,omitempty"` // 版本名称
	Builder string `json:"builder,omitempty"` // 构建者
	Date string `json:"date,omitempty"` // 打包日期
	Scmpath string `json:"scmPath,omitempty"` // 源代码地址
	Filepath string `json:"filePath,omitempty"` // 下载地址
	Desc string `json:"desc,omitempty"` // 版本描述
}

// CreateProjectsBuildsResponse 创建版本响应
type CreateProjectsBuildsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Execution int `json:"execution,omitempty"`
	Name string `json:"name,omitempty"`
	Scmpath interface{} `json:"scmPath,omitempty"`
	Filepath interface{} `json:"filePath,omitempty"`
	Date string `json:"date,omitempty"`
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs interface{} `json:"bugs,omitempty"`
	Builder string `json:"builder,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Productname string `json:"productName,omitempty"`
	Producttype string `json:"productType,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// GetBuildResponse 获取版本详情响应
type GetBuildResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Execution int `json:"execution,omitempty"`
	Name string `json:"name,omitempty"`
	Scmpath interface{} `json:"scmPath,omitempty"`
	Filepath interface{} `json:"filePath,omitempty"`
	Date string `json:"date,omitempty"`
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs interface{} `json:"bugs,omitempty"`
	Builder string `json:"builder,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Productname string `json:"productName,omitempty"`
	Producttype string `json:"productType,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// DeleteBuildsResponse 删除版本响应
type DeleteBuildsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Execution int `json:"execution,omitempty"`
	Name string `json:"name,omitempty"`
	Scmpath interface{} `json:"scmPath,omitempty"`
	Filepath interface{} `json:"filePath,omitempty"`
	Date string `json:"date,omitempty"`
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs interface{} `json:"bugs,omitempty"`
	Builder string `json:"builder,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Productname string `json:"productName,omitempty"`
	Producttype string `json:"productType,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// GetProjectsExecutionResponse 获取项目的执行列表响应
type GetProjectsExecutionResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Executions []Execution `json:"executions,omitempty"`
}

// CreateProjectsExecutionsRequest 创建执行请求
type CreateProjectsExecutionsRequest struct {
	Project int `json:"project,omitempty"` // 所属项目
	Name string `json:"name,omitempty"` // 执行名称
	Code string `json:"code,omitempty"` // 执行代号
	Begin string `json:"begin,omitempty"` // 计划开始日期
	End string `json:"end,omitempty"` // 计划结束日期
	Days int `json:"days,omitempty"` // 可用工作日
	Lifetime string `json:"lifetime,omitempty"` // 类型(short 短期 | long 长期 | ops 运维)
	PO string `json:"PO,omitempty"` // 产品负责人
	PM string `json:"PM,omitempty"` // 迭代负责人
	QD string `json:"QD,omitempty"` // 测试负责人
	RD string `json:"RD,omitempty"` // 发布负责人
	Teammembers []interface{} `json:"teamMembers,omitempty"` // 团队成员 ["admin"]
	Desc string `json:"desc,omitempty"` // 迭代描述
	Acl string `json:"acl,omitempty"` // 访问控制(private 私有 | open 继承项目权限)
	Whitelist []interface{} `json:"whitelist,omitempty"` // 白名单
}

// CreateProjectsExecutionsResponse 创建执行响应
type CreateProjectsExecutionsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model interface{} `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth interface{} `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan string `json:"realBegan,omitempty"`
	Realend string `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion string `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Totalhours int `json:"totalHours,omitempty"`
	Totalestimate int `json:"totalEstimate,omitempty"`
	Totalconsumed int `json:"totalConsumed,omitempty"`
	Totalleft int `json:"totalLeft,omitempty"`
}

// UpdateExecutionsRequest 修改执行请求
type UpdateExecutionsRequest struct {
	Project int `json:"project,omitempty"` // 所属项目
	Name string `json:"name,omitempty"` // 执行名称
	Code string `json:"code,omitempty"` // 执行代号
	Begin string `json:"begin,omitempty"` // 计划开始日期
	End string `json:"end,omitempty"` // 计划结束日期
	Days int `json:"days,omitempty"` // 可用工作日
	Lifetime string `json:"lifetime,omitempty"` // 类型(short 短期 | long 长期 | ops 运维)
	PO string `json:"PO,omitempty"` // 产品负责人
	PM string `json:"PM,omitempty"` // 迭代负责人
	QD string `json:"QD,omitempty"` // 测试负责人
	RD string `json:"RD,omitempty"` // 发布负责人
	Teammembers []interface{} `json:"teamMembers,omitempty"` // 团队成员 ["admin"]
	Desc string `json:"desc,omitempty"` // 迭代描述
	Acl string `json:"acl,omitempty"` // 访问控制(private 私有 | open 继承项目权限)
	Whitelist []interface{} `json:"whitelist,omitempty"` // 白名单
}

// UpdateExecutionsResponse 修改执行响应
type UpdateExecutionsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model interface{} `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth interface{} `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan string `json:"realBegan,omitempty"`
	Realend string `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion string `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Totalhours int `json:"totalHours,omitempty"`
	Totalestimate int `json:"totalEstimate,omitempty"`
	Totalconsumed int `json:"totalConsumed,omitempty"`
	Totalleft int `json:"totalLeft,omitempty"`
}

// GetExecutionResponse 查看执行详情响应
type GetExecutionResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model interface{} `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime interface{} `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth interface{} `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan string `json:"realBegan,omitempty"`
	Realend string `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion string `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Totalhours int `json:"totalHours,omitempty"`
	Totalestimate int `json:"totalEstimate,omitempty"`
	Totalconsumed int `json:"totalConsumed,omitempty"`
	Totalleft int `json:"totalLeft,omitempty"`
}

// DeleteExecutionsResponse 删除执行响应
type DeleteExecutionsResponse struct {
	Message string `json:"message,omitempty"` // 删除结果
}

// GetExecutionsTaskResponse 获取执行任务列表响应
type GetExecutionsTaskResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Tasks []Task `json:"tasks,omitempty"`
}

// GetTaskResponse 获取任务详情响应
type GetTaskResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Parent int `json:"parent,omitempty"`
	Execution int `json:"execution,omitempty"`
	Module int `json:"module,omitempty"`
	Design int `json:"design,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Designversion int `json:"designVersion,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Consumed int `json:"consumed,omitempty"`
	Left int `json:"left,omitempty"`
	Deadline string `json:"deadline,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Eststarted string `json:"estStarted,omitempty"`
	Realstarted interface{} `json:"realStarted,omitempty"`
	Finishedby interface{} `json:"finishedBy,omitempty"` // 可能是多种类型
	Finisheddate interface{} `json:"finishedDate,omitempty"`
	Finishedlist interface{} `json:"finishedList,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Activateddate interface{} `json:"activatedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Storyid interface{} `json:"storyID,omitempty"`
	Storytitle interface{} `json:"storyTitle,omitempty"`
	Lateststoryversion interface{} `json:"latestStoryVersion,omitempty"` // 可能是多种类型
	Storystatus interface{} `json:"storyStatus,omitempty"`
	Assignedtorealname string `json:"assignedToRealName,omitempty"`
	Children []interface{} `json:"children,omitempty"`
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Files []interface{} `json:"files,omitempty"`
	Needconfirm bool `json:"needConfirm,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
	Storyspec interface{} `json:"storySpec,omitempty"`
	Storyverify interface{} `json:"storyVerify,omitempty"`
	Storyfiles interface{} `json:"storyFiles,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Moduletitle string `json:"moduleTitle,omitempty"`
	Actions []Action `json:"actions,omitempty"`
	Preandnext Preandnext `json:"preAndNext,omitempty"`
}

// CreateExecutionsTasksRequest 创建任务请求
type CreateExecutionsTasksRequest struct {
	Module int `json:"module,omitempty"` // 所属模块
	Story int `json:"story,omitempty"` // 关联需求
	Frombug int `json:"fromBug,omitempty"` // 来自于Bug
	Name string `json:"name,omitempty"` // 任务名称
	Type string `json:"type,omitempty"` // 任务类型(design 设计 | devel 开发 | request 需求 | test 测试 | study 研究 | discuss 讨论 | ui 界面 | affair 事务 | misc 其他)
	Assignedto []interface{} `json:"assignedTo,omitempty"` // 指派给
	Pri int `json:"pri,omitempty"` // 优先级
	Estimate float64 `json:"estimate,omitempty"` // 预计工时
	Eststarted string `json:"estStarted,omitempty"` // 预计开始日期
	Deadline string `json:"deadline,omitempty"` // 预计结束日期
	Openedby User `json:"openedBy,omitempty"` // 创建人
	Openeddate string `json:"openedDate,omitempty"` // 创建时间
}

// CreateExecutionsTasksResponse 创建任务响应
type CreateExecutionsTasksResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Parent int `json:"parent,omitempty"`
	Execution int `json:"execution,omitempty"`
	Module int `json:"module,omitempty"`
	Design int `json:"design,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Designversion int `json:"designVersion,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Consumed int `json:"consumed,omitempty"`
	Left int `json:"left,omitempty"`
	Deadline string `json:"deadline,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Eststarted string `json:"estStarted,omitempty"`
	Realstarted interface{} `json:"realStarted,omitempty"`
	Finishedby interface{} `json:"finishedBy,omitempty"` // 可能是多种类型
	Finisheddate interface{} `json:"finishedDate,omitempty"`
	Finishedlist interface{} `json:"finishedList,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Activateddate interface{} `json:"activatedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Storyid interface{} `json:"storyID,omitempty"`
	Storytitle interface{} `json:"storyTitle,omitempty"`
	Lateststoryversion interface{} `json:"latestStoryVersion,omitempty"` // 可能是多种类型
	Storystatus interface{} `json:"storyStatus,omitempty"`
	Assignedtorealname string `json:"assignedToRealName,omitempty"`
	Children []interface{} `json:"children,omitempty"`
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Files []interface{} `json:"files,omitempty"`
	Needconfirm bool `json:"needConfirm,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
}

// DeleteTasksResponse 删除任务响应
type DeleteTasksResponse struct {
	Message string `json:"message,omitempty"` // 结果信息
}

// UpdateTasksRequest 修改任务请求
type UpdateTasksRequest struct {
	Module int `json:"module,omitempty"` // 所属模块
	Story int `json:"story,omitempty"` // 关联需求
	Frombug int `json:"fromBug,omitempty"` // 来自于Bug
	Name string `json:"name,omitempty"` // 任务名称
	Type string `json:"type,omitempty"` // 任务类型(design 设计 | devel 开发 | request 需求 | test 测试 | study 研究 | discuss 讨论 | ui 界面 | affair 事务 | misc 其他)
	Assignedto []interface{} `json:"assignedTo,omitempty"` // 指派给，["admin"]
	Pri int `json:"pri,omitempty"` // 优先级
	Estimate float64 `json:"estimate,omitempty"` // 预计工时
	Eststarted string `json:"estStarted,omitempty"` // 预计开始日期
	Deadline string `json:"deadline,omitempty"` // 预计结束日期
}

// UpdateTasksResponse 修改任务响应
type UpdateTasksResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Parent int `json:"parent,omitempty"`
	Execution int `json:"execution,omitempty"`
	Module int `json:"module,omitempty"`
	Design int `json:"design,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Designversion int `json:"designVersion,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Consumed int `json:"consumed,omitempty"`
	Left int `json:"left,omitempty"`
	Deadline interface{} `json:"deadline,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Desc string `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Eststarted interface{} `json:"estStarted,omitempty"`
	Realstarted interface{} `json:"realStarted,omitempty"`
	Finishedby interface{} `json:"finishedBy,omitempty"` // 可能是多种类型
	Finisheddate interface{} `json:"finishedDate,omitempty"`
	Finishedlist interface{} `json:"finishedList,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Activateddate interface{} `json:"activatedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Storyid int `json:"storyID,omitempty"`
	Storytitle string `json:"storyTitle,omitempty"`
	Lateststoryversion interface{} `json:"latestStoryVersion,omitempty"` // 可能是多种类型
	Storystatus string `json:"storyStatus,omitempty"`
	Assignedtorealname string `json:"assignedToRealName,omitempty"`
	Children []interface{} `json:"children,omitempty"`
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Files []interface{} `json:"files,omitempty"`
	Cases Cases `json:"cases,omitempty"`
	Needconfirm bool `json:"needConfirm,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
}

// GetProductsBugResponse 获取产品Bug列表响应
type GetProductsBugResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Bugs []Bug `json:"bugs,omitempty"`
}

// CreateProductsBugsRequest 创建Bug请求
type CreateProductsBugsRequest struct {
	Branch int `json:"branch,omitempty"` // 所属分支
	Module int `json:"module,omitempty"` // 所属模块
	Execution int `json:"execution,omitempty"` // 所属执行
	Title string `json:"title,omitempty"` // Bug标题
	Keywords string `json:"keywords,omitempty"` // 关键词
	Severity int `json:"severity,omitempty"` // 严重程度
	Pri int `json:"pri,omitempty"` // 优先级
	Type string `json:"type,omitempty"` // Bug类型(codeerror 代码错误 | config 配置相关 | install 安装部署 | security 安全相关 | performance 性能问题 | standard 标准规范 | automation |测试脚本 | designdefect 设计缺陷 | others 其他)
	Os string `json:"os,omitempty"` // 操作系统
	Browser string `json:"browser,omitempty"` // 浏览器
	Steps string `json:"steps,omitempty"` // 重现步骤
	Task int `json:"task,omitempty"` // 相关任务
	Story int `json:"story,omitempty"` // 相关需求
	Deadline string `json:"deadline,omitempty"` // 截止日期
	Openedbuild []interface{} `json:"openedBuild,omitempty"` // 影响版本
}

// CreateProductsBugsResponse 创建Bug响应
type CreateProductsBugsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Execution int `json:"execution,omitempty"`
	Plan int `json:"plan,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Task int `json:"task,omitempty"`
	Totask int `json:"toTask,omitempty"`
	Tostory int `json:"toStory,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Severity int `json:"severity,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Os interface{} `json:"os,omitempty"`
	Browser interface{} `json:"browser,omitempty"`
	Hardware interface{} `json:"hardware,omitempty"`
	Found interface{} `json:"found,omitempty"`
	Steps string `json:"steps,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Confirmed int `json:"confirmed,omitempty"`
	Activatedcount int `json:"activatedCount,omitempty"`
	Activateddate string `json:"activatedDate,omitempty"`
	Feedbackby interface{} `json:"feedbackBy,omitempty"`
	Notifyemail interface{} `json:"notifyEmail,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedbuild interface{} `json:"openedBuild,omitempty"` // 可能是多种类型
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Deadline interface{} `json:"deadline,omitempty"`
	Resolvedby interface{} `json:"resolvedBy,omitempty"`
	Resolution interface{} `json:"resolution,omitempty"`
	Resolvedbuild interface{} `json:"resolvedBuild,omitempty"` // 可能是多种类型
	Resolveddate interface{} `json:"resolvedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"`
	Duplicatebug int `json:"duplicateBug,omitempty"`
	Linkbug interface{} `json:"linkBug,omitempty"`
	Case int `json:"case,omitempty"`
	Caseversion int `json:"caseVersion,omitempty"`
	Result int `json:"result,omitempty"`
	Repo int `json:"repo,omitempty"`
	Entry interface{} `json:"entry,omitempty"`
	Lines interface{} `json:"lines,omitempty"`
	V1 interface{} `json:"v1,omitempty"`
	V2 interface{} `json:"v2,omitempty"`
	Repotype interface{} `json:"repoType,omitempty"`
	Testtask int `json:"testtask,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Storytitle string `json:"storyTitle,omitempty"`
	Storystatus string `json:"storyStatus,omitempty"`
	Lateststoryversion interface{} `json:"latestStoryVersion,omitempty"` // 可能是多种类型
	Taskname interface{} `json:"taskName,omitempty"`
	Planname interface{} `json:"planName,omitempty"`
	Projectname string `json:"projectName,omitempty"`
	Tocases []interface{} `json:"toCases,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// UpdateBugsRequest 修改Bug请求
type UpdateBugsRequest struct {
	Branch int `json:"branch,omitempty"` // 所属分支
	Module int `json:"module,omitempty"` // 所属模块
	Execution int `json:"execution,omitempty"` // 所属执行
	Title string `json:"title,omitempty"` // Bug标题
	Keywords string `json:"keywords,omitempty"` // 关键词
	Severity int `json:"severity,omitempty"` // 严重程度
	Pri int `json:"pri,omitempty"` // 优先级
	Type string `json:"type,omitempty"` // Bug类型(codeerror 代码错误 | config 配置相关 | install 安装部署 | security 安全相关 | performance 性能问题 | standard 标准规范 | automation |测试脚本 | designdefect 设计缺陷 | others 其他)
	Os string `json:"os,omitempty"` // 操作系统
	Browser string `json:"browser,omitempty"` // 浏览器
	Steps string `json:"steps,omitempty"` // 重现步骤
	Task int `json:"task,omitempty"` // 相关任务
	Story int `json:"story,omitempty"` // 相关需求
	Deadline string `json:"deadline,omitempty"` // 截止日期
	Openedbuild []interface{} `json:"openedBuild,omitempty"` // 影响版本
}

// UpdateBugsResponse 修改Bug响应
type UpdateBugsResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Execution int `json:"execution,omitempty"`
	Plan int `json:"plan,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Task int `json:"task,omitempty"`
	Totask int `json:"toTask,omitempty"`
	Tostory int `json:"toStory,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Severity int `json:"severity,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Os interface{} `json:"os,omitempty"`
	Browser interface{} `json:"browser,omitempty"`
	Hardware interface{} `json:"hardware,omitempty"`
	Found interface{} `json:"found,omitempty"`
	Steps string `json:"steps,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Confirmed int `json:"confirmed,omitempty"`
	Activatedcount int `json:"activatedCount,omitempty"`
	Activateddate string `json:"activatedDate,omitempty"`
	Feedbackby interface{} `json:"feedbackBy,omitempty"`
	Notifyemail interface{} `json:"notifyEmail,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedbuild interface{} `json:"openedBuild,omitempty"` // 可能是多种类型
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Deadline interface{} `json:"deadline,omitempty"`
	Resolvedby interface{} `json:"resolvedBy,omitempty"`
	Resolution interface{} `json:"resolution,omitempty"`
	Resolvedbuild interface{} `json:"resolvedBuild,omitempty"` // 可能是多种类型
	Resolveddate interface{} `json:"resolvedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"`
	Duplicatebug int `json:"duplicateBug,omitempty"`
	Linkbug interface{} `json:"linkBug,omitempty"`
	Case int `json:"case,omitempty"`
	Caseversion int `json:"caseVersion,omitempty"`
	Result int `json:"result,omitempty"`
	Repo int `json:"repo,omitempty"`
	Entry interface{} `json:"entry,omitempty"`
	Lines interface{} `json:"lines,omitempty"`
	V1 interface{} `json:"v1,omitempty"`
	V2 interface{} `json:"v2,omitempty"`
	Repotype interface{} `json:"repoType,omitempty"`
	Testtask int `json:"testtask,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Storytitle string `json:"storyTitle,omitempty"`
	Storystatus string `json:"storyStatus,omitempty"`
	Lateststoryversion interface{} `json:"latestStoryVersion,omitempty"` // 可能是多种类型
	Taskname interface{} `json:"taskName,omitempty"`
	Planname interface{} `json:"planName,omitempty"`
	Projectname string `json:"projectName,omitempty"`
	Tocases []interface{} `json:"toCases,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// GetBugResponse 获取Bug详情响应
type GetBugResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Execution int `json:"execution,omitempty"`
	Plan int `json:"plan,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Task int `json:"task,omitempty"`
	Totask int `json:"toTask,omitempty"`
	Tostory int `json:"toStory,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Severity int `json:"severity,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Os interface{} `json:"os,omitempty"`
	Browser interface{} `json:"browser,omitempty"`
	Hardware interface{} `json:"hardware,omitempty"`
	Found interface{} `json:"found,omitempty"`
	Steps string `json:"steps,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Confirmed int `json:"confirmed,omitempty"`
	Activatedcount int `json:"activatedCount,omitempty"`
	Activateddate string `json:"activatedDate,omitempty"`
	Feedbackby interface{} `json:"feedbackBy,omitempty"`
	Notifyemail interface{} `json:"notifyEmail,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedbuild interface{} `json:"openedBuild,omitempty"` // 可能是多种类型
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Deadline interface{} `json:"deadline,omitempty"`
	Resolvedby interface{} `json:"resolvedBy,omitempty"`
	Resolution interface{} `json:"resolution,omitempty"`
	Resolvedbuild interface{} `json:"resolvedBuild,omitempty"` // 可能是多种类型
	Resolveddate interface{} `json:"resolvedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"`
	Duplicatebug int `json:"duplicateBug,omitempty"`
	Linkbug interface{} `json:"linkBug,omitempty"`
	Case int `json:"case,omitempty"`
	Caseversion int `json:"caseVersion,omitempty"`
	Result int `json:"result,omitempty"`
	Repo int `json:"repo,omitempty"`
	Entry interface{} `json:"entry,omitempty"`
	Lines interface{} `json:"lines,omitempty"`
	V1 interface{} `json:"v1,omitempty"`
	V2 interface{} `json:"v2,omitempty"`
	Repotype interface{} `json:"repoType,omitempty"`
	Testtask int `json:"testtask,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Storytitle string `json:"storyTitle,omitempty"`
	Storystatus string `json:"storyStatus,omitempty"`
	Lateststoryversion interface{} `json:"latestStoryVersion,omitempty"` // 可能是多种类型
	Taskname interface{} `json:"taskName,omitempty"`
	Planname interface{} `json:"planName,omitempty"`
	Projectname string `json:"projectName,omitempty"`
	Tocases []interface{} `json:"toCases,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// DeleteBugsResponse 删除Bug响应
type DeleteBugsResponse struct {
	Message string `json:"message,omitempty"`
}

// GetProductsTestcaseResponse 获取产品用例列表响应
type GetProductsTestcaseResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Testcases []Testcase `json:"testcases,omitempty"`
}

// CreateProductsTestcasesRequest 创建用例请求
type CreateProductsTestcasesRequest struct {
	Branch int `json:"branch,omitempty"` // 所属分支
	Module int `json:"module,omitempty"` // 所属模块
	Story int `json:"story,omitempty"` // 所属需求
	Title string `json:"title,omitempty"` // 用例标题
	Type string `json:"type,omitempty"` // 用例类型(feature 功能测试 | performance 性能测试 | config 配置相关 | install 安装部署 | security 安全相关 | interface 接口测试 | unit 单元测试 | other 其他)
	Stage string `json:"stage,omitempty"` // 适用阶段(unittest 单元测试阶段 | feature 功能测试阶段 | intergrate 集成测试阶段 | system 系统测试阶段 | smoke 冒烟测试阶段 | bvt 版本验证阶段)
	Precondition string `json:"precondition,omitempty"` // 前置条件
	Pri int `json:"pri,omitempty"` // 优先级
	Steps []interface{} `json:"steps,omitempty"` // 用例步骤
	Keywords string `json:"keywords,omitempty"` // 关键词
}

// CreateProductsTestcasesResponse 创建用例响应
type CreateProductsTestcasesResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Execution int `json:"execution,omitempty"`
	Branch int `json:"branch,omitempty"`
	Lib int `json:"lib,omitempty"`
	Module int `json:"module,omitempty"`
	Path int `json:"path,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Title string `json:"title,omitempty"`
	Precondition interface{} `json:"precondition,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Auto string `json:"auto,omitempty"`
	Frame interface{} `json:"frame,omitempty"`
	Stage interface{} `json:"stage,omitempty"`
	Howrun interface{} `json:"howRun,omitempty"`
	Scriptedby interface{} `json:"scriptedBy,omitempty"`
	Scripteddate interface{} `json:"scriptedDate,omitempty"`
	Scriptstatus interface{} `json:"scriptStatus,omitempty"`
	Scriptlocation interface{} `json:"scriptLocation,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Frequency string `json:"frequency,omitempty"`
	Order int `json:"order,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Version int `json:"version,omitempty"`
	Linkcase interface{} `json:"linkCase,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Fromcaseid int `json:"fromCaseID,omitempty"`
	Fromcaseversion int `json:"fromCaseVersion,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Lastrunner interface{} `json:"lastRunner,omitempty"`
	Lastrundate interface{} `json:"lastRunDate,omitempty"`
	Lastrunresult interface{} `json:"lastRunResult,omitempty"`
	Tobugs []interface{} `json:"toBugs,omitempty"`
	Steps []Step `json:"steps,omitempty"`
	Files []interface{} `json:"files,omitempty"`
	Currentversion int `json:"currentVersion,omitempty"`
}

// GetTestcaseResponse 获取用例详情响应
type GetTestcaseResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Execution int `json:"execution,omitempty"`
	Branch int `json:"branch,omitempty"`
	Lib int `json:"lib,omitempty"`
	Module int `json:"module,omitempty"`
	Path int `json:"path,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Title string `json:"title,omitempty"`
	Precondition interface{} `json:"precondition,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Auto string `json:"auto,omitempty"`
	Frame interface{} `json:"frame,omitempty"`
	Stage interface{} `json:"stage,omitempty"`
	Howrun interface{} `json:"howRun,omitempty"`
	Scriptedby interface{} `json:"scriptedBy,omitempty"`
	Scripteddate interface{} `json:"scriptedDate,omitempty"`
	Scriptstatus interface{} `json:"scriptStatus,omitempty"`
	Scriptlocation interface{} `json:"scriptLocation,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Frequency string `json:"frequency,omitempty"`
	Order int `json:"order,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Version int `json:"version,omitempty"`
	Linkcase interface{} `json:"linkCase,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Fromcaseid int `json:"fromCaseID,omitempty"`
	Fromcaseversion int `json:"fromCaseVersion,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Lastrunner interface{} `json:"lastRunner,omitempty"`
	Lastrundate interface{} `json:"lastRunDate,omitempty"`
	Lastrunresult interface{} `json:"lastRunResult,omitempty"`
	Tobugs []interface{} `json:"toBugs,omitempty"`
	Steps []Step `json:"steps,omitempty"`
	Files []interface{} `json:"files,omitempty"`
	Currentversion int `json:"currentVersion,omitempty"`
	Casefails int `json:"caseFails,omitempty"`
}

// UpdateTestcasesRequest 修改用例请求
type UpdateTestcasesRequest struct {
	Branch int `json:"branch,omitempty"` // 所属分支
	Module int `json:"module,omitempty"` // 所属模块
	Story int `json:"story,omitempty"` // 所属需求
	Title string `json:"title,omitempty"` // 用例标题
	Type string `json:"type,omitempty"` // 用例类型(feature 功能测试 | performance 性能测试 | config 配置相关 | install 安装部署 | security 安全相关 | interface 接口测试 | unit 单元测试 | other 其他)
	Stage string `json:"stage,omitempty"` // 适用阶段(unittest 单元测试阶段 | feature 功能测试阶段 | intergrate 集成测试阶段 | system 系统测试阶段 | smoke 冒烟测试阶段 | bvt 版本验证阶段)
	Precondition string `json:"precondition,omitempty"` // 前置条件
	Pri int `json:"pri,omitempty"` // 优先级
	Steps []interface{} `json:"steps,omitempty"` // 用例步骤
	Keywords string `json:"keywords,omitempty"` // 关键词
}

// UpdateTestcasesResponse 修改用例响应
type UpdateTestcasesResponse struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Execution int `json:"execution,omitempty"`
	Branch int `json:"branch,omitempty"`
	Lib int `json:"lib,omitempty"`
	Module int `json:"module,omitempty"`
	Path int `json:"path,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Title string `json:"title,omitempty"`
	Precondition interface{} `json:"precondition,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Auto string `json:"auto,omitempty"`
	Frame interface{} `json:"frame,omitempty"`
	Stage interface{} `json:"stage,omitempty"`
	Howrun interface{} `json:"howRun,omitempty"`
	Scriptedby interface{} `json:"scriptedBy,omitempty"`
	Scripteddate interface{} `json:"scriptedDate,omitempty"`
	Scriptstatus interface{} `json:"scriptStatus,omitempty"`
	Scriptlocation interface{} `json:"scriptLocation,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Frequency string `json:"frequency,omitempty"`
	Order int `json:"order,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Version int `json:"version,omitempty"`
	Linkcase interface{} `json:"linkCase,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Fromcaseid int `json:"fromCaseID,omitempty"`
	Fromcaseversion int `json:"fromCaseVersion,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Lastrunner interface{} `json:"lastRunner,omitempty"`
	Lastrundate interface{} `json:"lastRunDate,omitempty"`
	Lastrunresult interface{} `json:"lastRunResult,omitempty"`
	Tobugs []interface{} `json:"toBugs,omitempty"`
	Steps []Step `json:"steps,omitempty"`
	Files []interface{} `json:"files,omitempty"`
	Currentversion int `json:"currentVersion,omitempty"`
	Casefails int `json:"caseFails,omitempty"`
}

// DeleteTestcasesResponse 删除用例响应
type DeleteTestcasesResponse struct {
	Message string `json:"message,omitempty"`
}

// ListTesttasksResponse 获取测试单列表响应
type ListTesttasksResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Testtasks []Testtask `json:"testtasks,omitempty"`
}

// GetProjectsTesttaskResponse 获取项目的测试单响应
type GetProjectsTesttaskResponse struct {
	Page int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Limit int `json:"limit,omitempty"`
	Testtasks []Testtask `json:"testtasks,omitempty"`
}

// ListFeedbacksResponse 获取反馈列表响应
type ListFeedbacksResponse struct {
	Page int `json:"page,omitempty"` // 页数
	Total int `json:"total,omitempty"` // 反馈总数
	Limit int `json:"limit,omitempty"` // 每页反馈数
	Feedbacks []interface{} `json:"feedbacks,omitempty"` // 反馈列表
}

// GetFeedbackResponse 获取反馈详情响应
type GetFeedbackResponse struct {
	ID int `json:"id,omitempty"` // 反馈id
	Product int `json:"product,omitempty"` // 所属产品
	Module int `json:"module,omitempty"` // 所属分类
	Title string `json:"title,omitempty"` // 标题
	Type string `json:"type,omitempty"` // 类型(story 需求 | task 任务 | bug Bug | todo 代办 | advice 建议) 全新项目集模式还有（issue 问题 | risk 风险 | opportunity 机会）
	Solution string `json:"solution,omitempty"` // 处理结果（unclosed 未关闭 | all 全部 | public公开 | tostory 转任务 | totask 转任务 | tobug 转Bug | totodo 转代办 | review 待评审 | assigntome 指派给我）
	Desc string `json:"desc,omitempty"` // 描述
	Status string `json:"status,omitempty"` // 状态(wait 待处理 | commenting 处理中 | replied 已处理 | closed 已关闭)
	Substatus string `json:"subStatus,omitempty"` // 子状态
	Public int `json:"public,omitempty"` // 公开
	Notify int `json:"notify,omitempty"` // 通知
	Notifyemail string `json:"notifyEmail,omitempty"` // 通知邮箱
	Likes string `json:"likes,omitempty"` // 点赞人
	Result int `json:"result,omitempty"` // 转化结果
	Faq int `json:"faq,omitempty"` // FAQ
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"` // 创建时间
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate string `json:"reviewedDate,omitempty"` // 评审时间
	Processedby string `json:"processedBy,omitempty"` // 由谁处理
	Processeddate string `json:"processedDate,omitempty"` // 处理时间
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"` // 关闭时间
	Closedreason string `json:"closedReason,omitempty"` // 关闭原因
	Editedby string `json:"editedBy,omitempty"` // 最后处理人
	Editeddate string `json:"editedDate,omitempty"` // 最后修改时间
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"` // 指派时间
	Feedbackby string `json:"feedbackBy,omitempty"` // 反馈者
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Likescount int `json:"likesCount,omitempty"` // 点赞总数
	Productname string `json:"productName,omitempty"` // 产品名称
}

// UpdateFeedbacksRequest 修改反馈请求
type UpdateFeedbacksRequest struct {
	Product int `json:"product,omitempty"` // 所属产品
	Module int `json:"module,omitempty"` // 所属分类
	Title string `json:"title,omitempty"` // 标题
	Type string `json:"type,omitempty"` // 类型(story 需求 | task 任务 | bug Bug | todo 代办 | advice 建议) 全新项目集模式还有（issue 问题 | risk 风险 | opportunity 机会）
	Desc string `json:"desc,omitempty"` // 描述
	Public int `json:"public,omitempty"` // 公开
	Notify int `json:"notify,omitempty"` // 通知
	Notifyemail string `json:"notifyEmail,omitempty"` // 通知邮箱
	Feedbackby string `json:"feedbackBy,omitempty"` // 反馈者
}

// UpdateFeedbacksResponse 修改反馈响应
type UpdateFeedbacksResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Module int `json:"module,omitempty"`
	Title string `json:"title,omitempty"`
	Type interface{} `json:"type,omitempty"`
	Solution interface{} `json:"solution,omitempty"`
	Desc string `json:"desc,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Public string `json:"public,omitempty"`
	Notify string `json:"notify,omitempty"`
	Notifyemail interface{} `json:"notifyEmail,omitempty"`
	Likes interface{} `json:"likes,omitempty"`
	Result int `json:"result,omitempty"`
	Faq int `json:"faq,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Processedby interface{} `json:"processedBy,omitempty"`
	Processeddate interface{} `json:"processedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Editedby Editedby `json:"editedBy,omitempty"`
	Editeddate string `json:"editedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Feedbackby interface{} `json:"feedbackBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Likescount int `json:"likesCount,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// DeleteFeedbacksResponse 删除反馈响应
type DeleteFeedbacksResponse struct {
	Message string `json:"message,omitempty"`
}

// CreateFeedbacksAssignRequest 指派反馈请求
type CreateFeedbacksAssignRequest struct {
	Assignedto string `json:"assignedTo,omitempty"` // 指派给，填写用户的account字段
	Comment string `json:"comment,omitempty"` // 备注
	Mailto string `json:"mailto,omitempty"` // 抄送给，填写用户的account字段并用“,”分开
}

// CreateFeedbacksAssignResponse 指派反馈响应
type CreateFeedbacksAssignResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Module int `json:"module,omitempty"`
	Title string `json:"title,omitempty"`
	Type interface{} `json:"type,omitempty"`
	Solution interface{} `json:"solution,omitempty"`
	Desc string `json:"desc,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Public string `json:"public,omitempty"`
	Notify string `json:"notify,omitempty"`
	Notifyemail interface{} `json:"notifyEmail,omitempty"`
	Likes interface{} `json:"likes,omitempty"`
	Result int `json:"result,omitempty"`
	Faq int `json:"faq,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate string `json:"reviewedDate,omitempty"`
	Processedby interface{} `json:"processedBy,omitempty"`
	Processeddate string `json:"processedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Editedby string `json:"editedBy,omitempty"`
	Editeddate string `json:"editedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Feedbackby interface{} `json:"feedbackBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Likescount int `json:"likesCount,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// CreateFeedbacksCloseRequest 关闭反馈请求
type CreateFeedbacksCloseRequest struct {
	Closedreason string `json:"closedReason,omitempty"` // 关闭原因（commented 已处理 | repeat 重复 | refuse 不予采纳）
	Comment string `json:"comment,omitempty"` // 备注
}

// CreateFeedbacksCloseResponse 关闭反馈响应
type CreateFeedbacksCloseResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Module int `json:"module,omitempty"`
	Title string `json:"title,omitempty"`
	Type interface{} `json:"type,omitempty"`
	Solution interface{} `json:"solution,omitempty"`
	Desc string `json:"desc,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Public string `json:"public,omitempty"`
	Notify string `json:"notify,omitempty"`
	Notifyemail interface{} `json:"notifyEmail,omitempty"`
	Likes interface{} `json:"likes,omitempty"`
	Result int `json:"result,omitempty"`
	Faq int `json:"faq,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate string `json:"reviewedDate,omitempty"`
	Processedby interface{} `json:"processedBy,omitempty"`
	Processeddate string `json:"processedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"`
	Closedreason string `json:"closedReason,omitempty"`
	Editedby string `json:"editedBy,omitempty"`
	Editeddate string `json:"editedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Feedbackby interface{} `json:"feedbackBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Likescount int `json:"likesCount,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// CreateFeedbacksRequest 创建反馈请求
type CreateFeedbacksRequest struct {
	Product int `json:"product,omitempty"` // 所属产品
	Module int `json:"module,omitempty"` // 所属分类
	Title string `json:"title,omitempty"` // 标题
	Type string `json:"type,omitempty"` // 类型(story 需求 | task 任务 | bug Bug | todo 代办 | advice 建议) 全新项目集模式还有（issue 问题 | risk 风险 | opportunity 机会）
	Desc string `json:"desc,omitempty"` // 描述
	Public int `json:"public,omitempty"` // 公开
	Notify int `json:"notify,omitempty"` // 通知
	Notifyemail string `json:"notifyEmail,omitempty"` // 通知邮箱
	Feedbackby string `json:"feedbackBy,omitempty"` // 反馈者
}

// CreateFeedbacksResponse 创建反馈响应
type CreateFeedbacksResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Module int `json:"module,omitempty"`
	Title string `json:"title,omitempty"`
	Type interface{} `json:"type,omitempty"`
	Solution interface{} `json:"solution,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Public string `json:"public,omitempty"`
	Notify string `json:"notify,omitempty"`
	Notifyemail interface{} `json:"notifyEmail,omitempty"`
	Likes interface{} `json:"likes,omitempty"`
	Result int `json:"result,omitempty"`
	Faq int `json:"faq,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Processedby interface{} `json:"processedBy,omitempty"`
	Processeddate interface{} `json:"processedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Editedby Editedby `json:"editedBy,omitempty"`
	Editeddate string `json:"editedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Feedbackby interface{} `json:"feedbackBy,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Likescount int `json:"likesCount,omitempty"`
	Files []interface{} `json:"files,omitempty"`
}

// ListTicketsResponse 获取工单列表响应
type ListTicketsResponse struct {
	Page int `json:"page,omitempty"` // 页数
	Total int `json:"total,omitempty"` // 工单总数
	Limit int `json:"limit,omitempty"` // 每页工单数
	Tickets []interface{} `json:"tickets,omitempty"` // 工单列表
}

// GetTicketResponse 获取工单详情响应
type GetTicketResponse struct {
	ID int `json:"id,omitempty"` // 工单ID
	Product int `json:"product,omitempty"` // 工单所属产品
	Module int `json:"module,omitempty"` // 工单所属模块
	Title string `json:"title,omitempty"` // 工单名称
	Type string `json:"type,omitempty"` // 工单类型(code 程序报错 | data 数据错误 | stuck 流程卡断 | security 安全问题 | affair 事务)
	Desc string `json:"desc,omitempty"` // 工单描述
	Openedbuild interface{} `json:"openedBuild,omitempty"` // 可能是多种类型
	Feedback string `json:"feedback,omitempty"` // 相关反馈
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"` // 指派日期
	Realstarted string `json:"realStarted,omitempty"` // 实际开始
	Startedby string `json:"startedBy,omitempty"` // 由谁开始
	Starteddate string `json:"startedDate,omitempty"` // 开始日期
	Deadline string `json:"deadline,omitempty"` // 截止日期
	Pri int `json:"pri,omitempty"` // 优先级
	Estimate interface{} `json:"estimate,omitempty"` // 预计
	Left interface{} `json:"left,omitempty"` // 剩余
	Status string `json:"status,omitempty"` // 状态
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"` // 创建日期
	Activatedcount int `json:"activatedCount,omitempty"` // 激活次数
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"` // 关闭日期
	Closedreason string `json:"closedReason,omitempty"` // 关闭原因
	Finishedby interface{} `json:"finishedBy,omitempty"` // 可能是多种类型
	Finisheddate string `json:"finishedDate,omitempty"` // 完成日期
	Resolvedby string `json:"resolvedBy,omitempty"` // 由谁解决
	Resolveddate string `json:"resolvedDate,omitempty"` // 解决日期
	Resolution string `json:"resolution,omitempty"` // 解决方案
	Editedby string `json:"editedBy,omitempty"` // 由谁编辑
	Editeddate string `json:"editedDate,omitempty"` // 编辑日期
	Keywords string `json:"keywords,omitempty"` // 关键词
	Repeatticket int `json:"repeatTicket,omitempty"` // 重复工单
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Consumed interface{} `json:"consumed,omitempty"` // 实际消耗
}

// UpdateTicketsRequest 修改工单请求
type UpdateTicketsRequest struct {
	Product int `json:"product,omitempty"` // 所属产品ID
	Module int `json:"module,omitempty"` // 所属模块ID
	Title string `json:"title,omitempty"` // 工单名称
	Type string `json:"type,omitempty"` // 工单类型(code 程序报错 | data 数据错误 | stuck 流程卡断 | security 安全问题 | affair 事务)
	Desc string `json:"desc,omitempty"` // 工单描述
}

// UpdateTicketsResponse 修改工单响应
type UpdateTicketsResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Module int `json:"module,omitempty"`
	Title string `json:"title,omitempty"`
	Type interface{} `json:"type,omitempty"`
	Desc string `json:"desc,omitempty"`
	Openedbuild interface{} `json:"openedBuild,omitempty"` // 可能是多种类型
	Feedback int `json:"feedback,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate interface{} `json:"assignedDate,omitempty"`
	Realstarted string `json:"realStarted,omitempty"`
	Startedby interface{} `json:"startedBy,omitempty"`
	Starteddate interface{} `json:"startedDate,omitempty"`
	Deadline interface{} `json:"deadline,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Left int `json:"left,omitempty"`
	Status string `json:"status,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Activatedcount int `json:"activatedCount,omitempty"`
	Activatedby interface{} `json:"activatedBy,omitempty"`
	Activateddate interface{} `json:"activatedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Finishedby interface{} `json:"finishedBy,omitempty"` // 可能是多种类型
	Finisheddate interface{} `json:"finishedDate,omitempty"`
	Resolvedby interface{} `json:"resolvedBy,omitempty"`
	Resolveddate interface{} `json:"resolvedDate,omitempty"`
	Resolution interface{} `json:"resolution,omitempty"`
	Editedby Editedby `json:"editedBy,omitempty"`
	Editeddate string `json:"editedDate,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Repeatticket int `json:"repeatTicket,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Consumed int `json:"consumed,omitempty"`
	Sgm interface{} `json:"sgm,omitempty"`
	Sgma interface{} `json:"sgmA,omitempty"`
	Createfiles []interface{} `json:"createFiles,omitempty"`
	Finishfiles []interface{} `json:"finishFiles,omitempty"`
}

// CreateTicketsRequest 创建工单请求
type CreateTicketsRequest struct {
	Product int `json:"product,omitempty"` // 所属产品ID
	Module int `json:"module,omitempty"` // 所属模块ID
	Title string `json:"title,omitempty"` // 工单名称
	Type string `json:"type,omitempty"` // 工单类型
}

// CreateTicketsResponse 创建工单响应
type CreateTicketsResponse struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Module int `json:"module,omitempty"`
	Title string `json:"title,omitempty"`
	Type interface{} `json:"type,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Openedbuild interface{} `json:"openedBuild,omitempty"` // 可能是多种类型
	Feedback int `json:"feedback,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate interface{} `json:"assignedDate,omitempty"`
	Realstarted string `json:"realStarted,omitempty"`
	Startedby interface{} `json:"startedBy,omitempty"`
	Starteddate interface{} `json:"startedDate,omitempty"`
	Deadline interface{} `json:"deadline,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Left int `json:"left,omitempty"`
	Status string `json:"status,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Activatedcount int `json:"activatedCount,omitempty"`
	Activatedby interface{} `json:"activatedBy,omitempty"`
	Activateddate interface{} `json:"activatedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Finishedby interface{} `json:"finishedBy,omitempty"` // 可能是多种类型
	Finisheddate interface{} `json:"finishedDate,omitempty"`
	Resolvedby interface{} `json:"resolvedBy,omitempty"`
	Resolveddate interface{} `json:"resolvedDate,omitempty"`
	Resolution interface{} `json:"resolution,omitempty"`
	Editedby interface{} `json:"editedBy,omitempty"`
	Editeddate interface{} `json:"editedDate,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Repeatticket int `json:"repeatTicket,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Consumed int `json:"consumed,omitempty"`
	Createfiles []interface{} `json:"createFiles,omitempty"`
	Finishfiles []interface{} `json:"finishFiles,omitempty"`
}

// DeleteTicketsResponse 删除工单响应
type DeleteTicketsResponse struct {
	Message string `json:"message,omitempty"`
}

type Role struct {
	Code interface{} `json:"code,omitempty"`
	Name interface{} `json:"name,omitempty"`
}

type Profile struct {
	ID int `json:"id,omitempty"`
	Company int `json:"company,omitempty"`
	Type string `json:"type,omitempty"`
	Dept int `json:"dept,omitempty"`
	Account string `json:"account,omitempty"`
	Role Role `json:"role,omitempty"`
	Realname string `json:"realname,omitempty"`
	Nickname interface{} `json:"nickname,omitempty"`
	Commiter interface{} `json:"commiter,omitempty"`
	Avatar interface{} `json:"avatar,omitempty"`
	Birthday interface{} `json:"birthday,omitempty"`
	Gender string `json:"gender,omitempty"`
	Email interface{} `json:"email,omitempty"`
	Skype interface{} `json:"skype,omitempty"`
	Qq interface{} `json:"qq,omitempty"`
	Mobile interface{} `json:"mobile,omitempty"`
	Phone interface{} `json:"phone,omitempty"`
	Weixin interface{} `json:"weixin,omitempty"`
	Dingding interface{} `json:"dingding,omitempty"`
	Slack interface{} `json:"slack,omitempty"`
	Whatsapp interface{} `json:"whatsapp,omitempty"`
	Address interface{} `json:"address,omitempty"`
	Zipcode interface{} `json:"zipcode,omitempty"`
	Nature interface{} `json:"nature,omitempty"`
	Analysis interface{} `json:"analysis,omitempty"`
	Strategy interface{} `json:"strategy,omitempty"`
	Join interface{} `json:"join,omitempty"`
	Visits int `json:"visits,omitempty"`
	Ip string `json:"ip,omitempty"`
	Last string `json:"last,omitempty"`
	Fails int `json:"fails,omitempty"`
	Locked interface{} `json:"locked,omitempty"`
	Ranzhi interface{} `json:"ranzhi,omitempty"`
	Score int `json:"score,omitempty"`
	Scorelevel int `json:"scoreLevel,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Admin bool `json:"admin,omitempty"`
}

type Program struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Model interface{} `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Lifetime string `json:"lifetime,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Attribute interface{} `json:"attribute,omitempty"`
	Percent int `json:"percent,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Output interface{} `json:"output,omitempty"`
	Auth interface{} `json:"auth,omitempty"`
	Parent int `json:"parent,omitempty"`
	Path string `json:"path,omitempty"`
	Grade int `json:"grade,omitempty"`
	Name string `json:"name,omitempty"`
	Code interface{} `json:"code,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realbegan string `json:"realBegan,omitempty"`
	Realend string `json:"realEnd,omitempty"`
	Days int `json:"days,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Pri string `json:"pri,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Parentversion int `json:"parentVersion,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedversion string `json:"openedVersion,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate string `json:"canceledDate,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Team interface{} `json:"team,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
}

type Product struct {
	ID int `json:"id,omitempty"`
	Program int `json:"program,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Bind string `json:"bind,omitempty"`
	Line int `json:"line,omitempty"`
	Type string `json:"type,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Desc string `json:"desc,omitempty"`
	PO interface{} `json:"PO,omitempty"` // 可能是多种类型
	QD interface{} `json:"QD,omitempty"` // 可能是多种类型
	RD interface{} `json:"RD,omitempty"` // 可能是多种类型
	Acl interface{} `json:"acl,omitempty"` // 可能是多种类型
	Whitelist interface{} `json:"whitelist,omitempty"` // 可能是多种类型
	Reviewer interface{} `json:"reviewer,omitempty"` // 可能是多种类型
	Createdby interface{} `json:"createdBy,omitempty"` // 可能是多种类型
	Createddate string `json:"createdDate,omitempty"`
	Createdversion interface{} `json:"createdVersion,omitempty"`
	Order int `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Linename interface{} `json:"lineName,omitempty"`
	Programname string `json:"programName,omitempty"`
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Requirements interface{} `json:"requirements,omitempty"` // 可能是多种类型
	Plans int `json:"plans,omitempty"`
	Releases int `json:"releases,omitempty"`
	Bugs int `json:"bugs,omitempty"`
	Unresolved int `json:"unResolved,omitempty"`
	Closedbugs int `json:"closedBugs,omitempty"`
	Fixedbugs int `json:"fixedBugs,omitempty"`
	Thisweekbugs int `json:"thisWeekBugs,omitempty"`
	Assigntonull int `json:"assignToNull,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
}

type Bug struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Module int `json:"module,omitempty"`
	Execution int `json:"execution,omitempty"`
	Plan int `json:"plan,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Task int `json:"task,omitempty"`
	Totask int `json:"toTask,omitempty"`
	Tostory int `json:"toStory,omitempty"`
	Title string `json:"title,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Severity int `json:"severity,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Os interface{} `json:"os,omitempty"`
	Browser interface{} `json:"browser,omitempty"`
	Hardware interface{} `json:"hardware,omitempty"`
	Found interface{} `json:"found,omitempty"`
	Steps string `json:"steps,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Confirmed int `json:"confirmed,omitempty"`
	Activatedcount int `json:"activatedCount,omitempty"`
	Activateddate string `json:"activatedDate,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Openedbuild interface{} `json:"openedBuild,omitempty"` // 可能是多种类型
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Deadline string `json:"deadline,omitempty"`
	Resolvedby interface{} `json:"resolvedBy,omitempty"`
	Resolution interface{} `json:"resolution,omitempty"`
	Resolvedbuild interface{} `json:"resolvedBuild,omitempty"` // 可能是多种类型
	Resolveddate string `json:"resolvedDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate string `json:"closedDate,omitempty"`
	Duplicatebug int `json:"duplicateBug,omitempty"`
	Linkbug interface{} `json:"linkBug,omitempty"`
	Case int `json:"case,omitempty"`
	Caseversion int `json:"caseVersion,omitempty"`
	Result int `json:"result,omitempty"`
	Repo int `json:"repo,omitempty"`
	Entry interface{} `json:"entry,omitempty"`
	Lines interface{} `json:"lines,omitempty"`
	V1 interface{} `json:"v1,omitempty"`
	V2 interface{} `json:"v2,omitempty"`
	Repotype interface{} `json:"repoType,omitempty"`
	Testtask int `json:"testtask,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
}

type Plan struct {
	ID int `json:"id,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Parent int `json:"parent,omitempty"`
	Title string `json:"title,omitempty"`
	Desc string `json:"desc,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Order interface{} `json:"order,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs int `json:"bugs,omitempty"`
	Hour int `json:"hour,omitempty"`
	Project interface{} `json:"project,omitempty"`
	Projectid interface{} `json:"projectID,omitempty"`
}

type Release struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Build int `json:"build,omitempty"`
	Name string `json:"name,omitempty"`
	Marker string `json:"marker,omitempty"`
	Date string `json:"date,omitempty"`
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs interface{} `json:"bugs,omitempty"`
	Leftbugs interface{} `json:"leftBugs,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Notify interface{} `json:"notify,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Productname string `json:"productName,omitempty"`
	Buildid int `json:"buildID,omitempty"`
	Buildname string `json:"buildName,omitempty"`
	Projectname string `json:"projectName,omitempty"`
}

type Executions struct {
}

type Tasks struct {
}

type Plantitle struct {
}

type Project struct {
	ID int `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Code interface{} `json:"code,omitempty"`
	Model string `json:"model,omitempty"`
	Type string `json:"type,omitempty"`
	Budget string `json:"budget,omitempty"`
	Budgetunit string `json:"budgetUnit,omitempty"`
	Parent int `json:"parent,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Status string `json:"status,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	PM interface{} `json:"PM,omitempty"` // 可能是多种类型
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
}

type Build struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Branch int `json:"branch,omitempty"`
	Execution int `json:"execution,omitempty"`
	Name string `json:"name,omitempty"`
	Scmpath interface{} `json:"scmPath,omitempty"`
	Filepath interface{} `json:"filePath,omitempty"`
	Date string `json:"date,omitempty"`
	Stories interface{} `json:"stories,omitempty"` // 可能是多种类型
	Bugs []interface{} `json:"bugs,omitempty"`
	Builder string `json:"builder,omitempty"`
	Desc interface{} `json:"desc,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Executionname string `json:"executionName,omitempty"`
	Executionid int `json:"executionID,omitempty"`
	Productname string `json:"productName,omitempty"`
	Branchname interface{} `json:"branchName,omitempty"`
}

type Execution struct {
	ID int `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Project int `json:"project,omitempty"`
	Code string `json:"code,omitempty"`
	Type string `json:"type,omitempty"`
	Parent int `json:"parent,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Status string `json:"status,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
}

type Task struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Parent int `json:"parent,omitempty"`
	Execution int `json:"execution,omitempty"`
	Module int `json:"module,omitempty"`
	Design int `json:"design,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Designversion int `json:"designVersion,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
	Pri int `json:"pri,omitempty"`
	Estimate int `json:"estimate,omitempty"`
	Consumed int `json:"consumed,omitempty"`
	Left int `json:"left,omitempty"`
	Deadline interface{} `json:"deadline,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Desc interface{} `json:"desc,omitempty"`
	Version int `json:"version,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Assignedto interface{} `json:"assignedTo,omitempty"` // 可能是多种类型
	Assigneddate string `json:"assignedDate,omitempty"`
	Eststarted string `json:"estStarted,omitempty"`
	Realstarted string `json:"realStarted,omitempty"`
	Finishedby interface{} `json:"finishedBy,omitempty"` // 可能是多种类型
	Finisheddate string `json:"finishedDate,omitempty"`
	Finishedlist interface{} `json:"finishedList,omitempty"`
	Canceledby interface{} `json:"canceledBy,omitempty"` // 可能是多种类型
	Canceleddate interface{} `json:"canceledDate,omitempty"`
	Closedby interface{} `json:"closedBy,omitempty"` // 可能是多种类型
	Closeddate interface{} `json:"closedDate,omitempty"`
	Planduration int `json:"planDuration,omitempty"`
	Realduration int `json:"realDuration,omitempty"`
	Closedreason interface{} `json:"closedReason,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate string `json:"lastEditedDate,omitempty"`
	Activateddate string `json:"activatedDate,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Storyid interface{} `json:"storyID,omitempty"`
	Storytitle interface{} `json:"storyTitle,omitempty"`
	Product interface{} `json:"product,omitempty"`
	Branch interface{} `json:"branch,omitempty"`
	Lateststoryversion interface{} `json:"latestStoryVersion,omitempty"` // 可能是多种类型
	Storystatus interface{} `json:"storyStatus,omitempty"`
	Assignedtorealname string `json:"assignedToRealName,omitempty"`
	Needconfirm bool `json:"needConfirm,omitempty"`
	Progress interface{} `json:"progress,omitempty"` // 可能是多种类型
}

type Action struct {
	ID int `json:"id,omitempty"`
	Objecttype string `json:"objectType,omitempty"`
	Objectid int `json:"objectID,omitempty"`
	Product string `json:"product,omitempty"`
	Project int `json:"project,omitempty"`
	Execution int `json:"execution,omitempty"`
	Actor string `json:"actor,omitempty"`
	Action string `json:"action,omitempty"`
	Date string `json:"date,omitempty"`
	Comment interface{} `json:"comment,omitempty"`
	Extra interface{} `json:"extra,omitempty"`
	Read string `json:"read,omitempty"`
	History []interface{} `json:"history,omitempty"`
	Desc string `json:"desc,omitempty"`
}

type Preandnext struct {
	Pre interface{} `json:"pre,omitempty"`
	Next interface{} `json:"next,omitempty"`
}

type Cases struct {
}

type Testcase struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Execution int `json:"execution,omitempty"`
	Branch int `json:"branch,omitempty"`
	Lib int `json:"lib,omitempty"`
	Module int `json:"module,omitempty"`
	Path int `json:"path,omitempty"`
	Story int `json:"story,omitempty"`
	Storyversion interface{} `json:"storyVersion,omitempty"` // 可能是多种类型
	Title string `json:"title,omitempty"`
	Precondition interface{} `json:"precondition,omitempty"`
	Keywords interface{} `json:"keywords,omitempty"`
	Pri int `json:"pri,omitempty"`
	Type string `json:"type,omitempty"`
	Auto string `json:"auto,omitempty"`
	Frame interface{} `json:"frame,omitempty"`
	Stage interface{} `json:"stage,omitempty"`
	Howrun interface{} `json:"howRun,omitempty"`
	Scriptedby interface{} `json:"scriptedBy,omitempty"`
	Scripteddate interface{} `json:"scriptedDate,omitempty"`
	Scriptstatus interface{} `json:"scriptStatus,omitempty"`
	Scriptlocation interface{} `json:"scriptLocation,omitempty"`
	Status string `json:"status,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Color interface{} `json:"color,omitempty"`
	Frequency string `json:"frequency,omitempty"`
	Order int `json:"order,omitempty"`
	Openedby interface{} `json:"openedBy,omitempty"` // 可能是多种类型
	Openeddate string `json:"openedDate,omitempty"`
	Reviewedby interface{} `json:"reviewedBy,omitempty"` // 可能是多种类型
	Revieweddate interface{} `json:"reviewedDate,omitempty"`
	Lasteditedby interface{} `json:"lastEditedBy,omitempty"` // 可能是多种类型
	Lastediteddate interface{} `json:"lastEditedDate,omitempty"`
	Version int `json:"version,omitempty"`
	Linkcase interface{} `json:"linkCase,omitempty"`
	Frombug int `json:"fromBug,omitempty"`
	Fromcaseid int `json:"fromCaseID,omitempty"`
	Fromcaseversion int `json:"fromCaseVersion,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Lastrunner interface{} `json:"lastRunner,omitempty"`
	Lastrundate interface{} `json:"lastRunDate,omitempty"`
	Lastrunresult interface{} `json:"lastRunResult,omitempty"`
	Storytitle interface{} `json:"storyTitle,omitempty"`
	Needconfirm bool `json:"needconfirm,omitempty"`
	Bugs int `json:"bugs,omitempty"`
	Results int `json:"results,omitempty"`
	Casefails int `json:"caseFails,omitempty"`
	Stepnumber int `json:"stepNumber,omitempty"`
	Statusname string `json:"statusName,omitempty"`
}

type Step struct {
	ID int `json:"id,omitempty"`
	Parent int `json:"parent,omitempty"`
	Case int `json:"case,omitempty"`
	Version int `json:"version,omitempty"`
	Type string `json:"type,omitempty"`
	Desc string `json:"desc,omitempty"`
	Expect string `json:"expect,omitempty"`
}

type Testtask struct {
	ID int `json:"id,omitempty"`
	Project int `json:"project,omitempty"`
	Product int `json:"product,omitempty"`
	Name string `json:"name,omitempty"`
	Execution int `json:"execution,omitempty"`
	Build string `json:"build,omitempty"`
	Type interface{} `json:"type,omitempty"`
	Owner string `json:"owner,omitempty"`
	Pri int `json:"pri,omitempty"`
	Begin string `json:"begin,omitempty"`
	End string `json:"end,omitempty"`
	Realfinisheddate interface{} `json:"realFinishedDate,omitempty"`
	Mailto interface{} `json:"mailto,omitempty"` // 可能是多种类型
	Desc interface{} `json:"desc,omitempty"`
	Report interface{} `json:"report,omitempty"`
	Status string `json:"status,omitempty"`
	Testreport int `json:"testreport,omitempty"`
	Auto string `json:"auto,omitempty"`
	Substatus interface{} `json:"subStatus,omitempty"`
	Deleted interface{} `json:"deleted,omitempty"` // 可能是多种类型
	Productname string `json:"productName,omitempty"`
	Executionname string `json:"executionName,omitempty"`
	Buildname string `json:"buildName,omitempty"`
	Branch int `json:"branch,omitempty"`
}

type Editedby struct {
	ID int `json:"id,omitempty"`
	Account string `json:"account,omitempty"`
	Avatar interface{} `json:"avatar,omitempty"`
	Realname string `json:"realname,omitempty"`
}
