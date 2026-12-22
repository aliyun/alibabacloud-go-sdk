// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineSummaryTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelId(v int64) *OfflineSummaryTableRequest
	GetModelId() *int64
	SetOfflineComment(v string) *OfflineSummaryTableRequest
	GetOfflineComment() *string
	SetOpTenantId(v int64) *OfflineSummaryTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *OfflineSummaryTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *OfflineSummaryTableRequest
	GetProjectId() *int64
}

type OfflineSummaryTableRequest struct {
	// Required. The ModelId from ListSummaryTables, which represents the target aggregate table. Do not pass a derived metric ID or statistical granularity ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223553
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Optional. The reason for taking the table offline or the change description. Maximum of 128 characters. An empty string is used if omitted.
	//
	// example:
	//
	// c21c3ac0a
	OfflineComment *string `json:"OfflineComment,omitempty" xml:"OfflineComment,omitempty"`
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
	// Required. The ProjectId of this aggregate table from ListSummaryTables or GetSummaryTable. Do not pass BizUnitId or other project IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s OfflineSummaryTableRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineSummaryTableRequest) GoString() string {
	return s.String()
}

func (s *OfflineSummaryTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *OfflineSummaryTableRequest) GetOfflineComment() *string {
	return s.OfflineComment
}

func (s *OfflineSummaryTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *OfflineSummaryTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *OfflineSummaryTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *OfflineSummaryTableRequest) SetModelId(v int64) *OfflineSummaryTableRequest {
	s.ModelId = &v
	return s
}

func (s *OfflineSummaryTableRequest) SetOfflineComment(v string) *OfflineSummaryTableRequest {
	s.OfflineComment = &v
	return s
}

func (s *OfflineSummaryTableRequest) SetOpTenantId(v int64) *OfflineSummaryTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *OfflineSummaryTableRequest) SetOpUserId(v string) *OfflineSummaryTableRequest {
	s.OpUserId = &v
	return s
}

func (s *OfflineSummaryTableRequest) SetProjectId(v int64) *OfflineSummaryTableRequest {
	s.ProjectId = &v
	return s
}

func (s *OfflineSummaryTableRequest) Validate() error {
	return dara.Validate(s)
}
