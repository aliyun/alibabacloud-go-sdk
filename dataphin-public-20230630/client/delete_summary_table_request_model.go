// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSummaryTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeleteComment(v string) *DeleteSummaryTableRequest
	GetDeleteComment() *string
	SetModelId(v int64) *DeleteSummaryTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *DeleteSummaryTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteSummaryTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteSummaryTableRequest
	GetProjectId() *int64
}

type DeleteSummaryTableRequest struct {
	// Optional. The deletion reason or change description. Up to 128 characters. An empty string is used if omitted.
	//
	// example:
	//
	// c21c3ac0a
	DeleteComment *string `json:"DeleteComment,omitempty" xml:"DeleteComment,omitempty"`
	// Required. Use the ModelId from ListSummaryTables to specify the target aggregate table. Do not pass a derived metric ID or statistical granularity ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223553
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operating user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. Pass the ProjectId of the aggregate table from ListSummaryTables or GetSummaryTable. Do not pass BizUnitId or other project IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteSummaryTableRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSummaryTableRequest) GoString() string {
	return s.String()
}

func (s *DeleteSummaryTableRequest) GetDeleteComment() *string {
	return s.DeleteComment
}

func (s *DeleteSummaryTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *DeleteSummaryTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteSummaryTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteSummaryTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteSummaryTableRequest) SetDeleteComment(v string) *DeleteSummaryTableRequest {
	s.DeleteComment = &v
	return s
}

func (s *DeleteSummaryTableRequest) SetModelId(v int64) *DeleteSummaryTableRequest {
	s.ModelId = &v
	return s
}

func (s *DeleteSummaryTableRequest) SetOpTenantId(v int64) *DeleteSummaryTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteSummaryTableRequest) SetOpUserId(v string) *DeleteSummaryTableRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteSummaryTableRequest) SetProjectId(v int64) *DeleteSummaryTableRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteSummaryTableRequest) Validate() error {
	return dara.Validate(s)
}
