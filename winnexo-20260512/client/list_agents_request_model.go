// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAgentsRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ListAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAgentsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListAgentsRequest
	GetTenantId() *string
}

type ListAgentsRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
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
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAgentsRequest) SetAppToken(v string) *ListAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *ListAgentsRequest) SetOpsUserCode(v string) *ListAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAgentsRequest) SetOpsUserId(v string) *ListAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAgentsRequest) SetTenantId(v string) *ListAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *ListAgentsRequest) Validate() error {
	return dara.Validate(s)
}
