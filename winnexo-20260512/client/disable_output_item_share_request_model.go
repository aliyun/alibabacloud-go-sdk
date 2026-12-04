// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableOutputItemShareRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *DisableOutputItemShareRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *DisableOutputItemShareRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *DisableOutputItemShareRequest
	GetOpsUserId() *string
	SetOutputItemId(v string) *DisableOutputItemShareRequest
	GetOutputItemId() *string
	SetOutputItemName(v string) *DisableOutputItemShareRequest
	GetOutputItemName() *string
	SetSessionId(v string) *DisableOutputItemShareRequest
	GetSessionId() *string
	SetTenantId(v string) *DisableOutputItemShareRequest
	GetTenantId() *string
}

type DisableOutputItemShareRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user code, which is unique within the tenant. Used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. Used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The output item ID.
	//
	// example:
	//
	// exampleOutputItemId
	OutputItemId *string `json:"outputItemId,omitempty" xml:"outputItemId,omitempty"`
	// The output item name. Must be used together with sessionId.
	//
	// example:
	//
	// Quarterly review.pptx
	OutputItemName *string `json:"outputItemName,omitempty" xml:"outputItemName,omitempty"`
	// The session ID used for exact filtering. The length is 1 to 128 characters. This covers common sessions, skill sessions, and the executionId of task executions.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s DisableOutputItemShareRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableOutputItemShareRequest) GoString() string {
	return s.String()
}

func (s *DisableOutputItemShareRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *DisableOutputItemShareRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *DisableOutputItemShareRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *DisableOutputItemShareRequest) GetOutputItemId() *string {
	return s.OutputItemId
}

func (s *DisableOutputItemShareRequest) GetOutputItemName() *string {
	return s.OutputItemName
}

func (s *DisableOutputItemShareRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *DisableOutputItemShareRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *DisableOutputItemShareRequest) SetAppToken(v string) *DisableOutputItemShareRequest {
	s.AppToken = &v
	return s
}

func (s *DisableOutputItemShareRequest) SetOpsUserCode(v string) *DisableOutputItemShareRequest {
	s.OpsUserCode = &v
	return s
}

func (s *DisableOutputItemShareRequest) SetOpsUserId(v string) *DisableOutputItemShareRequest {
	s.OpsUserId = &v
	return s
}

func (s *DisableOutputItemShareRequest) SetOutputItemId(v string) *DisableOutputItemShareRequest {
	s.OutputItemId = &v
	return s
}

func (s *DisableOutputItemShareRequest) SetOutputItemName(v string) *DisableOutputItemShareRequest {
	s.OutputItemName = &v
	return s
}

func (s *DisableOutputItemShareRequest) SetSessionId(v string) *DisableOutputItemShareRequest {
	s.SessionId = &v
	return s
}

func (s *DisableOutputItemShareRequest) SetTenantId(v string) *DisableOutputItemShareRequest {
	s.TenantId = &v
	return s
}

func (s *DisableOutputItemShareRequest) Validate() error {
	return dara.Validate(s)
}
