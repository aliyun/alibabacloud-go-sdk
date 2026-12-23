// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunSessionScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RunSessionScanTaskRequest
	GetAppToken() *string
	SetConfirmScopeChange(v bool) *RunSessionScanTaskRequest
	GetConfirmScopeChange() *bool
	SetDefinitionId(v string) *RunSessionScanTaskRequest
	GetDefinitionId() *string
	SetOpsUserCode(v string) *RunSessionScanTaskRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RunSessionScanTaskRequest
	GetOpsUserId() *string
	SetRequestKey(v string) *RunSessionScanTaskRequest
	GetRequestKey() *string
	SetTenantId(v string) *RunSessionScanTaskRequest
	GetTenantId() *string
}

type RunSessionScanTaskRequest struct {
	// The platform application token issued by the console. If specified, the scan is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// Specifies whether to confirm the upgrade of the data extraction scope for historical scans. Default value: false. The upgrade takes effect only after confirmation.
	//
	// example:
	//
	// false
	ConfirmScopeChange *bool `json:"confirmScopeChange,omitempty" xml:"confirmScopeChange,omitempty"`
	// The task definition ID, which is returned by the create or list task operation. The value must be a positive integer in string format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The idempotency key for the submission. The value must be 1 to 128 characters in length. Use the original value for retries and a new value for new operations.
	//
	// This parameter is required.
	//
	// example:
	//
	// b67af4b4-23e9-4384-8bb1-1199fd2b67c4
	RequestKey *string `json:"requestKey,omitempty" xml:"requestKey,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RunSessionScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s RunSessionScanTaskRequest) GoString() string {
	return s.String()
}

func (s *RunSessionScanTaskRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RunSessionScanTaskRequest) GetConfirmScopeChange() *bool {
	return s.ConfirmScopeChange
}

func (s *RunSessionScanTaskRequest) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *RunSessionScanTaskRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RunSessionScanTaskRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RunSessionScanTaskRequest) GetRequestKey() *string {
	return s.RequestKey
}

func (s *RunSessionScanTaskRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RunSessionScanTaskRequest) SetAppToken(v string) *RunSessionScanTaskRequest {
	s.AppToken = &v
	return s
}

func (s *RunSessionScanTaskRequest) SetConfirmScopeChange(v bool) *RunSessionScanTaskRequest {
	s.ConfirmScopeChange = &v
	return s
}

func (s *RunSessionScanTaskRequest) SetDefinitionId(v string) *RunSessionScanTaskRequest {
	s.DefinitionId = &v
	return s
}

func (s *RunSessionScanTaskRequest) SetOpsUserCode(v string) *RunSessionScanTaskRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RunSessionScanTaskRequest) SetOpsUserId(v string) *RunSessionScanTaskRequest {
	s.OpsUserId = &v
	return s
}

func (s *RunSessionScanTaskRequest) SetRequestKey(v string) *RunSessionScanTaskRequest {
	s.RequestKey = &v
	return s
}

func (s *RunSessionScanTaskRequest) SetTenantId(v string) *RunSessionScanTaskRequest {
	s.TenantId = &v
	return s
}

func (s *RunSessionScanTaskRequest) Validate() error {
	return dara.Validate(s)
}
