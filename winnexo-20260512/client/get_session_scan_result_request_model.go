// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetSessionScanResultRequest
	GetAppToken() *string
	SetGenerationId(v string) *GetSessionScanResultRequest
	GetGenerationId() *string
	SetOpsUserCode(v string) *GetSessionScanResultRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetSessionScanResultRequest
	GetOpsUserId() *string
	SetPageNumber(v int32) *GetSessionScanResultRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *GetSessionScanResultRequest
	GetPageSize() *int32
	SetTaskKey(v string) *GetSessionScanResultRequest
	GetTaskKey() *string
	SetTenantId(v string) *GetSessionScanResultRequest
	GetTenantId() *string
}

type GetSessionScanResultRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The turn ID for custom analysis, used to locate the response within the same execution.
	//
	// example:
	//
	// gen-01
	GenerationId *string `json:"generationId,omitempty" xml:"generationId,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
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
	// The execution ID of a scan, which is returned by the run operation or the execution record list.
	//
	// This parameter is required.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetSessionScanResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanResultRequest) GoString() string {
	return s.String()
}

func (s *GetSessionScanResultRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetSessionScanResultRequest) GetGenerationId() *string {
	return s.GenerationId
}

func (s *GetSessionScanResultRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetSessionScanResultRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetSessionScanResultRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *GetSessionScanResultRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetSessionScanResultRequest) GetTaskKey() *string {
	return s.TaskKey
}

func (s *GetSessionScanResultRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetSessionScanResultRequest) SetAppToken(v string) *GetSessionScanResultRequest {
	s.AppToken = &v
	return s
}

func (s *GetSessionScanResultRequest) SetGenerationId(v string) *GetSessionScanResultRequest {
	s.GenerationId = &v
	return s
}

func (s *GetSessionScanResultRequest) SetOpsUserCode(v string) *GetSessionScanResultRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetSessionScanResultRequest) SetOpsUserId(v string) *GetSessionScanResultRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetSessionScanResultRequest) SetPageNumber(v int32) *GetSessionScanResultRequest {
	s.PageNumber = &v
	return s
}

func (s *GetSessionScanResultRequest) SetPageSize(v int32) *GetSessionScanResultRequest {
	s.PageSize = &v
	return s
}

func (s *GetSessionScanResultRequest) SetTaskKey(v string) *GetSessionScanResultRequest {
	s.TaskKey = &v
	return s
}

func (s *GetSessionScanResultRequest) SetTenantId(v string) *GetSessionScanResultRequest {
	s.TenantId = &v
	return s
}

func (s *GetSessionScanResultRequest) Validate() error {
	return dara.Validate(s)
}
