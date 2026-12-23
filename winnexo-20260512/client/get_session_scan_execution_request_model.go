// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanExecutionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetSessionScanExecutionRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *GetSessionScanExecutionRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetSessionScanExecutionRequest
	GetOpsUserId() *string
	SetTaskKey(v string) *GetSessionScanExecutionRequest
	GetTaskKey() *string
	SetTenantId(v string) *GetSessionScanExecutionRequest
	GetTenantId() *string
}

type GetSessionScanExecutionRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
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

func (s GetSessionScanExecutionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanExecutionRequest) GoString() string {
	return s.String()
}

func (s *GetSessionScanExecutionRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetSessionScanExecutionRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetSessionScanExecutionRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetSessionScanExecutionRequest) GetTaskKey() *string {
	return s.TaskKey
}

func (s *GetSessionScanExecutionRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetSessionScanExecutionRequest) SetAppToken(v string) *GetSessionScanExecutionRequest {
	s.AppToken = &v
	return s
}

func (s *GetSessionScanExecutionRequest) SetOpsUserCode(v string) *GetSessionScanExecutionRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetSessionScanExecutionRequest) SetOpsUserId(v string) *GetSessionScanExecutionRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetSessionScanExecutionRequest) SetTaskKey(v string) *GetSessionScanExecutionRequest {
	s.TaskKey = &v
	return s
}

func (s *GetSessionScanExecutionRequest) SetTenantId(v string) *GetSessionScanExecutionRequest {
	s.TenantId = &v
	return s
}

func (s *GetSessionScanExecutionRequest) Validate() error {
	return dara.Validate(s)
}
