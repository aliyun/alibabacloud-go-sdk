// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomOrgRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateCustomOrgRequest
	GetAppToken() *string
	SetCorpId(v string) *CreateCustomOrgRequest
	GetCorpId() *string
	SetCorpName(v string) *CreateCustomOrgRequest
	GetCorpName() *string
	SetOpsUserCode(v string) *CreateCustomOrgRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateCustomOrgRequest
	GetOpsUserId() *string
	SetTenantId(v string) *CreateCustomOrgRequest
	GetTenantId() *string
}

type CreateCustomOrgRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The corpId of the enterprise.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleCorpId
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// The organization name.
	//
	// example:
	//
	// string_value
	CorpName *string `json:"corpName,omitempty" xml:"corpName,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You can specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You can specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 692318833855074
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateCustomOrgRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomOrgRequest) GoString() string {
	return s.String()
}

func (s *CreateCustomOrgRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateCustomOrgRequest) GetCorpId() *string {
	return s.CorpId
}

func (s *CreateCustomOrgRequest) GetCorpName() *string {
	return s.CorpName
}

func (s *CreateCustomOrgRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateCustomOrgRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateCustomOrgRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateCustomOrgRequest) SetAppToken(v string) *CreateCustomOrgRequest {
	s.AppToken = &v
	return s
}

func (s *CreateCustomOrgRequest) SetCorpId(v string) *CreateCustomOrgRequest {
	s.CorpId = &v
	return s
}

func (s *CreateCustomOrgRequest) SetCorpName(v string) *CreateCustomOrgRequest {
	s.CorpName = &v
	return s
}

func (s *CreateCustomOrgRequest) SetOpsUserCode(v string) *CreateCustomOrgRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateCustomOrgRequest) SetOpsUserId(v string) *CreateCustomOrgRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateCustomOrgRequest) SetTenantId(v string) *CreateCustomOrgRequest {
	s.TenantId = &v
	return s
}

func (s *CreateCustomOrgRequest) Validate() error {
	return dara.Validate(s)
}
