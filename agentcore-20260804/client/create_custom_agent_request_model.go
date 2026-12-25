// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateCustomAgentRequestBody) *CreateCustomAgentRequest
	GetBody() *CreateCustomAgentRequestBody
	SetClientToken(v string) *CreateCustomAgentRequest
	GetClientToken() *string
}

type CreateCustomAgentRequest struct {
	// The JSON configuration of the custom code or image agent. You must specify name, artifact, roleArn, and runtime.
	Body *CreateCustomAgentRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The idempotency token passed as a query parameter. Required when explicitly submitting customImage or container.type=custom. Optional for ACR image and code package submissions. The token must be 1 to 128 characters in length and can contain letters, digits, periods, underscores, colons, and hyphens. Reuse the same token for retries of the same submission. Using the same token with different parameters will be rejected.
	//
	// example:
	//
	// custom-agent-request-20261010-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateCustomAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequest) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequest) GetBody() *CreateCustomAgentRequestBody {
	return s.Body
}

func (s *CreateCustomAgentRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateCustomAgentRequest) SetBody(v *CreateCustomAgentRequestBody) *CreateCustomAgentRequest {
	s.Body = v
	return s
}

func (s *CreateCustomAgentRequest) SetClientToken(v string) *CreateCustomAgentRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateCustomAgentRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBody struct {
	// The inbound access mode.
	//
	// example:
	//
	// API_KEY
	AccessMode *string `json:"accessMode,omitempty" xml:"accessMode,omitempty"`
	// The user access scope.
	//
	// example:
	//
	// ALL
	AccessScope *string `json:"accessScope,omitempty" xml:"accessScope,omitempty"`
	// The NAS storage mount configuration. Currently supports the AgenticFS type, which is used to mount file directories in access points to agent runtime instances. The AgenticFS directory mount list. The total number of items with ossMounts cannot exceed 10. If omitted or set to [] during creation, no mounts exist. If omitted during an update, the original value is retained. If set to [], the list is cleared. Null is not accepted.
	AgenticFsMounts []*CreateCustomAgentRequestBodyAgenticFsMounts `json:"agenticFsMounts,omitempty" xml:"agenticFsMounts,omitempty" type:"Repeated"`
	// The deployment artifact configuration. You must specify the service listening port in the port parameter and choose either code or container as the deployment method.
	//
	// This parameter is required.
	Artifact *CreateCustomAgentRequestBodyArtifact `json:"artifact,omitempty" xml:"artifact,omitempty" type:"Struct"`
	// The custom image source. This parameter is required when artifact.container.type is set to custom and can be omitted for other sources.
	CustomImage *CreateCustomAgentRequestBodyCustomImage `json:"customImage,omitempty" xml:"customImage,omitempty" type:"Struct"`
	// Optional. For applicable runtime forms, submit the complete policy in the same request when creating the default endpoint. You must include the master switch, basic upper and lower limits, and the complete dynamicPolicy. For explicit watermarks, you must also specify minIdleSessions. The server saves the agent, default endpoint, and policy in a single creation request. If the request fails, no agent without a default endpoint is retained. If omitted, the existing creation behavior is used. You can modify it later by calling UpdateServiceEndpoint.
	DefaultEndpointElasticityPolicy *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy `json:"defaultEndpointElasticityPolicy,omitempty" xml:"defaultEndpointElasticityPolicy,omitempty" type:"Struct"`
	// The description of the agent purpose. A maximum of 1,024 characters are allowed after leading and trailing whitespaces are removed.
	//
	// example:
	//
	// A custom agent that provides conversation services
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The environment variable configuration passed to the agent runtime process.
	Environment *CreateCustomAgentRequestBodyEnvironment `json:"environment,omitempty" xml:"environment,omitempty" type:"Struct"`
	// The optional HTTP health check configuration. The port field is required when this object is provided. Unspecified fields use default values. Omitting this object during creation means no health check is configured. During an update, omitting this top-level field retains the original configuration, while passing null removes the health check.
	HealthCheck *CreateCustomAgentRequestBodyHealthCheck `json:"healthCheck,omitempty" xml:"healthCheck,omitempty" type:"Struct"`
	// The log delivery configuration for the agent. You can specify the Simple Log Service (SLS) project and Logstore. After a successful creation or update, verify that logs are delivered properly.
	Logging *CreateCustomAgentRequestBodyLogging `json:"logging,omitempty" xml:"logging,omitempty" type:"Struct"`
	// The name of the custom code or image agent. The length is 1 to 128 characters after leading and trailing spaces are removed. The name must be unique within the same workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-custom-agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network access configuration for the agent. If this object is provided, omitted access items are treated as allowed. The actual accessible scope is still restricted by the workspace network configuration. To retain the original restrictions during an update, specify both accessInternet and accessVpc.
	Network *CreateCustomAgentRequestBodyNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The high-code agent observability configuration.
	Observability *CreateCustomAgentRequestBodyObservability `json:"observability,omitempty" xml:"observability,omitempty" type:"Struct"`
	// The list of OSS directory mounts. The total number of items in this list and agenticFsMounts cannot exceed 10. The entire list is replaced during an update. Pass an empty array to clear the list.
	OssMounts []*CreateCustomAgentRequestBodyOssMounts `json:"ossMounts,omitempty" xml:"ossMounts,omitempty" type:"Repeated"`
	// The list of invocation protocols supported by the agent. Each item includes the protocol type and optional paths and headers. The entire list is replaced during an update.
	Protocol []*CreateCustomAgentRequestBodyProtocol `json:"protocol,omitempty" xml:"protocol,omitempty" type:"Repeated"`
	// The ARN of the RAM role used by the agent to access user cloud resources. The role must have the permissions to access the cloud resources.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/agentcore-runtime-role
	RoleArn *string `json:"roleArn,omitempty" xml:"roleArn,omitempty"`
	// The runtime configuration. You must specify both compute and sessionPolicy. Omitted fields in hpa use default values.
	//
	// This parameter is required.
	Runtime *CreateCustomAgentRequestBodyRuntime `json:"runtime,omitempty" xml:"runtime,omitempty" type:"Struct"`
	// If omitted during creation, the default value is false. Explicitly set to true or false. New contracts reject null and invalid types. Existing compatible endpoints are handled according to migration agreements.
	//
	// example:
	//
	// true
	UseImageCache *bool `json:"useImageCache,omitempty" xml:"useImageCache,omitempty"`
	// Default value: false. When set to true, the code package or custom image agent mounts the platform or private OSS configured for the current workspace during the first deployment.
	//
	// example:
	//
	// true
	WorkspaceStorageMountEnabled *bool `json:"workspaceStorageMountEnabled,omitempty" xml:"workspaceStorageMountEnabled,omitempty"`
}

func (s CreateCustomAgentRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBody) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBody) GetAccessMode() *string {
	return s.AccessMode
}

func (s *CreateCustomAgentRequestBody) GetAccessScope() *string {
	return s.AccessScope
}

