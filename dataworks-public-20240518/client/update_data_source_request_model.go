// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConnectionProperties(v string) *UpdateDataSourceRequest
	GetConnectionProperties() *string
	SetConnectionPropertiesMode(v string) *UpdateDataSourceRequest
	GetConnectionPropertiesMode() *string
	SetDescription(v string) *UpdateDataSourceRequest
	GetDescription() *string
	SetId(v int64) *UpdateDataSourceRequest
	GetId() *int64
	SetProjectId(v int64) *UpdateDataSourceRequest
	GetProjectId() *int64
}

type UpdateDataSourceRequest struct {
	// The connection configurations of the data source. Pass a JSON string. You must specify `envType`, which must be consistent with the current environment of the data source. Specify other fields based on the data source type and connection mode. For more information, see [Connection properties of data sources](https://www.alibabacloud.com/help/en/dataworks/developer-reference/data-source-connection-information-connectionproperties/).
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	//   "envType": "Dev",
	//
	//   "regionId": "cn-beijing",
	//
	//   "instanceId": "hgprecn-cn-x0r3oun4k001",
	//
	//   "database": "testdb",
	//
	//   "securityProtocol": "authTypeNone",
	//
	//   "authType": "Executor"
	//
	// }
	ConnectionProperties *string `json:"ConnectionProperties,omitempty" xml:"ConnectionProperties,omitempty"`
	// The connection configuration mode. If this parameter is not specified, the current mode of the data source is used. Example: Instance mode for Hologres over the Internet.
	//
	// example:
	//
	// InstanceMode
	ConnectionPropertiesMode *string `json:"ConnectionPropertiesMode,omitempty" xml:"ConnectionPropertiesMode,omitempty"`
	// The description of the data source. The description can be up to 3,000 characters in length.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the data source to be updated. Call the [ListDataSources](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListDataSources) operation and obtain the data source ID for the corresponding environment from `PagingInfo.DataSources[].DataSource[].Id`.
	//
	// This parameter is required.
	//
	// example:
	//
	// 16033
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the DataWorks workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5678
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateDataSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataSourceRequest) GoString() string {
	return s.String()
}

func (s *UpdateDataSourceRequest) GetConnectionProperties() *string {
	return s.ConnectionProperties
}

func (s *UpdateDataSourceRequest) GetConnectionPropertiesMode() *string {
	return s.ConnectionPropertiesMode
}

func (s *UpdateDataSourceRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateDataSourceRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateDataSourceRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDataSourceRequest) SetConnectionProperties(v string) *UpdateDataSourceRequest {
	s.ConnectionProperties = &v
	return s
}

func (s *UpdateDataSourceRequest) SetConnectionPropertiesMode(v string) *UpdateDataSourceRequest {
	s.ConnectionPropertiesMode = &v
	return s
}

func (s *UpdateDataSourceRequest) SetDescription(v string) *UpdateDataSourceRequest {
	s.Description = &v
	return s
}

func (s *UpdateDataSourceRequest) SetId(v int64) *UpdateDataSourceRequest {
	s.Id = &v
	return s
}

func (s *UpdateDataSourceRequest) SetProjectId(v int64) *UpdateDataSourceRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDataSourceRequest) Validate() error {
	return dara.Validate(s)
}
