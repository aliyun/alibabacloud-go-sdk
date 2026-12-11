// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveGraphDraftBatchDefineShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetAppToken() *string
	SetDraftChangeIdsShrink(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetDraftChangeIdsShrink() *string
	SetGraphName(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetOpsUserId() *string
	SetSaveMode(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetSaveMode() *string
	SetTenantId(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetTenantId() *string
	SetYamlEdit(v string) *SaveGraphDraftBatchDefineShrinkRequest
	GetYamlEdit() *string
}

type SaveGraphDraftBatchDefineShrinkRequest struct {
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
	DraftChangeIdsShrink *string `json:"draftChangeIds,omitempty" xml:"draftChangeIds,omitempty"`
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

func (s SaveGraphDraftBatchDefineShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveGraphDraftBatchDefineShrinkRequest) GoString() string {
	return s.String()
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetDraftChangeIdsShrink() *string {
	return s.DraftChangeIdsShrink
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetSaveMode() *string {
	return s.SaveMode
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) GetYamlEdit() *string {
	return s.YamlEdit
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetAppToken(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetDraftChangeIdsShrink(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.DraftChangeIdsShrink = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetGraphName(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.GraphName = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetOpsUserCode(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetOpsUserId(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetSaveMode(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.SaveMode = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetTenantId(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) SetYamlEdit(v string) *SaveGraphDraftBatchDefineShrinkRequest {
	s.YamlEdit = &v
	return s
}

func (s *SaveGraphDraftBatchDefineShrinkRequest) Validate() error {
	return dara.Validate(s)
}
