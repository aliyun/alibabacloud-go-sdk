// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataSourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListDataSourcesResponseBodyPagingInfo) *ListDataSourcesResponseBody
	GetPagingInfo() *ListDataSourcesResponseBodyPagingInfo
	SetRequestId(v string) *ListDataSourcesResponseBody
	GetRequestId() *string
}

type ListDataSourcesResponseBody struct {
	// The pagination information.
	PagingInfo *ListDataSourcesResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 7BE1433F-6D55-5D86-9344-CA6F7DD19B13
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListDataSourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourcesResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataSourcesResponseBody) GetPagingInfo() *ListDataSourcesResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListDataSourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataSourcesResponseBody) SetPagingInfo(v *ListDataSourcesResponseBodyPagingInfo) *ListDataSourcesResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListDataSourcesResponseBody) SetRequestId(v string) *ListDataSourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataSourcesResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDataSourcesResponseBodyPagingInfo struct {
	// The data sources. Each element is a data source group that contains the information about the data source in the development environment (if available) and the production environment.
	DataSources []*ListDataSourcesResponseBodyPagingInfoDataSources `json:"DataSources,omitempty" xml:"DataSources,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 131
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDataSourcesResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourcesResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListDataSourcesResponseBodyPagingInfo) GetDataSources() []*ListDataSourcesResponseBodyPagingInfoDataSources {
	return s.DataSources
}

func (s *ListDataSourcesResponseBodyPagingInfo) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDataSourcesResponseBodyPagingInfo) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDataSourcesResponseBodyPagingInfo) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListDataSourcesResponseBodyPagingInfo) SetDataSources(v []*ListDataSourcesResponseBodyPagingInfoDataSources) *ListDataSourcesResponseBodyPagingInfo {
	s.DataSources = v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfo) SetPageNumber(v int64) *ListDataSourcesResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfo) SetPageSize(v int64) *ListDataSourcesResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfo) SetTotalCount(v int64) *ListDataSourcesResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfo) Validate() error {
	if s.DataSources != nil {
		for _, item := range s.DataSources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataSourcesResponseBodyPagingInfoDataSources struct {
	// The data sources in each environment under the data source group. When you call the API operation to query details, update, or delete a data source, use the `Id` of the entry in the corresponding environment.
	DataSource []*ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource `json:"DataSource,omitempty" xml:"DataSource,omitempty" type:"Repeated"`
	// The name of the data source.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The type of the data source.
	//
	// example:
	//
	// hologres
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListDataSourcesResponseBodyPagingInfoDataSources) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourcesResponseBodyPagingInfoDataSources) GoString() string {
	return s.String()
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSources) GetDataSource() []*ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	return s.DataSource
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSources) GetName() *string {
	return s.Name
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSources) GetType() *string {
	return s.Type
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSources) SetDataSource(v []*ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) *ListDataSourcesResponseBodyPagingInfoDataSources {
	s.DataSource = v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSources) SetName(v string) *ListDataSourcesResponseBodyPagingInfoDataSources {
	s.Name = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSources) SetType(v string) *ListDataSourcesResponseBodyPagingInfoDataSources {
	s.Type = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSources) Validate() error {
	if s.DataSource != nil {
		for _, item := range s.DataSource {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource struct {
	// The detailed connection configuration of the data source, including the endpoint, access identity, and environment context. The environment type (envType) is a member property of this object. Valid values:
	//
	// - Dev: development environment.
	//
	// - Prod: production environment.
	//
	// Data sources of different types have different property specifications in different configuration patterns (ConnectionPropertiesMode). For more information, see [ConnectionProperties](https://help.aliyun.com/document_detail/2852465.html).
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
	ConnectionProperties interface{} `json:"ConnectionProperties,omitempty" xml:"ConnectionProperties,omitempty"`
	// The category in which the data source is added. Different types have different subtypes, which correspond to different parameter constraints. Examples:
	//
	// - InstanceMode: instance mode.
	//
	// - UrlMode: connection string mode.
	//
	// example:
	//
	// InstanceMode
	ConnectionPropertiesMode *string `json:"ConnectionPropertiesMode,omitempty" xml:"ConnectionPropertiesMode,omitempty"`
	// The time when the data source was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1648711113000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The ID of the user who created the data source.
	//
	// example:
	//
	// 1624387842781448
	CreateUser *string `json:"CreateUser,omitempty" xml:"CreateUser,omitempty"`
	// The description of the data source.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the data source, which is the unique identifier of the data source.
	//
	// example:
	//
	// 16035
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the data source was last modified. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1648711113000
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The ID of the user who last modified the data source.
	//
	// example:
	//
	// 1624387842781448
	ModifyUser *string `json:"ModifyUser,omitempty" xml:"ModifyUser,omitempty"`
	// The unique business key of the data source. For example, the format for Hologres is `${tenantOwnerId}:${regionId}:${type}:${instanceId}:${database}`.
	//
	// example:
	//
	// 1107550004253538:cn-beijing:holo:hgprecn-cn-x0r3oun4k001:testdb
	QualifiedName *string `json:"QualifiedName,omitempty" xml:"QualifiedName,omitempty"`
}

func (s ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GoString() string {
	return s.String()
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetConnectionProperties() interface{} {
	return s.ConnectionProperties
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetConnectionPropertiesMode() *string {
	return s.ConnectionPropertiesMode
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetCreateUser() *string {
	return s.CreateUser
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetDescription() *string {
	return s.Description
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetId() *int64 {
	return s.Id
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetModifyUser() *string {
	return s.ModifyUser
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) GetQualifiedName() *string {
	return s.QualifiedName
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetConnectionProperties(v interface{}) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.ConnectionProperties = v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetConnectionPropertiesMode(v string) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.ConnectionPropertiesMode = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetCreateTime(v int64) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.CreateTime = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetCreateUser(v string) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.CreateUser = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetDescription(v string) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.Description = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetId(v int64) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.Id = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetModifyTime(v int64) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.ModifyTime = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetModifyUser(v string) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.ModifyUser = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) SetQualifiedName(v string) *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource {
	s.QualifiedName = &v
	return s
}

func (s *ListDataSourcesResponseBodyPagingInfoDataSourcesDataSource) Validate() error {
	return dara.Validate(s)
}
