// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGraphDraftResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListGraphDraftResourcesRequest
	GetAppToken() *string
	SetGraphName(v string) *ListGraphDraftResourcesRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *ListGraphDraftResourcesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListGraphDraftResourcesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListGraphDraftResourcesRequest
	GetTenantId() *string
}

type ListGraphDraftResourcesRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The name of the graph.
	//
	// This parameter is required.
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
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListGraphDraftResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGraphDraftResourcesRequest) GoString() string {
	return s.String()
}

func (s *ListGraphDraftResourcesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListGraphDraftResourcesRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *ListGraphDraftResourcesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListGraphDraftResourcesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListGraphDraftResourcesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListGraphDraftResourcesRequest) SetAppToken(v string) *ListGraphDraftResourcesRequest {
	s.AppToken = &v
	return s
}

func (s *ListGraphDraftResourcesRequest) SetGraphName(v string) *ListGraphDraftResourcesRequest {
	s.GraphName = &v
	return s
}

func (s *ListGraphDraftResourcesRequest) SetOpsUserCode(v string) *ListGraphDraftResourcesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListGraphDraftResourcesRequest) SetOpsUserId(v string) *ListGraphDraftResourcesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListGraphDraftResourcesRequest) SetTenantId(v string) *ListGraphDraftResourcesRequest {
	s.TenantId = &v
	return s
}

func (s *ListGraphDraftResourcesRequest) Validate() error {
	return dara.Validate(s)
}
