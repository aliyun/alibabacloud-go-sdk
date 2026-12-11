// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGraphDraftAssembledRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetGraphDraftAssembledRequest
	GetAppToken() *string
	SetGraphName(v string) *GetGraphDraftAssembledRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *GetGraphDraftAssembledRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetGraphDraftAssembledRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetGraphDraftAssembledRequest
	GetTenantId() *string
}

type GetGraphDraftAssembledRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The graph name.
	//
	// This parameter is required.
	//
	// example:
	//
	// crm_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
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
	// The effective tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetGraphDraftAssembledRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGraphDraftAssembledRequest) GoString() string {
	return s.String()
}

func (s *GetGraphDraftAssembledRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetGraphDraftAssembledRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *GetGraphDraftAssembledRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetGraphDraftAssembledRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetGraphDraftAssembledRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetGraphDraftAssembledRequest) SetAppToken(v string) *GetGraphDraftAssembledRequest {
	s.AppToken = &v
	return s
}

func (s *GetGraphDraftAssembledRequest) SetGraphName(v string) *GetGraphDraftAssembledRequest {
	s.GraphName = &v
	return s
}

func (s *GetGraphDraftAssembledRequest) SetOpsUserCode(v string) *GetGraphDraftAssembledRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetGraphDraftAssembledRequest) SetOpsUserId(v string) *GetGraphDraftAssembledRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetGraphDraftAssembledRequest) SetTenantId(v string) *GetGraphDraftAssembledRequest {
	s.TenantId = &v
	return s
}

func (s *GetGraphDraftAssembledRequest) Validate() error {
	return dara.Validate(s)
}
