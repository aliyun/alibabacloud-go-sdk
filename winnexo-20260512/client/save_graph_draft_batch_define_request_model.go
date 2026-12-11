// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveGraphDraftBatchDefineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SaveGraphDraftBatchDefineRequest
	GetAppToken() *string
	SetDraftChangeIds(v []*int64) *SaveGraphDraftBatchDefineRequest
	GetDraftChangeIds() []*int64
	SetGraphName(v string) *SaveGraphDraftBatchDefineRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *SaveGraphDraftBatchDefineRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SaveGraphDraftBatchDefineRequest
	GetOpsUserId() *string
	SetSaveMode(v string) *SaveGraphDraftBatchDefineRequest
	GetSaveMode() *string
	SetTenantId(v string) *SaveGraphDraftBatchDefineRequest
	GetTenantId() *string
	SetYamlEdit(v string) *SaveGraphDraftBatchDefineRequest
	GetYamlEdit() *string
}

type SaveGraphDraftBatchDefineRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The list of draft change IDs.
	//
	// example:
	//
	// [401001, 401002]
	DraftChangeIds []*int64 `json:"draftChangeIds,omitempty" xml:"draftChangeIds,omitempty" type:"Repeated"`
	// The graph name.
	//
	// This parameter is required.
	//
	// example:
	//
	// crm_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The save mode.
	//
	// example:
	//
	// FULL_YAML
	SaveMode *string `json:"saveMode,omitempty" xml:"saveMode,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The original YAML text of the graph schema trimmed based on READ permissions. The $ref references within the authorized subgraph are retained.
	//
	// This parameter is required.
	//
	// example:
	//
	// name: crm_graph
	YamlEdit *string `json:"yamlEdit,omitempty" xml:"yamlEdit,omitempty"`
}

func (s SaveGraphDraftBatchDefineRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveGraphDraftBatchDefineRequest) GoString() string {
	return s.String()
}

func (s *SaveGraphDraftBatchDefineRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SaveGraphDraftBatchDefineRequest) GetDraftChangeIds() []*int64 {
	return s.DraftChangeIds
}

func (s *SaveGraphDraftBatchDefineRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *SaveGraphDraftBatchDefineRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SaveGraphDraftBatchDefineRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SaveGraphDraftBatchDefineRequest) GetSaveMode() *string {
	return s.SaveMode
}

func (s *SaveGraphDraftBatchDefineRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SaveGraphDraftBatchDefineRequest) GetYamlEdit() *string {
	return s.YamlEdit
}

func (s *SaveGraphDraftBatchDefineRequest) SetAppToken(v string) *SaveGraphDraftBatchDefineRequest {
	s.AppToken = &v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) SetDraftChangeIds(v []*int64) *SaveGraphDraftBatchDefineRequest {
	s.DraftChangeIds = v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) SetGraphName(v string) *SaveGraphDraftBatchDefineRequest {
	s.GraphName = &v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) SetOpsUserCode(v string) *SaveGraphDraftBatchDefineRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) SetOpsUserId(v string) *SaveGraphDraftBatchDefineRequest {
	s.OpsUserId = &v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) SetSaveMode(v string) *SaveGraphDraftBatchDefineRequest {
	s.SaveMode = &v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) SetTenantId(v string) *SaveGraphDraftBatchDefineRequest {
	s.TenantId = &v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) SetYamlEdit(v string) *SaveGraphDraftBatchDefineRequest {
	s.YamlEdit = &v
	return s
}

func (s *SaveGraphDraftBatchDefineRequest) Validate() error {
	return dara.Validate(s)
}
