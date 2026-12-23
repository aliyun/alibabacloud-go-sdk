// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListSessionScanTasksRequest
	GetAppToken() *string
	SetExecutionMode(v string) *ListSessionScanTasksRequest
	GetExecutionMode() *string
	SetOpsUserCode(v string) *ListSessionScanTasksRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListSessionScanTasksRequest
	GetOpsUserId() *string
	SetPageNumber(v int32) *ListSessionScanTasksRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSessionScanTasksRequest
	GetPageSize() *int32
	SetTenantId(v string) *ListSessionScanTasksRequest
	GetTenantId() *string
}

type ListSessionScanTasksRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The execution mode. Valid values:
	//
	// - MANUAL: manual.
	//
	// - SCHEDULED: scheduled.
	//
	// example:
	//
	// MANUAL
	ExecutionMode *string `json:"executionMode,omitempty" xml:"executionMode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListSessionScanTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanTasksRequest) GoString() string {
	return s.String()
}

func (s *ListSessionScanTasksRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListSessionScanTasksRequest) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *ListSessionScanTasksRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListSessionScanTasksRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListSessionScanTasksRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSessionScanTasksRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSessionScanTasksRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListSessionScanTasksRequest) SetAppToken(v string) *ListSessionScanTasksRequest {
	s.AppToken = &v
	return s
}

func (s *ListSessionScanTasksRequest) SetExecutionMode(v string) *ListSessionScanTasksRequest {
	s.ExecutionMode = &v
	return s
}

func (s *ListSessionScanTasksRequest) SetOpsUserCode(v string) *ListSessionScanTasksRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListSessionScanTasksRequest) SetOpsUserId(v string) *ListSessionScanTasksRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListSessionScanTasksRequest) SetPageNumber(v int32) *ListSessionScanTasksRequest {
	s.PageNumber = &v
	return s
}

func (s *ListSessionScanTasksRequest) SetPageSize(v int32) *ListSessionScanTasksRequest {
	s.PageSize = &v
	return s
}

func (s *ListSessionScanTasksRequest) SetTenantId(v string) *ListSessionScanTasksRequest {
	s.TenantId = &v
	return s
}

func (s *ListSessionScanTasksRequest) Validate() error {
	return dara.Validate(s)
}
