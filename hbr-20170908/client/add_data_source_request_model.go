// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDataSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *AddDataSourceRequest
	GetClusterId() *string
	SetConnectionInfo(v string) *AddDataSourceRequest
	GetConnectionInfo() *string
	SetCredential(v string) *AddDataSourceRequest
	GetCredential() *string
	SetDataSourceName(v string) *AddDataSourceRequest
	GetDataSourceName() *string
	SetDataSourceType(v string) *AddDataSourceRequest
	GetDataSourceType() *string
	SetExclude(v string) *AddDataSourceRequest
	GetExclude() *string
	SetInclude(v string) *AddDataSourceRequest
	GetInclude() *string
	SetIndexLevel(v string) *AddDataSourceRequest
	GetIndexLevel() *string
	SetOptions(v string) *AddDataSourceRequest
	GetOptions() *string
	SetPath(v []*string) *AddDataSourceRequest
	GetPath() []*string
	SetSchedule(v string) *AddDataSourceRequest
	GetSchedule() *string
	SetSpeedLimit(v string) *AddDataSourceRequest
	GetSpeedLimit() *string
}

type AddDataSourceRequest struct {
	// The ID of the client group used to access the data source.
	//
	// example:
	//
	// cl-0004i0nlngorvgjpl7ck
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The connection information of the data source, which describes how to access the data source. Examples:
	//
	// - On-premises NAS data source:
	//
	// {
	//
	//     "dataServerAddresses": [
	//
	//         {
	//
	//             "host": "123.123.123.123",
	//
	//             "port": "8080"
	//
	//         }
	//
	//     ],
	//
	//     "sharePath": "/share",
	//
	//     "mountOptions": "vers=3",
	//
	//     "fileSystemType": "nfs"
	//
	// }
	//
	// - CPFS for AI data source:
	//
	// {"vpcMountTarget":"cpfs-010wn\*\*\*wy-vpc-ta\*\*\*8.cn-shanghai.cpfs.aliyuncs.com","sharePath":"/"}
	//
	// - Other large-scale file system data source:
	//
	// {"path":"/mnt"}
	//
	// example:
	//
	// {
	//
	//     "dataServerAddresses": [
	//
	//         {
	//
	//             "host": "123.123.123.123",
	//
	//             "port": "8080"
	//
	//         }
	//
	//     ],
	//
	//     "sharePath": "/share",
	//
	//     "mountOptions": "vers=3",
	//
	//     "fileSystemType": "nfs"
	//
	// }
	ConnectionInfo *string `json:"ConnectionInfo,omitempty" xml:"ConnectionInfo,omitempty"`
	// The access credential for the data source. This parameter is required for on-premises NAS data sources that use the SMB protocol, OSS protocol-compatible data sources, and S3 protocol-compatible data sources. Examples:
	//
	// - On-premises NAS data source (SMB protocol):
	//
	// {
	//
	//     "mountUsername": "\*\*\*\*\*",
	//
	//     "mountPassword": "\*\*\*\*\*"
	//
	// }
	//
	// - OSS protocol-compatible data source or S3 protocol-compatible data source:
	//
	// {
	//
	//     "accessKeyId": "\*\*\*\*\*",
	//
	//     "accessKeySecret": "\*\*\*\*\*"
	//
	// }
	//
	// example:
	//
	// {
	//
	//     "mountUsername": "*****",
	//
	//     "mountPassword": "*****"
	//
	// }
	Credential *string `json:"Credential,omitempty" xml:"Credential,omitempty"`
	// The name of the data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyLocalNas
	DataSourceName *string `json:"DataSourceName,omitempty" xml:"DataSourceName,omitempty"`
	// The type of the data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// COMMON_NAS
	DataSourceType *string `json:"DataSourceType,omitempty" xml:"DataSourceType,omitempty"`
	// The filter that specifies the files to be excluded. This parameter is used only for data source analysis in the archiving feature. Do not use this parameter in other scenarios.
	//
	// example:
	//
	// ["/home/alice/log"]
	Exclude *string `json:"Exclude,omitempty" xml:"Exclude,omitempty"`
	// The filter that specifies the files to be included. This parameter is used only for data source analysis in the archiving feature. Do not use this parameter in other scenarios.
	//
	// example:
	//
	// ["/home/alice", "/home/bob"]
	Include *string `json:"Include,omitempty" xml:"Include,omitempty"`
	// The index level. This parameter is used only for data source analysis in the archiving feature. Do not use this parameter in other scenarios. Valid values:
	//
	// - OFF: No index is created.
	//
	// - META: metadata index
	//
	// - ALL: full-text index (deprecated)
	//
	// example:
	//
	// META
	IndexLevel *string `json:"IndexLevel,omitempty" xml:"IndexLevel,omitempty"`
	// The data source analysis options. This parameter is used only for data source analysis in the archiving feature. Do not use this parameter in other scenarios.
	//
	// example:
	//
	// {}
	Options *string `json:"Options,omitempty" xml:"Options,omitempty"`
	// The list of paths for data source analysis. This parameter is used only for data source analysis in the archiving feature. Do not use this parameter in other scenarios.
	Path []*string `json:"Path,omitempty" xml:"Path,omitempty" type:"Repeated"`
	// The execution cycle. This parameter is used only for data source analysis in the archiving feature. Do not use this parameter in other scenarios. Format: I{startTime}{interval}. This indicates that a task is executed at an interval of {interval} starting from {startTime}. startTime: the start time, which is a UNIX timestamp in seconds. interval: an ISO 8601 time interval. For example, PT1H indicates an interval of one hour, and P1D indicates an interval of one day.
	//
	// example:
	//
	// I|1729493847|P1D
	Schedule *string `json:"Schedule,omitempty" xml:"Schedule,omitempty"`
	// The throttling limit. This parameter is used only for data source analysis in the archiving feature. Do not use this parameter in other scenarios.
	//
	// example:
	//
	// 6:21:10240
	SpeedLimit *string `json:"SpeedLimit,omitempty" xml:"SpeedLimit,omitempty"`
}

