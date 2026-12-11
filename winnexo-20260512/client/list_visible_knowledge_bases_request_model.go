// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVisibleKnowledgeBasesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListVisibleKnowledgeBasesRequest
	GetAppToken() *string
	SetOperatingObjectName(v string) *ListVisibleKnowledgeBasesRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *ListVisibleKnowledgeBasesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListVisibleKnowledgeBasesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListVisibleKnowledgeBasesRequest
	GetTenantId() *string
}

type ListVisibleKnowledgeBasesRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the request is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The name of the digital employee (the name of the operation object).
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). You must pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). You must pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 1729094555111072
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListVisibleKnowledgeBasesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVisibleKnowledgeBasesRequest) GoString() string {
	return s.String()
}

func (s *ListVisibleKnowledgeBasesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListVisibleKnowledgeBasesRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *ListVisibleKnowledgeBasesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListVisibleKnowledgeBasesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListVisibleKnowledgeBasesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListVisibleKnowledgeBasesRequest) SetAppToken(v string) *ListVisibleKnowledgeBasesRequest {
	s.AppToken = &v
	return s
}

func (s *ListVisibleKnowledgeBasesRequest) SetOperatingObjectName(v string) *ListVisibleKnowledgeBasesRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *ListVisibleKnowledgeBasesRequest) SetOpsUserCode(v string) *ListVisibleKnowledgeBasesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListVisibleKnowledgeBasesRequest) SetOpsUserId(v string) *ListVisibleKnowledgeBasesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListVisibleKnowledgeBasesRequest) SetTenantId(v string) *ListVisibleKnowledgeBasesRequest {
	s.TenantId = &v
	return s
}

func (s *ListVisibleKnowledgeBasesRequest) Validate() error {
	return dara.Validate(s)
}
