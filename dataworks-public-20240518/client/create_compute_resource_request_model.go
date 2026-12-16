// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateComputeResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConnectionProperties(v string) *CreateComputeResourceRequest
	GetConnectionProperties() *string
	SetConnectionPropertiesMode(v string) *CreateComputeResourceRequest
	GetConnectionPropertiesMode() *string
	SetDescription(v string) *CreateComputeResourceRequest
	GetDescription() *string
	SetName(v string) *CreateComputeResourceRequest
	GetName() *string
	SetProjectId(v int64) *CreateComputeResourceRequest
	GetProjectId() *int64
	SetType(v string) *CreateComputeResourceRequest
	GetType() *string
}

type CreateComputeResourceRequest struct {
	// The JSON string for connection configurations. JSON properties use lower camel case and correspond to the Type and ConnectionPropertiesMode parameters. The required envType property specifies the development environment Dev or the production environment Prod. Specify a valid instance or project identifier that the calling identity has permissions to access. The backend reads the configurations of the instance or project.
	//
	// When using the Hologres instance mode in Alibaba Cloud public cloud, you must also specify regionId, instanceId, database, and authType. For example, if you use the same account, you can use Executor for the development environment and PrimaryAccount for the production environment. If you select SubAccount for the production environment, you must also specify authIdentity. If you enable securityProtocol=authTypeSsl, you must specify sslMode=require.
	//
	// When using the MaxCompute URL mode, specify project, regionId, endpointMode, and authType. For StarRocks, the instance mode uses regionId, instanceId, and instanceType, while the URL mode uses the connection endpoint. For the complete list of fields, refer to the configuration requirements of the corresponding compute engine.
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	//   "envType": "Prod",
	//
	//   "regionId": "cn-beijing",
	//
	//   "instanceId": "hgprecn-cn-x0r3oun4k001",
	//
	//   "database": "testdb",
	//
	//   "authType": "PrimaryAccount",
	//
	//   "securityProtocol": "authTypeNone"
	//
	// }
	ConnectionProperties *string `json:"ConnectionProperties,omitempty" xml:"ConnectionProperties,omitempty"`
	// The connection configuration mode of the compute resource. Select a mode based on the Type parameter. Common combinations in Alibaba Cloud public cloud are InstanceMode for hologres, UrlMode for odps, and InstanceMode or UrlMode for starrocks. After selecting a mode, configure the ConnectionProperties parameter accordingly.
	//
	// This parameter is required.
	//
	// example:
	//
	// InstanceMode
	ConnectionPropertiesMode *string `json:"ConnectionPropertiesMode,omitempty" xml:"ConnectionPropertiesMode,omitempty"`
	// The description of the compute resource. The description can be up to 3,000 characters in length.
	//
	// example:
	//
	// demo_holo_cs
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the compute resource. The name can contain letters, digits, and underscores (_), and cannot start with a digit or an underscore. It can be up to 255 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// demo_holo_cs
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the DataWorks workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The type of the compute engine to bind. Common valid values include hologres for Hologres, odps for MaxCompute, and starrocks for StarRocks. The Type parameter determines the available ConnectionPropertiesMode and the corresponding connection properties.
	//
	// This parameter is required.
	//
	// example:
	//
	// hologres
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateComputeResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateComputeResourceRequest) GoString() string {
	return s.String()
}

func (s *CreateComputeResourceRequest) GetConnectionProperties() *string {
	return s.ConnectionProperties
}

func (s *CreateComputeResourceRequest) GetConnectionPropertiesMode() *string {
	return s.ConnectionPropertiesMode
}

func (s *CreateComputeResourceRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateComputeResourceRequest) GetName() *string {
	return s.Name
}

func (s *CreateComputeResourceRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateComputeResourceRequest) GetType() *string {
	return s.Type
}

func (s *CreateComputeResourceRequest) SetConnectionProperties(v string) *CreateComputeResourceRequest {
	s.ConnectionProperties = &v
	return s
}

func (s *CreateComputeResourceRequest) SetConnectionPropertiesMode(v string) *CreateComputeResourceRequest {
	s.ConnectionPropertiesMode = &v
	return s
}

func (s *CreateComputeResourceRequest) SetDescription(v string) *CreateComputeResourceRequest {
	s.Description = &v
	return s
}

func (s *CreateComputeResourceRequest) SetName(v string) *CreateComputeResourceRequest {
	s.Name = &v
	return s
}

func (s *CreateComputeResourceRequest) SetProjectId(v int64) *CreateComputeResourceRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateComputeResourceRequest) SetType(v string) *CreateComputeResourceRequest {
	s.Type = &v
	return s
}

func (s *CreateComputeResourceRequest) Validate() error {
	return dara.Validate(s)
}
