// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAsyncExportInventoryKnowledgeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v int64) *AsyncExportInventoryKnowledgeRequest
	GetJobId() *int64
	SetQuery(v string) *AsyncExportInventoryKnowledgeRequest
	GetQuery() *string
	SetShowType(v string) *AsyncExportInventoryKnowledgeRequest
	GetShowType() *string
	SetSortBy(v string) *AsyncExportInventoryKnowledgeRequest
	GetSortBy() *string
	SetSortOrder(v string) *AsyncExportInventoryKnowledgeRequest
	GetSortOrder() *string
}

type AsyncExportInventoryKnowledgeRequest struct {
	// The ID of the inventory task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1001
	JobId *int64 `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The search keyword used for fuzzy matching of knowledge content.
	//
	// example:
	//
	// Order
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The filter for knowledge display types, such as TABLE, COLUMN, SQL, SEG, LINEAGE, and TERM.
	//
	// example:
	//
	// TABLE
	ShowType *string `json:"ShowType,omitempty" xml:"ShowType,omitempty"`
	// The field used for sorting. Valid values: confidence and entityId. Default value: confidence.
	//
	// example:
	//
	// confidence
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The sort order. Valid values: asc for ascending order and desc for descending order. Default value: desc.
	//
	// example:
	//
	// desc
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s AsyncExportInventoryKnowledgeRequest) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryKnowledgeRequest) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryKnowledgeRequest) GetJobId() *int64 {
	return s.JobId
}

func (s *AsyncExportInventoryKnowledgeRequest) GetQuery() *string {
	return s.Query
}

func (s *AsyncExportInventoryKnowledgeRequest) GetShowType() *string {
	return s.ShowType
}

func (s *AsyncExportInventoryKnowledgeRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *AsyncExportInventoryKnowledgeRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *AsyncExportInventoryKnowledgeRequest) SetJobId(v int64) *AsyncExportInventoryKnowledgeRequest {
	s.JobId = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeRequest) SetQuery(v string) *AsyncExportInventoryKnowledgeRequest {
	s.Query = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeRequest) SetShowType(v string) *AsyncExportInventoryKnowledgeRequest {
	s.ShowType = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeRequest) SetSortBy(v string) *AsyncExportInventoryKnowledgeRequest {
	s.SortBy = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeRequest) SetSortOrder(v string) *AsyncExportInventoryKnowledgeRequest {
	s.SortOrder = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeRequest) Validate() error {
	return dara.Validate(s)
}
