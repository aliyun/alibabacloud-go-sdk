// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPersonalDirectoryContentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListPersonalDirectoryContentsRequest
	GetAppToken() *string
	SetDirectoryId(v string) *ListPersonalDirectoryContentsRequest
	GetDirectoryId() *string
	SetOperatingObjectName(v string) *ListPersonalDirectoryContentsRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *ListPersonalDirectoryContentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListPersonalDirectoryContentsRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListPersonalDirectoryContentsRequest
	GetPage() *int64
	SetPageSize(v int64) *ListPersonalDirectoryContentsRequest
	GetPageSize() *int64
	SetSortField(v string) *ListPersonalDirectoryContentsRequest
	GetSortField() *string
	SetSortOrder(v string) *ListPersonalDirectoryContentsRequest
	GetSortOrder() *string
	SetSourceTypes(v []*string) *ListPersonalDirectoryContentsRequest
	GetSourceTypes() []*string
	SetTenantId(v string) *ListPersonalDirectoryContentsRequest
	GetTenantId() *string
}

type ListPersonalDirectoryContentsRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The directory ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The name of the digital employee.
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of items per page.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The field by which to sort the returned results. Valid values:
	//
	// - event_time: the event creation time.
	//
	// - event_execute_start_time: the event execution time.
	//
	// - event_execute_finish_time: the event completion time.
	//
	// example:
	//
	// name
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	// The sort order. This parameter takes effect only when sortBy is specified. Valid values: ASC and DESC (case-insensitive).
	//
	// example:
	//
	// asc
	SortOrder *string `json:"sortOrder,omitempty" xml:"sortOrder,omitempty"`
	// The list of service source types.
	//
	// example:
	//
	// ["K8S,SAE_K8S_SERVICE,FC3,VIP,DNS,AI,AGENT,CloudFlow,MSE_NACOS"]
	SourceTypes []*string `json:"sourceTypes,omitempty" xml:"sourceTypes,omitempty" type:"Repeated"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListPersonalDirectoryContentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPersonalDirectoryContentsRequest) GoString() string {
	return s.String()
}

func (s *ListPersonalDirectoryContentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListPersonalDirectoryContentsRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *ListPersonalDirectoryContentsRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *ListPersonalDirectoryContentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListPersonalDirectoryContentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListPersonalDirectoryContentsRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListPersonalDirectoryContentsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListPersonalDirectoryContentsRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListPersonalDirectoryContentsRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *ListPersonalDirectoryContentsRequest) GetSourceTypes() []*string {
	return s.SourceTypes
}

func (s *ListPersonalDirectoryContentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListPersonalDirectoryContentsRequest) SetAppToken(v string) *ListPersonalDirectoryContentsRequest {
	s.AppToken = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetDirectoryId(v string) *ListPersonalDirectoryContentsRequest {
	s.DirectoryId = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetOperatingObjectName(v string) *ListPersonalDirectoryContentsRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetOpsUserCode(v string) *ListPersonalDirectoryContentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetOpsUserId(v string) *ListPersonalDirectoryContentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetPage(v int64) *ListPersonalDirectoryContentsRequest {
	s.Page = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetPageSize(v int64) *ListPersonalDirectoryContentsRequest {
	s.PageSize = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetSortField(v string) *ListPersonalDirectoryContentsRequest {
	s.SortField = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetSortOrder(v string) *ListPersonalDirectoryContentsRequest {
	s.SortOrder = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetSourceTypes(v []*string) *ListPersonalDirectoryContentsRequest {
	s.SourceTypes = v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) SetTenantId(v string) *ListPersonalDirectoryContentsRequest {
	s.TenantId = &v
	return s
}

func (s *ListPersonalDirectoryContentsRequest) Validate() error {
	return dara.Validate(s)
}
