// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetDataSourceTablesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v int64) *BatchGetDataSourceTablesShrinkRequest
	GetDataSourceId() *int64
	SetProjectId(v int64) *BatchGetDataSourceTablesShrinkRequest
	GetProjectId() *int64
	SetResourceGroupId(v string) *BatchGetDataSourceTablesShrinkRequest
	GetResourceGroupId() *string
	SetTablesShrink(v string) *BatchGetDataSourceTablesShrinkRequest
	GetTablesShrink() *string
}

type BatchGetDataSourceTablesShrinkRequest struct {
	// The ID of the data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// 144544
	DataSourceId *int64 `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The ID of the DataWorks workspace. You can click the wrench icon in the upper-right corner of the page to go to the workspace management page and view the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10001
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The unique identifier of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// Serverless_res_group_123456789012345_9876543210****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The table query conditions. Some data source types such as MySQL, Hologres, and MaxCompute support batch queries, with a maximum of 100 tables per batch. Some data source types support only single-table queries.
	TablesShrink *string `json:"Tables,omitempty" xml:"Tables,omitempty"`
}

func (s BatchGetDataSourceTablesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesShrinkRequest) GetDataSourceId() *int64 {
	return s.DataSourceId
}

func (s *BatchGetDataSourceTablesShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *BatchGetDataSourceTablesShrinkRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *BatchGetDataSourceTablesShrinkRequest) GetTablesShrink() *string {
	return s.TablesShrink
}

func (s *BatchGetDataSourceTablesShrinkRequest) SetDataSourceId(v int64) *BatchGetDataSourceTablesShrinkRequest {
	s.DataSourceId = &v
	return s
}

func (s *BatchGetDataSourceTablesShrinkRequest) SetProjectId(v int64) *BatchGetDataSourceTablesShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *BatchGetDataSourceTablesShrinkRequest) SetResourceGroupId(v string) *BatchGetDataSourceTablesShrinkRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *BatchGetDataSourceTablesShrinkRequest) SetTablesShrink(v string) *BatchGetDataSourceTablesShrinkRequest {
	s.TablesShrink = &v
	return s
}

func (s *BatchGetDataSourceTablesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