func (s *CreateCustomAgentRequestBody) GetAgenticFsMounts() []*CreateCustomAgentRequestBodyAgenticFsMounts {
	return s.AgenticFsMounts
}

func (s *CreateCustomAgentRequestBody) GetArtifact() *CreateCustomAgentRequestBodyArtifact {
	return s.Artifact
}

func (s *CreateCustomAgentRequestBody) GetCustomImage() *CreateCustomAgentRequestBodyCustomImage {
	return s.CustomImage
}

func (s *CreateCustomAgentRequestBody) GetDefaultEndpointElasticityPolicy() *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy {
	return s.DefaultEndpointElasticityPolicy
}

func (s *CreateCustomAgentRequestBody) GetDescription() *string {
	return s.Description
}

func (s *CreateCustomAgentRequestBody) GetEnvironment() *CreateCustomAgentRequestBodyEnvironment {
	return s.Environment
}

func (s *CreateCustomAgentRequestBody) GetHealthCheck() *CreateCustomAgentRequestBodyHealthCheck {
	return s.HealthCheck
}

func (s *CreateCustomAgentRequestBody) GetLogging() *CreateCustomAgentRequestBodyLogging {
	return s.Logging
}

func (s *CreateCustomAgentRequestBody) GetName() *string {
	return s.Name
}

func (s *CreateCustomAgentRequestBody) GetNetwork() *CreateCustomAgentRequestBodyNetwork {
	return s.Network
}

func (s *CreateCustomAgentRequestBody) GetObservability() *CreateCustomAgentRequestBodyObservability {
	return s.Observability
}

func (s *CreateCustomAgentRequestBody) GetOssMounts() []*CreateCustomAgentRequestBodyOssMounts {
	return s.OssMounts
}

func (s *CreateCustomAgentRequestBody) GetProtocol() []*CreateCustomAgentRequestBodyProtocol {
	return s.Protocol
}

func (s *CreateCustomAgentRequestBody) GetRoleArn() *string {
	return s.RoleArn
}

func (s *CreateCustomAgentRequestBody) GetRuntime() *CreateCustomAgentRequestBodyRuntime {
	return s.Runtime
}

func (s *CreateCustomAgentRequestBody) GetUseImageCache() *bool {
	return s.UseImageCache
}

func (s *CreateCustomAgentRequestBody) GetWorkspaceStorageMountEnabled() *bool {
	return s.WorkspaceStorageMountEnabled
}

func (s *CreateCustomAgentRequestBody) SetAccessMode(v string) *CreateCustomAgentRequestBody {
	s.AccessMode = &v
	return s
}

func (s *CreateCustomAgentRequestBody) SetAccessScope(v string) *CreateCustomAgentRequestBody {
	s.AccessScope = &v
	return s
}

