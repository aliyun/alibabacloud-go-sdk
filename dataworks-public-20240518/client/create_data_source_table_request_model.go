// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataSourceTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v int64) *CreateDataSourceTableRequest
	GetDataSourceId() *int64
	SetDdl(v string) *CreateDataSourceTableRequest
	GetDdl() *string
	SetProjectId(v int64) *CreateDataSourceTableRequest
	GetProjectId() *int64
	SetResourceGroupId(v string) *CreateDataSourceTableRequest
	GetResourceGroupId() *string
}

type CreateDataSourceTableRequest struct {
	// The ID of the data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// 144544
	DataSourceId *int64 `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The DDL statement for creating the table.
	//
	// This parameter is required.
	//
	// example:
	//
	// Create Table ...
	Ddl *string `json:"Ddl,omitempty" xml:"Ddl,omitempty"`
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the workspace configuration page to obtain the workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The unique identifier of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// Serverless_res_group_123456789012345_9876543210****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s CreateDataSourceTableRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDataSourceTableRequest) GoString() string {
	return s.String()
}

func (s *CreateDataSourceTableRequest) GetDataSourceId() *int64 {
	return s.DataSourceId
}

func (s *CreateDataSourceTableRequest) GetDdl() *string {
	return s.Ddl
}

func (s *CreateDataSourceTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateDataSourceTableRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateDataSourceTableRequest) SetDataSourceId(v int64) *CreateDataSourceTableRequest {
	s.DataSourceId = &v
	return s
}

func (s *CreateDataSourceTableRequest) SetDdl(v string) *CreateDataSourceTableRequest {
	s.Ddl = &v
	return s
}

func (s *CreateDataSourceTableRequest) SetProjectId(v int64) *CreateDataSourceTableRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateDataSourceTableRequest) SetResourceGroupId(v string) *CreateDataSourceTableRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateDataSourceTableRequest) Validate() error {
	return dara.Validate(s)
}
