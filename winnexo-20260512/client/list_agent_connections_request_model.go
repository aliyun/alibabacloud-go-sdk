// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentConnectionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAgentConnectionsRequest
	GetAppToken() *string
	SetKeyword(v string) *ListAgentConnectionsRequest
	GetKeyword() *string
	SetOperatingObjectName(v string) *ListAgentConnectionsRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *ListAgentConnectionsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAgentConnectionsRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListAgentConnectionsRequest
	GetPage() *int64
	SetPageSize(v int64) *ListAgentConnectionsRequest
	GetPageSize() *int64
	SetStatus(v string) *ListAgentConnectionsRequest
	GetStatus() *string
	SetTenantId(v string) *ListAgentConnectionsRequest
	GetTenantId() *string
}

type ListAgentConnectionsRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The keyword used to search by application name, description, or connection code.
	//
	// example:
	//
	// Customer
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The technical name of the digital worker.
	//
	// This parameter is required.
	//
	// example:
	//
	// sales_assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The connection status. Valid values: ACTIVE: connected. INACTIVE: pending configuration. If not specified, all visible connections are queried.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAgentConnectionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentConnectionsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentConnectionsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAgentConnectionsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListAgentConnectionsRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *ListAgentConnectionsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAgentConnectionsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAgentConnectionsRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListAgentConnectionsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAgentConnectionsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListAgentConnectionsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAgentConnectionsRequest) SetAppToken(v string) *ListAgentConnectionsRequest {
	s.AppToken = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetKeyword(v string) *ListAgentConnectionsRequest {
	s.Keyword = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetOperatingObjectName(v string) *ListAgentConnectionsRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetOpsUserCode(v string) *ListAgentConnectionsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetOpsUserId(v string) *ListAgentConnectionsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetPage(v int64) *ListAgentConnectionsRequest {
	s.Page = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetPageSize(v int64) *ListAgentConnectionsRequest {
	s.PageSize = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetStatus(v string) *ListAgentConnectionsRequest {
	s.Status = &v
	return s
}

func (s *ListAgentConnectionsRequest) SetTenantId(v string) *ListAgentConnectionsRequest {
	s.TenantId = &v
	return s
}

func (s *ListAgentConnectionsRequest) Validate() error {
	return dara.Validate(s)
}
