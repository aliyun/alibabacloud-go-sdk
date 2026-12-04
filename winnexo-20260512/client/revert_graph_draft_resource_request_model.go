// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRevertGraphDraftResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RevertGraphDraftResourceRequest
	GetAppToken() *string
	SetDraftChangeId(v int64) *RevertGraphDraftResourceRequest
	GetDraftChangeId() *int64
	SetGraphName(v string) *RevertGraphDraftResourceRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *RevertGraphDraftResourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RevertGraphDraftResourceRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RevertGraphDraftResourceRequest
	GetTenantId() *string
}

type RevertGraphDraftResourceRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The draft change ID, which is the draftChangeId returned by listGraphDraftResources.
	//
	// This parameter is required.
	//
	// example:
	//
	// 401001
	DraftChangeId *int64 `json:"draftChangeId,omitempty" xml:"draftChangeId,omitempty"`
	// The graph name.
	//
	// example:
	//
	// crm_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, this parameter is explicitly passed by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RevertGraphDraftResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s RevertGraphDraftResourceRequest) GoString() string {
	return s.String()
}

func (s *RevertGraphDraftResourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RevertGraphDraftResourceRequest) GetDraftChangeId() *int64 {
	return s.DraftChangeId
}

func (s *RevertGraphDraftResourceRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *RevertGraphDraftResourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RevertGraphDraftResourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RevertGraphDraftResourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RevertGraphDraftResourceRequest) SetAppToken(v string) *RevertGraphDraftResourceRequest {
	s.AppToken = &v
	return s
}

func (s *RevertGraphDraftResourceRequest) SetDraftChangeId(v int64) *RevertGraphDraftResourceRequest {
	s.DraftChangeId = &v
	return s
}

func (s *RevertGraphDraftResourceRequest) SetGraphName(v string) *RevertGraphDraftResourceRequest {
	s.GraphName = &v
	return s
}

func (s *RevertGraphDraftResourceRequest) SetOpsUserCode(v string) *RevertGraphDraftResourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RevertGraphDraftResourceRequest) SetOpsUserId(v string) *RevertGraphDraftResourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *RevertGraphDraftResourceRequest) SetTenantId(v string) *RevertGraphDraftResourceRequest {
	s.TenantId = &v
	return s
}

func (s *RevertGraphDraftResourceRequest) Validate() error {
	return dara.Validate(s)
}
