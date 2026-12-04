// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListManagedAgentsRequest
	GetAppToken() *string
	SetGraphName(v string) *ListManagedAgentsRequest
	GetGraphName() *string
	SetIsActive(v bool) *ListManagedAgentsRequest
	GetIsActive() *bool
	SetKeyword(v string) *ListManagedAgentsRequest
	GetKeyword() *string
	SetOpsUserCode(v string) *ListManagedAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListManagedAgentsRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListManagedAgentsRequest
	GetPage() *int64
	SetPageSize(v int64) *ListManagedAgentsRequest
	GetPageSize() *int64
	SetTenantId(v string) *ListManagedAgentsRequest
	GetTenantId() *string
}

type ListManagedAgentsRequest struct {
	// 平台应用 Token（控制台签发）。传入后将以 opsUserId 或 opsUserCode 指定的用户身份执行
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// 图谱技术名。未绑定时为空
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// 启用状态筛选。true 查询启用记录，false 查询停用记录，缺省查询两种状态
	//
	// example:
	//
	// true
	IsActive *bool `json:"isActive,omitempty" xml:"isActive,omitempty"`
	// 用于匹配数字员工技术名或展示名的关键词，不区分大小写
	//
	// example:
	//
	// 销售
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// 代理用户标识值，与应用凭证配置的标识对应（winnexo_uid、source_uid 或用户属性编码）；与 opsUserId 任选其一传递，同时传递时以 opsUserId 为准
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// 代理用户标识值，与应用凭证配置的标识对应（winnexo_uid、source_uid 或用户属性编码）；与 opsUserCode 任选其一传递，同时传递时以 opsUserId 为准
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// 当前页码。请求从 1 开始，默认第 1 页
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// 每页条数，默认 20，最大 100
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// 租户ID，公共参数，缺省时使用调用方默认租户
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListManagedAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListManagedAgentsRequest) GoString() string {
	return s.String()
}

func (s *ListManagedAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListManagedAgentsRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *ListManagedAgentsRequest) GetIsActive() *bool {
	return s.IsActive
}

func (s *ListManagedAgentsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListManagedAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListManagedAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListManagedAgentsRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListManagedAgentsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListManagedAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListManagedAgentsRequest) SetAppToken(v string) *ListManagedAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *ListManagedAgentsRequest) SetGraphName(v string) *ListManagedAgentsRequest {
	s.GraphName = &v
	return s
}

func (s *ListManagedAgentsRequest) SetIsActive(v bool) *ListManagedAgentsRequest {
	s.IsActive = &v
	return s
}

func (s *ListManagedAgentsRequest) SetKeyword(v string) *ListManagedAgentsRequest {
	s.Keyword = &v
	return s
}

func (s *ListManagedAgentsRequest) SetOpsUserCode(v string) *ListManagedAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListManagedAgentsRequest) SetOpsUserId(v string) *ListManagedAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListManagedAgentsRequest) SetPage(v int64) *ListManagedAgentsRequest {
	s.Page = &v
	return s
}

func (s *ListManagedAgentsRequest) SetPageSize(v int64) *ListManagedAgentsRequest {
	s.PageSize = &v
	return s
}

func (s *ListManagedAgentsRequest) SetTenantId(v string) *ListManagedAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *ListManagedAgentsRequest) Validate() error {
	return dara.Validate(s)
}