func (s AddDataSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s AddDataSourceRequest) GoString() string {
	return s.String()
}

func (s *AddDataSourceRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *AddDataSourceRequest) GetConnectionInfo() *string {
	return s.ConnectionInfo
}

func (s *AddDataSourceRequest) GetCredential() *string {
	return s.Credential
}

func (s *AddDataSourceRequest) GetDataSourceName() *string {
	return s.DataSourceName
}

func (s *AddDataSourceRequest) GetDataSourceType() *string {
	return s.DataSourceType
}

func (s *AddDataSourceRequest) GetExclude() *string {
	return s.Exclude
}

func (s *AddDataSourceRequest) GetInclude() *string {
	return s.Include
}

func (s *AddDataSourceRequest) GetIndexLevel() *string {
	return s.IndexLevel
}

func (s *AddDataSourceRequest) GetOptions() *string {
	return s.Options
}

func (s *AddDataSourceRequest) GetPath() []*string {
	return s.Path
}

func (s *AddDataSourceRequest) GetSchedule() *string {
	return s.Schedule
}

func (s *AddDataSourceRequest) GetSpeedLimit() *string {
	return s.SpeedLimit
}

func (s *AddDataSourceRequest) SetClusterId(v string) *AddDataSourceRequest {
	s.ClusterId = &v
	return s
}

func (s *AddDataSourceRequest) SetConnectionInfo(v string) *AddDataSourceRequest {
	s.ConnectionInfo = &v
	return s
}

func (s *AddDataSourceRequest) SetCredential(v string) *AddDataSourceRequest {
	s.Credential = &v
	return s
}

func (s *AddDataSourceRequest) SetDataSourceName(v string) *AddDataSourceRequest {
	s.DataSourceName = &v
	return s
}

func (s *AddDataSourceRequest) SetDataSourceType(v string) *AddDataSourceRequest {
	s.DataSourceType = &v
	return s
}

func (s *AddDataSourceRequest) SetExclude(v string) *AddDataSourceRequest {
	s.Exclude = &v
	return s
}

func (s *AddDataSourceRequest) SetInclude(v string) *AddDataSourceRequest {
	s.Include = &v
	return s
}

func (s *AddDataSourceRequest) SetIndexLevel(v string) *AddDataSourceRequest {
	s.IndexLevel = &v
	return s
}

func (s *AddDataSourceRequest) SetOptions(v string) *AddDataSourceRequest {
	s.Options = &v
	return s
}

func (s *AddDataSourceRequest) SetPath(v []*string) *AddDataSourceRequest {
	s.Path = v
	return s
}

func (s *AddDataSourceRequest) SetSchedule(v string) *AddDataSourceRequest {
	s.Schedule = &v
	return s
}

func (s *AddDataSourceRequest) SetSpeedLimit(v string) *AddDataSourceRequest {
	s.SpeedLimit = &v
	return s
}

func (s *AddDataSourceRequest) Validate() error {
	return dara.Validate(s)
}
