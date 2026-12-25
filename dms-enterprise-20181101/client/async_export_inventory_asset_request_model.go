// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAsyncExportInventoryAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v int64) *AsyncExportInventoryAssetRequest
	GetJobId() *int64
	SetQuery(v string) *AsyncExportInventoryAssetRequest
	GetQuery() *string
	SetSortBy(v string) *AsyncExportInventoryAssetRequest
	GetSortBy() *string
	SetSortOrder(v string) *AsyncExportInventoryAssetRequest
	GetSortOrder() *string
}

type AsyncExportInventoryAssetRequest struct {
	// The ID of the inventory task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1001
	JobId *int64 `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The search keyword used for fuzzy matching of asset information such as table names.
	//
	// example:
	//
	// order
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The field by which to sort the results. Valid values: confidence and entityId. Default value: confidence.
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

func (s AsyncExportInventoryAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryAssetRequest) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryAssetRequest) GetJobId() *int64 {
	return s.JobId
}

func (s *AsyncExportInventoryAssetRequest) GetQuery() *string {
	return s.Query
}

func (s *AsyncExportInventoryAssetRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *AsyncExportInventoryAssetRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *AsyncExportInventoryAssetRequest) SetJobId(v int64) *AsyncExportInventoryAssetRequest {
	s.JobId = &v
	return s
}

func (s *AsyncExportInventoryAssetRequest) SetQuery(v string) *AsyncExportInventoryAssetRequest {
	s.Query = &v
	return s
}

func (s *AsyncExportInventoryAssetRequest) SetSortBy(v string) *AsyncExportInventoryAssetRequest {
	s.SortBy = &v
	return s
}

func (s *AsyncExportInventoryAssetRequest) SetSortOrder(v string) *AsyncExportInventoryAssetRequest {
	s.SortOrder = &v
	return s
}

func (s *AsyncExportInventoryAssetRequest) Validate() error {
	return dara.Validate(s)
}
