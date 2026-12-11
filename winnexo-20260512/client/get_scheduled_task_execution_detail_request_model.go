// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetScheduledTaskExecutionDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetScheduledTaskExecutionDetailRequest
	GetAppToken() *string
	SetExecutionId(v string) *GetScheduledTaskExecutionDetailRequest
	GetExecutionId() *string
	SetOpsUserCode(v string) *GetScheduledTaskExecutionDetailRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetScheduledTaskExecutionDetailRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetScheduledTaskExecutionDetailRequest
	GetTenantId() *string
}

type GetScheduledTaskExecutionDetailRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the execution record.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleExecutionId
	ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the effective tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetScheduledTaskExecutionDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetScheduledTaskExecutionDetailRequest) GoString() string {
	return s.String()
}

func (s *GetScheduledTaskExecutionDetailRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetScheduledTaskExecutionDetailRequest) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *GetScheduledTaskExecutionDetailRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetScheduledTaskExecutionDetailRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetScheduledTaskExecutionDetailRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetScheduledTaskExecutionDetailRequest) SetAppToken(v string) *GetScheduledTaskExecutionDetailRequest {
	s.AppToken = &v
	return s
}

func (s *GetScheduledTaskExecutionDetailRequest) SetExecutionId(v string) *GetScheduledTaskExecutionDetailRequest {
	s.ExecutionId = &v
	return s
}

func (s *GetScheduledTaskExecutionDetailRequest) SetOpsUserCode(v string) *GetScheduledTaskExecutionDetailRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetScheduledTaskExecutionDetailRequest) SetOpsUserId(v string) *GetScheduledTaskExecutionDetailRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetScheduledTaskExecutionDetailRequest) SetTenantId(v string) *GetScheduledTaskExecutionDetailRequest {
	s.TenantId = &v
	return s
}

func (s *GetScheduledTaskExecutionDetailRequest) Validate() error {
	return dara.Validate(s)
}
