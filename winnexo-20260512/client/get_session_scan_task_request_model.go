// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetSessionScanTaskRequest
	GetAppToken() *string
	SetDefinitionId(v string) *GetSessionScanTaskRequest
	GetDefinitionId() *string
	SetOpsUserCode(v string) *GetSessionScanTaskRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetSessionScanTaskRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetSessionScanTaskRequest
	GetTenantId() *string
}

type GetSessionScanTaskRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The task definition ID returned by the create operation or the task list. The value must be a positive integer in string format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetSessionScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskRequest) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetSessionScanTaskRequest) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *GetSessionScanTaskRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetSessionScanTaskRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetSessionScanTaskRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetSessionScanTaskRequest) SetAppToken(v string) *GetSessionScanTaskRequest {
	s.AppToken = &v
	return s
}

func (s *GetSessionScanTaskRequest) SetDefinitionId(v string) *GetSessionScanTaskRequest {
	s.DefinitionId = &v
	return s
}

func (s *GetSessionScanTaskRequest) SetOpsUserCode(v string) *GetSessionScanTaskRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetSessionScanTaskRequest) SetOpsUserId(v string) *GetSessionScanTaskRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetSessionScanTaskRequest) SetTenantId(v string) *GetSessionScanTaskRequest {
	s.TenantId = &v
	return s
}

func (s *GetSessionScanTaskRequest) Validate() error {
	return dara.Validate(s)
}
