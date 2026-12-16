// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneDataSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloneDataSourceName(v string) *CloneDataSourceRequest
	GetCloneDataSourceName() *string
	SetId(v int64) *CloneDataSourceRequest
	GetId() *int64
}

type CloneDataSourceRequest struct {
	// The name of the new data source. The name can contain letters, digits, and underscores (_), must start with a letter, and can be up to 60 characters in length. The name must be unique within the workspace and environment of the source data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// demo_holo_datasource
	CloneDataSourceName *string `json:"CloneDataSourceName,omitempty" xml:"CloneDataSourceName,omitempty"`
	// The ID of the data source to clone. Call the [ListDataSources](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListDataSources) operation and select the data source ID for the corresponding environment from `PagingInfo.DataSources[].DataSource[].Id`.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1603612
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s CloneDataSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s CloneDataSourceRequest) GoString() string {
	return s.String()
}

func (s *CloneDataSourceRequest) GetCloneDataSourceName() *string {
	return s.CloneDataSourceName
}

func (s *CloneDataSourceRequest) GetId() *int64 {
	return s.Id
}

func (s *CloneDataSourceRequest) SetCloneDataSourceName(v string) *CloneDataSourceRequest {
	s.CloneDataSourceName = &v
	return s
}

func (s *CloneDataSourceRequest) SetId(v int64) *CloneDataSourceRequest {
	s.Id = &v
	return s
}

func (s *CloneDataSourceRequest) Validate() error {
	return dara.Validate(s)
}
