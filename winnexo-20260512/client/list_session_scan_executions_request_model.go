// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanExecutionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListSessionScanExecutionsRequest
	GetAppToken() *string
	SetDefinitionId(v string) *ListSessionScanExecutionsRequest
	GetDefinitionId() *string
	SetOpsUserCode(v string) *ListSessionScanExecutionsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListSessionScanExecutionsRequest
	GetOpsUserId() *string
	SetPageNumber(v int32) *ListSessionScanExecutionsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSessionScanExecutionsRequest
	GetPageSize() *int32
	SetTenantId(v string) *ListSessionScanExecutionsRequest
	GetTenantId() *string
}

type ListSessionScanExecutionsRequest struct {
	// The platform application token issued by the console. If you specify this parameter, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The task definition ID, which is returned by the create operation or the task list. The value is a string representing a positive integer.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The identifier of the proxy user, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier of the proxy user, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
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
	// The tenant ID. This is a common parameter. If you do not specify this parameter, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListSessionScanExecutionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanExecutionsRequest) GoString() string {
	return s.String()
}

func (s *ListSessionScanExecutionsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListSessionScanExecutionsRequest) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *ListSessionScanExecutionsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListSessionScanExecutionsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListSessionScanExecutionsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSessionScanExecutionsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSessionScanExecutionsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListSessionScanExecutionsRequest) SetAppToken(v string) *ListSessionScanExecutionsRequest {
	s.AppToken = &v
	return s
}

func (s *ListSessionScanExecutionsRequest) SetDefinitionId(v string) *ListSessionScanExecutionsRequest {
	s.DefinitionId = &v
	return s
}

func (s *ListSessionScanExecutionsRequest) SetOpsUserCode(v string) *ListSessionScanExecutionsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListSessionScanExecutionsRequest) SetOpsUserId(v string) *ListSessionScanExecutionsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListSessionScanExecutionsRequest) SetPageNumber(v int32) *ListSessionScanExecutionsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListSessionScanExecutionsRequest) SetPageSize(v int32) *ListSessionScanExecutionsRequest {
	s.PageSize = &v
	return s
}

func (s *ListSessionScanExecutionsRequest) SetTenantId(v string) *ListSessionScanExecutionsRequest {
	s.TenantId = &v
	return s
}

func (s *ListSessionScanExecutionsRequest) Validate() error {
	return dara.Validate(s)
}