func (s *CreateCustomAgentRequestBody) SetAgenticFsMounts(v []*CreateCustomAgentRequestBodyAgenticFsMounts) *CreateCustomAgentRequestBody {
	s.AgenticFsMounts = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetArtifact(v *CreateCustomAgentRequestBodyArtifact) *CreateCustomAgentRequestBody {
	s.Artifact = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetCustomImage(v *CreateCustomAgentRequestBodyCustomImage) *CreateCustomAgentRequestBody {
	s.CustomImage = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetDefaultEndpointElasticityPolicy(v *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) *CreateCustomAgentRequestBody {
	s.DefaultEndpointElasticityPolicy = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetDescription(v string) *CreateCustomAgentRequestBody {
	s.Description = &v
	return s
}

func (s *CreateCustomAgentRequestBody) SetEnvironment(v *CreateCustomAgentRequestBodyEnvironment) *CreateCustomAgentRequestBody {
	s.Environment = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetHealthCheck(v *CreateCustomAgentRequestBodyHealthCheck) *CreateCustomAgentRequestBody {
	s.HealthCheck = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetLogging(v *CreateCustomAgentRequestBodyLogging) *CreateCustomAgentRequestBody {
	s.Logging = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetName(v string) *CreateCustomAgentRequestBody {
	s.Name = &v
	return s
}

func (s *CreateCustomAgentRequestBody) SetNetwork(v *CreateCustomAgentRequestBodyNetwork) *CreateCustomAgentRequestBody {
	s.Network = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetObservability(v *CreateCustomAgentRequestBodyObservability) *CreateCustomAgentRequestBody {
	s.Observability = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetOssMounts(v []*CreateCustomAgentRequestBodyOssMounts) *CreateCustomAgentRequestBody {
	s.OssMounts = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetProtocol(v []*CreateCustomAgentRequestBodyProtocol) *CreateCustomAgentRequestBody {
	s.Protocol = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetRoleArn(v string) *CreateCustomAgentRequestBody {
	s.RoleArn = &v
	return s
}

func (s *CreateCustomAgentRequestBody) SetRuntime(v *CreateCustomAgentRequestBodyRuntime) *CreateCustomAgentRequestBody {
	s.Runtime = v
	return s
}

func (s *CreateCustomAgentRequestBody) SetUseImageCache(v bool) *CreateCustomAgentRequestBody {
	s.UseImageCache = &v
	return s
}

func (s *CreateCustomAgentRequestBody) SetWorkspaceStorageMountEnabled(v bool) *CreateCustomAgentRequestBody {
	s.WorkspaceStorageMountEnabled = &v
	return s
}

func (s *CreateCustomAgentRequestBody) Validate() error {
	if s.AgenticFsMounts != nil {
		for _, item := range s.AgenticFsMounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Artifact != nil {
		if err := s.Artifact.Validate(); err != nil {
			return err
		}
	}
	if s.CustomImage != nil {
		if err := s.CustomImage.Validate(); err != nil {
			return err
		}
	}
	if s.DefaultEndpointElasticityPolicy != nil {
		if err := s.DefaultEndpointElasticityPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.Environment != nil {
		if err := s.Environment.Validate(); err != nil {
			return err
		}
	}
	if s.HealthCheck != nil {
		if err := s.HealthCheck.Validate(); err != nil {
			return err
		}
	}
	if s.Logging != nil {
		if err := s.Logging.Validate(); err != nil {
			return err
		}
	}
	if s.Network != nil {
		if err := s.Network.Validate(); err != nil {
			return err
		}
	}
	if s.Observability != nil {
		if err := s.Observability.Validate(); err != nil {
			return err
		}
	}
	if s.OssMounts != nil {
		for _, item := range s.OssMounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Protocol != nil {
		for _, item := range s.Protocol {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Runtime != nil {
		if err := s.Runtime.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyAgenticFsMounts struct {
	// The NAS access point ID. Optional. Provided in pairs with fileSystemId. Must correspond to the server. Used for edit echo and RAM authorization.
	//
	// example:
	//
	// ap-0123456789abcdef0
	AccessPointId *string `json:"accessPointId,omitempty" xml:"accessPointId,omitempty"`
	// The NAS file system ID. Optional. Provided in pairs with accessPointId. Must correspond to the server. Used for edit echo and RAM authorization.
	//
	// example:
	//
	// 0123456789
	FileSystemId *string `json:"fileSystemId,omitempty" xml:"fileSystemId,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets cannot be duplicated or form parent-child overrides, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/agenticfs/data
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The existing non-empty relative directory under the AccessPoint. Required for each mount item. Root directories, absolute paths, or parent directory jumps are not allowed.
	//
	// example:
	//
	// workspace/data
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether to mount as read-only. true indicates read-only, and false indicates read and write. If omitted, the default value is false.
	//
	// example:
	//
	// false
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
	// The AccessPoint domain name. Required for each mount item. Uses the DomainName from the NAS ListAccessPoints response. Does not include the protocol, port, or path.
	//
	// example:
	//
	// ap-0123456789abcdef0.0123456789-vlm36.cn-hangzhou.nas.aliyuncs.com
	Server *string `json:"server,omitempty" xml:"server,omitempty"`
}

func (s CreateCustomAgentRequestBodyAgenticFsMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyAgenticFsMounts) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) GetPath() *string {
	return s.Path
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) GetServer() *string {
	return s.Server
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) SetAccessPointId(v string) *CreateCustomAgentRequestBodyAgenticFsMounts {
	s.AccessPointId = &v
	return s
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) SetFileSystemId(v string) *CreateCustomAgentRequestBodyAgenticFsMounts {
	s.FileSystemId = &v
	return s
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) SetMountPath(v string) *CreateCustomAgentRequestBodyAgenticFsMounts {
	s.MountPath = &v
	return s
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) SetPath(v string) *CreateCustomAgentRequestBodyAgenticFsMounts {
	s.Path = &v
	return s
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) SetReadOnly(v bool) *CreateCustomAgentRequestBodyAgenticFsMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) SetServer(v string) *CreateCustomAgentRequestBodyAgenticFsMounts {
	s.Server = &v
	return s
}

func (s *CreateCustomAgentRequestBodyAgenticFsMounts) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyArtifact struct {
	// The code package deployment configuration. This parameter is mutually exclusive with container. You must provide sourceUri, languageRuntime, and entrypoint at the same time, and specify artifact.port. ZIP and TAR.GZ formats are supported. Dependencies must be included in the package by the caller.
	Code *CreateCustomAgentRequestBodyArtifactCode `json:"code,omitempty" xml:"code,omitempty" type:"Struct"`
	// The container image deployment configuration. This parameter is mutually exclusive with code. For Container Registry (ACR) sources, specify type=acr, instanceId, namespace, repo, and tag. For custom sources, specify type=custom and submit the complete customImage.
	Container *CreateCustomAgentRequestBodyArtifactContainer `json:"container,omitempty" xml:"container,omitempty" type:"Struct"`
	// The TCP port on which the agent service listens. Valid values: 1 to 65535.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
}

func (s CreateCustomAgentRequestBodyArtifact) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyArtifact) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyArtifact) GetCode() *CreateCustomAgentRequestBodyArtifactCode {
	return s.Code
}

func (s *CreateCustomAgentRequestBodyArtifact) GetContainer() *CreateCustomAgentRequestBodyArtifactContainer {
	return s.Container
}

func (s *CreateCustomAgentRequestBodyArtifact) GetPort() *int32 {
	return s.Port
}

func (s *CreateCustomAgentRequestBodyArtifact) SetCode(v *CreateCustomAgentRequestBodyArtifactCode) *CreateCustomAgentRequestBodyArtifact {
	s.Code = v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifact) SetContainer(v *CreateCustomAgentRequestBodyArtifactContainer) *CreateCustomAgentRequestBodyArtifact {
	s.Container = v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifact) SetPort(v int32) *CreateCustomAgentRequestBodyArtifact {
	s.Port = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifact) Validate() error {
	if s.Code != nil {
		if err := s.Code.Validate(); err != nil {
			return err
		}
	}
	if s.Container != nil {
		if err := s.Container.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyArtifactCode struct {
	// The startup command for the code package. This parameter is required in code package mode. The working directory is the root directory of the extracted code, which is /code. Example: python main.py. Quotes and escape characters are supported. Environment variables, pipes, and logical operations are not automatically expanded. For complex commands, use a script within the package.
	//
	// This parameter is required.
	//
	// example:
	//
	// python main.py
	Entrypoint *string `json:"entrypoint,omitempty" xml:"entrypoint,omitempty"`
	// The identifier of the code runtime environment, such as python3.12. When you create or switch the environment, use the identifier returned by ListAgentCodeRuntimes. The identifier is validated by the current version catalog and is not a fixed enum value.
	//
	// This parameter is required.
	//
	// example:
	//
	// python3.12
	LanguageRuntime *string `json:"languageRuntime,omitempty" xml:"languageRuntime,omitempty"`
	// The source URI of the code package. OSS URIs (oss://) or HTTPS object URLs of standard OSS public domain names (including OSS signed URLs) are supported. External sites, custom domain names, or extra authentication request headers are not supported. After a local upload, use the sourceUri returned by GetAgentCodePackageUploadUrl. The URI is re-validated and transferred during creation or update. After it is saved, a fixed oss:// URI of the platform is returned. You can reuse this fixed URI for regular updates.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://my-agent-bucket/packages/main.zip
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
}

func (s CreateCustomAgentRequestBodyArtifactCode) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyArtifactCode) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyArtifactCode) GetEntrypoint() *string {
	return s.Entrypoint
}

func (s *CreateCustomAgentRequestBodyArtifactCode) GetLanguageRuntime() *string {
	return s.LanguageRuntime
}

func (s *CreateCustomAgentRequestBodyArtifactCode) GetSourceUri() *string {
	return s.SourceUri
}

func (s *CreateCustomAgentRequestBodyArtifactCode) SetEntrypoint(v string) *CreateCustomAgentRequestBodyArtifactCode {
	s.Entrypoint = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactCode) SetLanguageRuntime(v string) *CreateCustomAgentRequestBodyArtifactCode {
	s.LanguageRuntime = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactCode) SetSourceUri(v string) *CreateCustomAgentRequestBodyArtifactCode {
	s.SourceUri = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactCode) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyArtifactContainer struct {
	// The account to which the ACR image belongs. By default, this parameter is processed as current. For cross-account access, use other.
	//
	// example:
	//
	// other
	AccountType *string `json:"accountType,omitempty" xml:"accountType,omitempty"`
	// The optional image startup command. If specified, it must be a non-empty string. If omitted, the default startup method of the image is used.
	//
	// example:
	//
	// python app.py
	Entrypoint *string `json:"entrypoint,omitempty" xml:"entrypoint,omitempty"`
	// The original image address for cross-account ACR. This parameter is required when the source is explicitly submitted. Specify registry/namespace/repo:tag or registry/namespace/repo@sha256:<64-character lowercase hexadecimal>. Omit the protocol prefix. Both address formats support direct pull and caching.
	//
	// example:
	//
	// registry.example.cn-hangzhou.cr.aliyuncs.com/team/agent:v1
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The ID of the ACR instance to which the image repository belongs. This parameter cannot be empty.
	//
	// example:
	//
	// cri-a1b2c3d4e5f6
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The namespace to which the ACR image repository belongs. This parameter cannot be empty.
	//
	// example:
	//
	// my-agent
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The name of the image repository in the ACR namespace. This parameter cannot be empty.
	//
	// example:
	//
	// chat-agent
	Repo *string `json:"repo,omitempty" xml:"repo,omitempty"`
	// The image tag used for deployment. This parameter cannot be empty. When you update the tag, you must also provide artifact.port and other required image fields.
	//
	// example:
	//
	// v1.0.0
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty"`
	// The image source type. A value of acr indicates an ACR image, and custom indicates a custom image source. For the configuration of the corresponding source, refer to the descriptions of artifact.container and customImage.
	//
	// This parameter is required.
	//
	// example:
	//
	// acr
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateCustomAgentRequestBodyArtifactContainer) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyArtifactContainer) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetAccountType() *string {
	return s.AccountType
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetEntrypoint() *string {
	return s.Entrypoint
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetImage() *string {
	return s.Image
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetRepo() *string {
	return s.Repo
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetTag() *string {
	return s.Tag
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetAccountType(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.AccountType = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetEntrypoint(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.Entrypoint = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetImage(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.Image = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetInstanceId(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.InstanceId = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetNamespace(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.Namespace = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetRepo(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.Repo = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetTag(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.Tag = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) SetType(v string) *CreateCustomAgentRequestBodyArtifactContainer {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentRequestBodyArtifactContainer) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyCustomImage struct {
	// The image address. This parameter is required when customImage is submitted and is validated by the backend. Specify the full registry[:port]/repository:tag or registry[:port]/repository@sha256:digest format. Multi-level paths are supported. Do not include the protocol or user information.
	//
	// example:
	//
	// registry.example.com/team/agent:v1
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The password or token for the repository.
	//
	// example:
	//
	// example-registry-token
	Password *string `json:"password,omitempty" xml:"password,omitempty"`
	// The pull network configuration. This parameter is required when customImage is submitted and is validated by the backend. Specify the complete independent pull network configuration. For public networks, only pass type=public.
	PullNetwork *CreateCustomAgentRequestBodyCustomImagePullNetwork `json:"pullNetwork,omitempty" xml:"pullNetwork,omitempty" type:"Struct"`
	// Specifies whether to skip HTTPS certificate verification.
	//
	// example:
	//
	// false
	SkipTlsVerify *bool `json:"skipTlsVerify,omitempty" xml:"skipTlsVerify,omitempty"`
	// The username for the repository.
	//
	// example:
	//
	// reader
	Username *string `json:"username,omitempty" xml:"username,omitempty"`
}

func (s CreateCustomAgentRequestBodyCustomImage) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyCustomImage) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyCustomImage) GetImage() *string {
	return s.Image
}

func (s *CreateCustomAgentRequestBodyCustomImage) GetPassword() *string {
	return s.Password
}

func (s *CreateCustomAgentRequestBodyCustomImage) GetPullNetwork() *CreateCustomAgentRequestBodyCustomImagePullNetwork {
	return s.PullNetwork
}

func (s *CreateCustomAgentRequestBodyCustomImage) GetSkipTlsVerify() *bool {
	return s.SkipTlsVerify
}

func (s *CreateCustomAgentRequestBodyCustomImage) GetUsername() *string {
	return s.Username
}

func (s *CreateCustomAgentRequestBodyCustomImage) SetImage(v string) *CreateCustomAgentRequestBodyCustomImage {
	s.Image = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImage) SetPassword(v string) *CreateCustomAgentRequestBodyCustomImage {
	s.Password = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImage) SetPullNetwork(v *CreateCustomAgentRequestBodyCustomImagePullNetwork) *CreateCustomAgentRequestBodyCustomImage {
	s.PullNetwork = v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImage) SetSkipTlsVerify(v bool) *CreateCustomAgentRequestBodyCustomImage {
	s.SkipTlsVerify = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImage) SetUsername(v string) *CreateCustomAgentRequestBodyCustomImage {
	s.Username = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImage) Validate() error {
	if s.PullNetwork != nil {
		if err := s.PullNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyCustomImagePullNetwork struct {
	// The vSwitch ID. This parameter is required when type is set to vpc and must belong to the selected VPC.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The network type. This parameter is required when pullNetwork is submitted and is validated by the backend. A default public network is created, which is independent of the agent runtime network.
	//
	// example:
	//
	// public
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The vSwitch ID. This parameter is required when type is set to vpc and must belong to the selected VPC.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The VPC ID. This parameter is required when type is set to vpc. The associated account and region are validated by the backend.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s CreateCustomAgentRequestBodyCustomImagePullNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyCustomImagePullNetwork) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) SetSecurityGroupId(v string) *CreateCustomAgentRequestBodyCustomImagePullNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) SetType(v string) *CreateCustomAgentRequestBodyCustomImagePullNetwork {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) SetVSwitchId(v string) *CreateCustomAgentRequestBodyCustomImagePullNetwork {
	s.VSwitchId = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) SetVpcId(v string) *CreateCustomAgentRequestBodyCustomImagePullNetwork {
	s.VpcId = &v
	return s
}

func (s *CreateCustomAgentRequestBodyCustomImagePullNetwork) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy struct {
	// Provide the complete configuration during creation. If omitted during an update, the original configuration is retained. If passed, it is merged by field. Null values are not accepted. The response returns the saved complete configuration. If no dynamic configuration exists in history, it is normalized to enabled=false and policies=[].
	DynamicPolicy *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy `json:"dynamicPolicy,omitempty" xml:"dynamicPolicy,omitempty" type:"Struct"`
	// Independent of dynamicPolicy.enabled. If omitted during an update, the original value is retained.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Valid values: 0 to 100. This value cannot be less than minSandboxCount. The basic upper and lower limits are used when dynamic scaling is disabled or no candidates exist.
	//
	// example:
	//
	// 5
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// A non-negative integer. Specify this field when explicitly creating a watermark policy. The default value for new forms is 1. The default value for legacy requests is 0. If omitted during an update, the original value is retained. A value of 0 disables extra reservation. During scheduled periods, the previous value is retained. When the watermark takes effect, it cannot exceed the maximum number of instances multiplied by the number of sessions per instance of the bound version. The watermark cannot be enabled if each instance has only one session.
	//
	// example:
	//
	// 2
	MinIdleSessions *int32 `json:"minIdleSessions,omitempty" xml:"minIdleSessions,omitempty"`
	// Valid values: 0 to 100. This value cannot be greater than maxSandboxCount. Submit this field in pairs with maxSandboxCount during an update. If both are omitted, the original values are retained. If dynamic candidates exist, the dynamic results are not overwritten.
	//
	// example:
	//
	// 1
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
	// SESSION_WATERLINE scales based on the number of idle sessions. SCHEDULED uses enabled non-empty scheduled rules. When updating only the mode, the scheduled switch is toggled synchronously. If both are passed, they must be consistent. Legacy requests can still toggle through dynamicPolicy.
	//
	// example:
	//
	// SESSION_WATERLINE
	ScalingMode *string `json:"scalingMode,omitempty" xml:"scalingMode,omitempty"`
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) GetDynamicPolicy() *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy {
	return s.DynamicPolicy
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) GetMinIdleSessions() *int32 {
	return s.MinIdleSessions
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) GetScalingMode() *string {
	return s.ScalingMode
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) SetDynamicPolicy(v *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.DynamicPolicy = v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) SetEnabled(v bool) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) SetMaxSandboxCount(v int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.MaxSandboxCount = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) SetMinIdleSessions(v int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.MinIdleSessions = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) SetMinSandboxCount(v int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.MinSandboxCount = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) SetScalingMode(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy {
	s.ScalingMode = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicy) Validate() error {
	if s.DynamicPolicy != nil {
		if err := s.DynamicPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy struct {
	// Required during creation. If omitted during an update, the original value is retained. Disabling it retains the existing policies and restores the basic upper and lower limits. Re-enabling it triggers immediate calculation. When finally enabled, policies cannot be empty.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Required during creation. If omitted during an update, the original list is retained. If passed, the entire list is replaced and not merged by ID. To clear the list, you must also ensure that the final enabled value is false. Each item must be complete. Conditional requirements and cross-field constraints are validated by the server. The display order does not indicate priority.
	Policies []*CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies `json:"policies,omitempty" xml:"policies,omitempty" type:"Repeated"`
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) GetPolicies() []*CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	return s.Policies
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) SetEnabled(v bool) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) SetPolicies(v []*CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy {
	s.Policies = v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicy) Validate() error {
	if s.Policies != nil {
		for _, item := range s.Policies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies struct {
	// Required only when validity=range. The format is the same as startTime, and the seconds are fixed at 00. It must be later than startTime. The interval does not include the end time. For forever, the start and end times must be omitted. Valid dates and cross-field constraints are validated by the console.
	//
	// example:
	//
	// 2026-12-01T00:00:00
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// Required. Must be unique and stable within the endpoint. Generated by the frontend when added, and retained during editing and retries.
	//
	// example:
	//
	// policy-weekday
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Required. 5 indicates normal, and 10 indicates high priority. The default selection for new policies is normal. You must explicitly include it during submission. The API does not set a default value. When the final dynamicPolicy.enabled is true, the validity periods of high-priority policies cannot overlap, but end-to-end connection is allowed. Long-term high-priority policies can overlap with other high-priority policies. When disabled, overlapping drafts can be saved, and the final configuration is validated when re-enabled. The validity of other fields and trigger conflicts within the policy are always validated. priority must be explicitly provided.
	//
	// example:
	//
	// 5
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// Required. daily means every day, weekly means every week, and monthly means every month. Only submit the fields corresponding to the cycle.
	//
	// example:
	//
	// weekly
	Repeat *string `json:"repeat,omitempty" xml:"repeat,omitempty"`
	// Required only when validity=range. Format: YYYY-MM-DDTHH:mm:ss in the policy time zone, without a time zone offset. The seconds are fixed at 00. The interval includes the start time. When editing, existing past start times are retained, and updates or retries are not rejected because they are earlier than the current time.
	//
	// example:
	//
	// 2026-11-01T00:00:00
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// Required and non-empty. Each item must be complete. The day of the week or day of the month is configured independently for each item. Within the same policy, daily triggers conflict if the time is the same. weekly and monthly triggers conflict only if the time is the same and the date sets intersect. This is validated by the console.
	TimePoints []*CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints `json:"timePoints,omitempty" xml:"timePoints,omitempty" type:"Repeated"`
	// Required. A valid IANA time zone. All dates and times in this policy are interpreted in this time zone.
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// Required. forever indicates long-term validity, and range indicates short-term validity. After expiration, the policy and its trigger results exit the current calculation, and the remaining policies are recalculated. If no candidates exist, the basic values are restored. The saved configuration is not automatically deleted.
	//
	// example:
	//
	// range
	Validity *string `json:"validity,omitempty" xml:"validity,omitempty"`
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetId() *string {
	return s.Id
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetPriority() *int32 {
	return s.Priority
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetRepeat() *string {
	return s.Repeat
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetStartTime() *string {
	return s.StartTime
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetTimePoints() []*CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	return s.TimePoints
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetTimeZone() *string {
	return s.TimeZone
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) GetValidity() *string {
	return s.Validity
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetEndTime(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.EndTime = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetId(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Id = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetPriority(v int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Priority = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetRepeat(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Repeat = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetStartTime(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.StartTime = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetTimePoints(v []*CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.TimePoints = v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetTimeZone(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.TimeZone = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) SetValidity(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies {
	s.Validity = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPolicies) Validate() error {
	if s.TimePoints != nil {
		for _, item := range s.TimePoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints struct {
	// Required. Valid values: 1 to 100.
	//
	// example:
	//
	// 5
	MaxInstances *int32 `json:"maxInstances,omitempty" xml:"maxInstances,omitempty"`
	// Required. Valid values: 0 to 100. This value cannot be greater than maxInstances in the same item.
	//
	// example:
	//
	// 1
	MinInstances *int32 `json:"minInstances,omitempty" xml:"minInstances,omitempty"`
	// Required only for each trigger point of monthly. Must be non-empty and deduplicated. Valid values are integers from 1 to 31. Each row is selected independently. If the date does not exist in the month, it does not trigger and is not postponed to the end of the month. Must be omitted for other cycles.
	MonthDays []*int32 `json:"monthDays,omitempty" xml:"monthDays,omitempty" type:"Repeated"`
	// Required. Format: HH:mm:ss. Interpreted in the time zone of the policy. Accurate to the minute, and the seconds are fixed at 00.
	//
	// example:
	//
	// 09:00:00
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
	// Required only for each trigger point of weekly. Must be non-empty and deduplicated. Valid values are integers from 1 to 7, where 1 represents Monday and 7 represents Sunday. Each row is selected independently. Must be omitted for other cycles.
	Weekdays []*int32 `json:"weekdays,omitempty" xml:"weekdays,omitempty" type:"Repeated"`
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMaxInstances() *int32 {
	return s.MaxInstances
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMinInstances() *int32 {
	return s.MinInstances
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetMonthDays() []*int32 {
	return s.MonthDays
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetTime() *string {
	return s.Time
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) GetWeekdays() []*int32 {
	return s.Weekdays
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMaxInstances(v int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MaxInstances = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMinInstances(v int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MinInstances = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetMonthDays(v []*int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.MonthDays = v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetTime(v string) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.Time = &v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) SetWeekdays(v []*int32) *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints {
	s.Weekdays = v
	return s
}

func (s *CreateCustomAgentRequestBodyDefaultEndpointElasticityPolicyDynamicPolicyPoliciesTimePoints) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyEnvironment struct {
	// The list of environment variables. Each item includes a name and a value. The entire list is replaced during an update.
	Variables []*CreateCustomAgentRequestBodyEnvironmentVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Repeated"`
}

func (s CreateCustomAgentRequestBodyEnvironment) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyEnvironment) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyEnvironment) GetVariables() []*CreateCustomAgentRequestBodyEnvironmentVariables {
	return s.Variables
}

func (s *CreateCustomAgentRequestBodyEnvironment) SetVariables(v []*CreateCustomAgentRequestBodyEnvironmentVariables) *CreateCustomAgentRequestBodyEnvironment {
	s.Variables = v
	return s
}

func (s *CreateCustomAgentRequestBodyEnvironment) Validate() error {
	if s.Variables != nil {
		for _, item := range s.Variables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyEnvironmentVariables struct {
	// The name of the environment variable. It cannot be empty and must be unique within the current list of environment variables.
	//
	// This parameter is required.
	//
	// example:
	//
	// LOG_LEVEL
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The value of the environment variable. It must be a string. Empty strings are allowed.
	//
	// This parameter is required.
	//
	// example:
	//
	// info
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateCustomAgentRequestBodyEnvironmentVariables) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyEnvironmentVariables) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyEnvironmentVariables) GetName() *string {
	return s.Name
}

func (s *CreateCustomAgentRequestBodyEnvironmentVariables) GetValue() *string {
	return s.Value
}

func (s *CreateCustomAgentRequestBodyEnvironmentVariables) SetName(v string) *CreateCustomAgentRequestBodyEnvironmentVariables {
	s.Name = &v
	return s
}

func (s *CreateCustomAgentRequestBodyEnvironmentVariables) SetValue(v string) *CreateCustomAgentRequestBodyEnvironmentVariables {
	s.Value = &v
	return s
}

func (s *CreateCustomAgentRequestBodyEnvironmentVariables) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyHealthCheck struct {
	// Deprecated
	//
	// This parameter is currently invalid. Omit this parameter.
	//
	// example:
	//
	// 1
	HealthyThreshold *int32 `json:"healthyThreshold,omitempty" xml:"healthyThreshold,omitempty"`
	// The interval between two health checks, in seconds. Must be a positive integer. Default value: 10.
	//
	// example:
	//
	// 10
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// The HTTP health check path. Must start with a forward slash (/). Default value: /healthz.
	//
	// example:
	//
	// /healthz
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The port accessed for health checks. Required when a health check is configured. Valid values: 1 to 65535.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The timeout period for a single health check, in seconds. Must be a positive integer and less than intervalSeconds. Default value: 2.
	//
	// example:
	//
	// 2
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The number of consecutive health check failures required to mark the instance as unhealthy. Must be a positive integer. Default value: 3.
	//
	// example:
	//
	// 3
	UnhealthyThreshold *int32 `json:"unhealthyThreshold,omitempty" xml:"unhealthyThreshold,omitempty"`
}

func (s CreateCustomAgentRequestBodyHealthCheck) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyHealthCheck) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyHealthCheck) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *CreateCustomAgentRequestBodyHealthCheck) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *CreateCustomAgentRequestBodyHealthCheck) GetPath() *string {
	return s.Path
}

func (s *CreateCustomAgentRequestBodyHealthCheck) GetPort() *int32 {
	return s.Port
}

func (s *CreateCustomAgentRequestBodyHealthCheck) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *CreateCustomAgentRequestBodyHealthCheck) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *CreateCustomAgentRequestBodyHealthCheck) SetHealthyThreshold(v int32) *CreateCustomAgentRequestBodyHealthCheck {
	s.HealthyThreshold = &v
	return s
}

func (s *CreateCustomAgentRequestBodyHealthCheck) SetIntervalSeconds(v int32) *CreateCustomAgentRequestBodyHealthCheck {
	s.IntervalSeconds = &v
	return s
}

func (s *CreateCustomAgentRequestBodyHealthCheck) SetPath(v string) *CreateCustomAgentRequestBodyHealthCheck {
	s.Path = &v
	return s
}

func (s *CreateCustomAgentRequestBodyHealthCheck) SetPort(v int32) *CreateCustomAgentRequestBodyHealthCheck {
	s.Port = &v
	return s
}

func (s *CreateCustomAgentRequestBodyHealthCheck) SetTimeoutSeconds(v int32) *CreateCustomAgentRequestBodyHealthCheck {
	s.TimeoutSeconds = &v
	return s
}

func (s *CreateCustomAgentRequestBodyHealthCheck) SetUnhealthyThreshold(v int32) *CreateCustomAgentRequestBodyHealthCheck {
	s.UnhealthyThreshold = &v
	return s
}

func (s *CreateCustomAgentRequestBodyHealthCheck) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyLogging struct {
	// The SLS log delivery destination. When this object is configured, neither project nor logstore can be empty.
	Sls *CreateCustomAgentRequestBodyLoggingSls `json:"sls,omitempty" xml:"sls,omitempty" type:"Struct"`
}

func (s CreateCustomAgentRequestBodyLogging) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyLogging) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyLogging) GetSls() *CreateCustomAgentRequestBodyLoggingSls {
	return s.Sls
}

func (s *CreateCustomAgentRequestBodyLogging) SetSls(v *CreateCustomAgentRequestBodyLoggingSls) *CreateCustomAgentRequestBodyLogging {
	s.Sls = v
	return s
}

func (s *CreateCustomAgentRequestBodyLogging) Validate() error {
	if s.Sls != nil {
		if err := s.Sls.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyLoggingSls struct {
	// The name of the SLS Logstore that receives agent logs.
	//
	// example:
	//
	// agent-runtime
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The name of the SLS project that receives agent logs.
	//
	// example:
	//
	// my-agent-logs
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
}

func (s CreateCustomAgentRequestBodyLoggingSls) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyLoggingSls) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyLoggingSls) GetLogstore() *string {
	return s.Logstore
}

func (s *CreateCustomAgentRequestBodyLoggingSls) GetProject() *string {
	return s.Project
}

func (s *CreateCustomAgentRequestBodyLoggingSls) SetLogstore(v string) *CreateCustomAgentRequestBodyLoggingSls {
	s.Logstore = &v
	return s
}

func (s *CreateCustomAgentRequestBodyLoggingSls) SetProject(v string) *CreateCustomAgentRequestBodyLoggingSls {
	s.Project = &v
	return s
}

func (s *CreateCustomAgentRequestBodyLoggingSls) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyNetwork struct {
	// The Internet access configuration. If this item is omitted, Internet access is not restricted on the agent side. However, the workspace must still allow Internet access.
	AccessInternet *CreateCustomAgentRequestBodyNetworkAccessInternet `json:"accessInternet,omitempty" xml:"accessInternet,omitempty" type:"Struct"`
	// The user VPC access configuration. If this item is omitted, VPC access is not restricted on the agent side. However, the workspace must be configured to allow access to the user VPC.
	AccessVpc *CreateCustomAgentRequestBodyNetworkAccessVpc `json:"accessVpc,omitempty" xml:"accessVpc,omitempty" type:"Struct"`
}

func (s CreateCustomAgentRequestBodyNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyNetwork) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyNetwork) GetAccessInternet() *CreateCustomAgentRequestBodyNetworkAccessInternet {
	return s.AccessInternet
}

func (s *CreateCustomAgentRequestBodyNetwork) GetAccessVpc() *CreateCustomAgentRequestBodyNetworkAccessVpc {
	return s.AccessVpc
}

func (s *CreateCustomAgentRequestBodyNetwork) SetAccessInternet(v *CreateCustomAgentRequestBodyNetworkAccessInternet) *CreateCustomAgentRequestBodyNetwork {
	s.AccessInternet = v
	return s
}

func (s *CreateCustomAgentRequestBodyNetwork) SetAccessVpc(v *CreateCustomAgentRequestBodyNetworkAccessVpc) *CreateCustomAgentRequestBodyNetwork {
	s.AccessVpc = v
	return s
}

func (s *CreateCustomAgentRequestBodyNetwork) Validate() error {
	if s.AccessInternet != nil {
		if err := s.AccessInternet.Validate(); err != nil {
			return err
		}
	}
	if s.AccessVpc != nil {
		if err := s.AccessVpc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyNetworkAccessInternet struct {
	// Specifies whether to allow the agent to access the Internet. A Boolean value is required when accessInternet is configured. The workspace must also allow Internet access for this setting to take effect.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateCustomAgentRequestBodyNetworkAccessInternet) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyNetworkAccessInternet) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyNetworkAccessInternet) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentRequestBodyNetworkAccessInternet) SetEnabled(v bool) *CreateCustomAgentRequestBodyNetworkAccessInternet {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentRequestBodyNetworkAccessInternet) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyNetworkAccessVpc struct {
	// Specifies whether to allow the agent to access the user VPC configured for the workspace. A Boolean value is required when accessVpc is configured. The workspace must also allow VPC access for this setting to take effect.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateCustomAgentRequestBodyNetworkAccessVpc) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyNetworkAccessVpc) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyNetworkAccessVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentRequestBodyNetworkAccessVpc) SetEnabled(v bool) *CreateCustomAgentRequestBodyNetworkAccessVpc {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentRequestBodyNetworkAccessVpc) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyObservability struct {
	// Specifies whether to enable agent observability.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateCustomAgentRequestBodyObservability) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyObservability) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyObservability) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentRequestBodyObservability) SetEnabled(v bool) *CreateCustomAgentRequestBodyObservability {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentRequestBodyObservability) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyOssMounts struct {
	// The name of the OSS bucket. Required for each mount item. The name must be 3 to 63 characters in length and can contain only lowercase letters, digits, and hyphens. It cannot start or end with a hyphen.
	//
	// example:
	//
	// my-agent-data
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The absolute mount path in the container, such as /data/train. Mount targets cannot be duplicated or form parent-child overrides, and must avoid platform-reserved directories.
	//
	// example:
	//
	// /mnt/oss/train
	MountPath *string `json:"mountPath,omitempty" xml:"mountPath,omitempty"`
	// The non-empty relative object directory prefix within the bucket. Required for each mount item.
	//
	// example:
	//
	// datasets/train
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether to mount as read-only. true indicates read-only, and false indicates read and write. If omitted, the default value is false.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s CreateCustomAgentRequestBodyOssMounts) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyOssMounts) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyOssMounts) GetBucketName() *string {
	return s.BucketName
}

func (s *CreateCustomAgentRequestBodyOssMounts) GetMountPath() *string {
	return s.MountPath
}

func (s *CreateCustomAgentRequestBodyOssMounts) GetPath() *string {
	return s.Path
}

func (s *CreateCustomAgentRequestBodyOssMounts) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *CreateCustomAgentRequestBodyOssMounts) SetBucketName(v string) *CreateCustomAgentRequestBodyOssMounts {
	s.BucketName = &v
	return s
}

func (s *CreateCustomAgentRequestBodyOssMounts) SetMountPath(v string) *CreateCustomAgentRequestBodyOssMounts {
	s.MountPath = &v
	return s
}

func (s *CreateCustomAgentRequestBodyOssMounts) SetPath(v string) *CreateCustomAgentRequestBodyOssMounts {
	s.Path = &v
	return s
}

func (s *CreateCustomAgentRequestBodyOssMounts) SetReadOnly(v bool) *CreateCustomAgentRequestBodyOssMounts {
	s.ReadOnly = &v
	return s
}

func (s *CreateCustomAgentRequestBodyOssMounts) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyProtocol struct {
	// The request header configuration for the current protocol. The key is a non-empty request header name, and the value must be a string.
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The list of API paths corresponding to the current protocol.
	Paths []*CreateCustomAgentRequestBodyProtocolPaths `json:"paths,omitempty" xml:"paths,omitempty" type:"Repeated"`
	// The invocation protocol type. Valid values: agui (AG-UI protocol), openai-chat-completion (OpenAI Chat Completions compatible protocol), and custom (custom protocol).
	//
	// This parameter is required.
	//
	// example:
	//
	// agui
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateCustomAgentRequestBodyProtocol) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyProtocol) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyProtocol) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCustomAgentRequestBodyProtocol) GetPaths() []*CreateCustomAgentRequestBodyProtocolPaths {
	return s.Paths
}

func (s *CreateCustomAgentRequestBodyProtocol) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentRequestBodyProtocol) SetHeaders(v map[string]*string) *CreateCustomAgentRequestBodyProtocol {
	s.Headers = v
	return s
}

func (s *CreateCustomAgentRequestBodyProtocol) SetPaths(v []*CreateCustomAgentRequestBodyProtocolPaths) *CreateCustomAgentRequestBodyProtocol {
	s.Paths = v
	return s
}

func (s *CreateCustomAgentRequestBodyProtocol) SetType(v string) *CreateCustomAgentRequestBodyProtocol {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentRequestBodyProtocol) Validate() error {
	if s.Paths != nil {
		for _, item := range s.Paths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyProtocolPaths struct {
	// The purpose description of the current API path.
	//
	// example:
	//
	// AG-UI conversation API
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The non-empty API path corresponding to the current protocol.
	//
	// This parameter is required.
	//
	// example:
	//
	// /agui
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateCustomAgentRequestBodyProtocolPaths) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyProtocolPaths) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyProtocolPaths) GetDescription() *string {
	return s.Description
}

func (s *CreateCustomAgentRequestBodyProtocolPaths) GetName() *string {
	return s.Name
}

func (s *CreateCustomAgentRequestBodyProtocolPaths) SetDescription(v string) *CreateCustomAgentRequestBodyProtocolPaths {
	s.Description = &v
	return s
}

func (s *CreateCustomAgentRequestBodyProtocolPaths) SetName(v string) *CreateCustomAgentRequestBodyProtocolPaths {
	s.Name = &v
	return s
}

func (s *CreateCustomAgentRequestBodyProtocolPaths) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyRuntime struct {
	// The compute resource configuration for the agent runtime instance.
	//
	// This parameter is required.
	Compute *CreateCustomAgentRequestBodyRuntimeCompute `json:"compute,omitempty" xml:"compute,omitempty" type:"Struct"`
	// The elastic scaling and session configuration. Omitted fields use default values. To retain the original policy during an update, submit the complete hpa object or omit the entire runtime object.
	Hpa *CreateCustomAgentRequestBodyRuntimeHpa `json:"hpa,omitempty" xml:"hpa,omitempty" type:"Struct"`
	// The session policy configuration. Specifies how sessions are associated with requests.
	//
	// This parameter is required.
	SessionPolicy *CreateCustomAgentRequestBodyRuntimeSessionPolicy `json:"sessionPolicy,omitempty" xml:"sessionPolicy,omitempty" type:"Struct"`
}

func (s CreateCustomAgentRequestBodyRuntime) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyRuntime) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyRuntime) GetCompute() *CreateCustomAgentRequestBodyRuntimeCompute {
	return s.Compute
}

func (s *CreateCustomAgentRequestBodyRuntime) GetHpa() *CreateCustomAgentRequestBodyRuntimeHpa {
	return s.Hpa
}

func (s *CreateCustomAgentRequestBodyRuntime) GetSessionPolicy() *CreateCustomAgentRequestBodyRuntimeSessionPolicy {
	return s.SessionPolicy
}

func (s *CreateCustomAgentRequestBodyRuntime) SetCompute(v *CreateCustomAgentRequestBodyRuntimeCompute) *CreateCustomAgentRequestBodyRuntime {
	s.Compute = v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntime) SetHpa(v *CreateCustomAgentRequestBodyRuntimeHpa) *CreateCustomAgentRequestBodyRuntime {
	s.Hpa = v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntime) SetSessionPolicy(v *CreateCustomAgentRequestBodyRuntimeSessionPolicy) *CreateCustomAgentRequestBodyRuntime {
	s.SessionPolicy = v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntime) Validate() error {
	if s.Compute != nil {
		if err := s.Compute.Validate(); err != nil {
			return err
		}
	}
	if s.Hpa != nil {
		if err := s.Hpa.Validate(); err != nil {
			return err
		}
	}
	if s.SessionPolicy != nil {
		if err := s.SessionPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentRequestBodyRuntimeCompute struct {
	// The compute specification. INTERACTIVE provides 1 vCPU and 2 GiB of memory. STANDARD provides 2 vCPUs and 4 GiB of memory. HEAVY provides 4 vCPUs and 8 GiB of memory.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	ComputeClass *string `json:"computeClass,omitempty" xml:"computeClass,omitempty"`
}

func (s CreateCustomAgentRequestBodyRuntimeCompute) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyRuntimeCompute) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyRuntimeCompute) GetComputeClass() *string {
	return s.ComputeClass
}

func (s *CreateCustomAgentRequestBodyRuntimeCompute) SetComputeClass(v string) *CreateCustomAgentRequestBodyRuntimeCompute {
	s.ComputeClass = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeCompute) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyRuntimeHpa struct {
	// Specifies whether to enable elastic scaling. Default value: false.
	//
	// This parameter is required.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The maximum number of concurrent sessions allowed per instance. Valid values: 1 to 20. Default value: 20.
	//
	// example:
	//
	// 20
	MaxConcurrentSessionsPerSandbox *int32 `json:"maxConcurrentSessionsPerSandbox,omitempty" xml:"maxConcurrentSessionsPerSandbox,omitempty"`
	// The maximum number of instances. Valid values: 0 to 100. Default value: 10. This value cannot be less than minSandboxCount.
	//
	// example:
	//
	// 10
	MaxSandboxCount *int32 `json:"maxSandboxCount,omitempty" xml:"maxSandboxCount,omitempty"`
	// The minimum number of instances. Valid values: 0 to 100. Default value: 1. This value cannot be greater than maxSandboxCount.
	//
	// example:
	//
	// 1
	MinSandboxCount *int32 `json:"minSandboxCount,omitempty" xml:"minSandboxCount,omitempty"`
	// The maximum idle time for a session, in seconds. Valid values: 60 to 86400. Default value: 600.
	//
	// example:
	//
	// 600
	SessionTtlSeconds *int32 `json:"sessionTtlSeconds,omitempty" xml:"sessionTtlSeconds,omitempty"`
}

func (s CreateCustomAgentRequestBodyRuntimeHpa) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyRuntimeHpa) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) GetMaxConcurrentSessionsPerSandbox() *int32 {
	return s.MaxConcurrentSessionsPerSandbox
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) GetMaxSandboxCount() *int32 {
	return s.MaxSandboxCount
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) GetMinSandboxCount() *int32 {
	return s.MinSandboxCount
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) GetSessionTtlSeconds() *int32 {
	return s.SessionTtlSeconds
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) SetEnabled(v bool) *CreateCustomAgentRequestBodyRuntimeHpa {
	s.Enabled = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) SetMaxConcurrentSessionsPerSandbox(v int32) *CreateCustomAgentRequestBodyRuntimeHpa {
	s.MaxConcurrentSessionsPerSandbox = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) SetMaxSandboxCount(v int32) *CreateCustomAgentRequestBodyRuntimeHpa {
	s.MaxSandboxCount = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) SetMinSandboxCount(v int32) *CreateCustomAgentRequestBodyRuntimeHpa {
	s.MinSandboxCount = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) SetSessionTtlSeconds(v int32) *CreateCustomAgentRequestBodyRuntimeHpa {
	s.SessionTtlSeconds = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeHpa) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentRequestBodyRuntimeSessionPolicy struct {
	// The name of the request header used for session identification. Required when type is set to ISOLATED_HEADER_FIELD. Must be a valid HTTP request header name. Do not specify this parameter for other policy types.
	//
	// example:
	//
	// X-Session-Id
	HeaderName *string `json:"headerName,omitempty" xml:"headerName,omitempty"`
	// The session policy type. Valid values: AFFINITY (session affinity), ISOLATED_HEADER_FIELD (uses the request header specified by headerName to associate sessions), ISOLATED_COOKIE (not recommended), and DISABLED (a compatibility option that returns AFFINITY in the response).
	//
	// This parameter is required.
	//
	// example:
	//
	// AFFINITY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateCustomAgentRequestBodyRuntimeSessionPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentRequestBodyRuntimeSessionPolicy) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentRequestBodyRuntimeSessionPolicy) GetHeaderName() *string {
	return s.HeaderName
}

func (s *CreateCustomAgentRequestBodyRuntimeSessionPolicy) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentRequestBodyRuntimeSessionPolicy) SetHeaderName(v string) *CreateCustomAgentRequestBodyRuntimeSessionPolicy {
	s.HeaderName = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeSessionPolicy) SetType(v string) *CreateCustomAgentRequestBodyRuntimeSessionPolicy {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentRequestBodyRuntimeSessionPolicy) Validate() error {
	return dara.Validate(s)
}
