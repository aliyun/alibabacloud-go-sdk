// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceAddonReleasesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNextToken(v string) *ListWorkspaceAddonReleasesResponseBody
	GetNextToken() *string
	SetReleases(v []*ListWorkspaceAddonReleasesResponseBodyReleases) *ListWorkspaceAddonReleasesResponseBody
	GetReleases() []*ListWorkspaceAddonReleasesResponseBodyReleases
	SetRequestId(v string) *ListWorkspaceAddonReleasesResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListWorkspaceAddonReleasesResponseBody
	GetTotal() *int64
}

type ListWorkspaceAddonReleasesResponseBody struct {
	// The pagination token for the next page. An empty value indicates that no more pages are available. The example shows only the format. Do not construct the value.
	//
	// example:
	//
	// MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDowLjE2NS4w
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The add-on releases on the current page. To query the next page, use the nextToken value in the response.
	Releases []*ListWorkspaceAddonReleasesResponseBodyReleases `json:"releases,omitempty" xml:"releases,omitempty" type:"Repeated"`
	// The unique identifier of the request, which is used to locate server-side requests and troubleshoot issues.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of releases that meet the query conditions, including those on subsequent pages that have not been returned.
	//
	// example:
	//
	// 1
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListWorkspaceAddonReleasesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponseBody) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceAddonReleasesResponseBody) GetReleases() []*ListWorkspaceAddonReleasesResponseBodyReleases {
	return s.Releases
}

func (s *ListWorkspaceAddonReleasesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListWorkspaceAddonReleasesResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListWorkspaceAddonReleasesResponseBody) SetNextToken(v string) *ListWorkspaceAddonReleasesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBody) SetReleases(v []*ListWorkspaceAddonReleasesResponseBodyReleases) *ListWorkspaceAddonReleasesResponseBody {
	s.Releases = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBody) SetRequestId(v string) *ListWorkspaceAddonReleasesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBody) SetTotal(v int64) *ListWorkspaceAddonReleasesResponseBody {
	s.Total = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBody) Validate() error {
	if s.Releases != nil {
		for _, item := range s.Releases {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListWorkspaceAddonReleasesResponseBodyReleases struct {
	// The name of the add-on installed by this release.
	//
	// example:
	//
	// cloud-acs-ecs-monitor
	AddonName *string `json:"addonName,omitempty" xml:"addonName,omitempty"`
	// The ID of the entity group used by this release to deliver data. The primary release and sub-releases installed in the same batch share this entity group.
	//
	// example:
	//
	// eg-c61103c012345678
	EntityGroupId *string `json:"entityGroupId,omitempty" xml:"entityGroupId,omitempty"`
	// The statements used to query the workspace EntityStore and retrieve connected entities. Only queries that match the entity type bound to the add-on in the current environment are retained. This field is empty if no type is bound or the group does not contain this type.
	EntityQueries []*ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries `json:"entityQueries,omitempty" xml:"entityQueries,omitempty" type:"Repeated"`
	// The environment type to which this release belongs, which is the same as the envType in the request.
	//
	// example:
	//
	// Cloud
	EnvType *string `json:"envType,omitempty" xml:"envType,omitempty"`
	// The ID of the integration policy used to install this release.
	//
	// example:
	//
	// env-0123456789abcdef
	PolicyId *string `json:"policyId,omitempty" xml:"policyId,omitempty"`
	// The region where the release resides, which is the same as the endpoint region of this request.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The unique identifier of the add-on release.
	//
	// example:
	//
	// a1b2c3d4-e5f6-7890-abcd-ef1234567890
	ReleaseId *string `json:"releaseId,omitempty" xml:"releaseId,omitempty"`
	// The name of the add-on release.
	//
	// example:
	//
	// cloud-acs-ecs-monitor
	ReleaseName *string `json:"releaseName,omitempty" xml:"releaseName,omitempty"`
	// The installation result. Ready indicates that the release is ready. NotReady indicates that the release is not ready.
	//
	// example:
	//
	// Ready
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The storage instances associated with this release.
	Storages []*ListWorkspaceAddonReleasesResponseBodyReleasesStorages `json:"storages,omitempty" xml:"storages,omitempty" type:"Repeated"`
	// The name of the workspace to which this release belongs.
	//
	// example:
	//
	// default
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListWorkspaceAddonReleasesResponseBodyReleases) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponseBodyReleases) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetAddonName() *string {
	return s.AddonName
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetEntityGroupId() *string {
	return s.EntityGroupId
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetEntityQueries() []*ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries {
	return s.EntityQueries
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetEnvType() *string {
	return s.EnvType
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetPolicyId() *string {
	return s.PolicyId
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetRegionId() *string {
	return s.RegionId
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetReleaseId() *string {
	return s.ReleaseId
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetReleaseName() *string {
	return s.ReleaseName
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetStatus() *string {
	return s.Status
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetStorages() []*ListWorkspaceAddonReleasesResponseBodyReleasesStorages {
	return s.Storages
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetAddonName(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.AddonName = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetEntityGroupId(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.EntityGroupId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetEntityQueries(v []*ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.EntityQueries = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetEnvType(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.EnvType = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetPolicyId(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.PolicyId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetRegionId(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.RegionId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetReleaseId(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.ReleaseId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetReleaseName(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.ReleaseName = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetStatus(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.Status = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetStorages(v []*ListWorkspaceAddonReleasesResponseBodyReleasesStorages) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.Storages = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) SetWorkspace(v string) *ListWorkspaceAddonReleasesResponseBodyReleases {
	s.Workspace = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleases) Validate() error {
	if s.EntityQueries != nil {
		for _, item := range s.EntityQueries {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Storages != nil {
		for _, item := range s.Storages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries struct {
	// The cloud service entity type corresponding to this query, which is the same as the entity type bound to the add-on in the current environment.
	//
	// example:
	//
	// acs.ecs.instance
	EntityType *string `json:"entityType,omitempty" xml:"entityType,omitempty"`
	// The Search Processing Language (SPL) query for this entity type. Filter conditions are retained in this statement.
	//
	// example:
	//
	// .entity with(type=\"acs.ecs.instance\")
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) GetEntityType() *string {
	return s.EntityType
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) GetSpl() *string {
	return s.Spl
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) SetEntityType(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries {
	s.EntityType = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) SetSpl(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries {
	s.Spl = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesEntityQueries) Validate() error {
	return dara.Validate(s)
}

type ListWorkspaceAddonReleasesResponseBodyReleasesStorages struct {
	// The API version of the storage resource.
	//
	// example:
	//
	// o11y.aliyun.dev/v1alpha1
	ApiVersion *string `json:"apiVersion,omitempty" xml:"apiVersion,omitempty"`
	// The kind of the storage resource. The value is fixed as StorageRequirement.
	//
	// example:
	//
	// StorageRequirement
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The name and namespace of the storage resource.
	Metadata *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Struct"`
	// The expected storage type, sharing scope, region, and instance.
	Spec *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec `json:"spec,omitempty" xml:"spec,omitempty" type:"Struct"`
	// The actual status of the storage instance, including the instance ID, project, and access endpoints.
	Status *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus `json:"status,omitempty" xml:"status,omitempty" type:"Struct"`
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStorages) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStorages) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) GetKind() *string {
	return s.Kind
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) GetMetadata() *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata {
	return s.Metadata
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) GetSpec() *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	return s.Spec
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) GetStatus() *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	return s.Status
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) SetApiVersion(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStorages {
	s.ApiVersion = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) SetKind(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStorages {
	s.Kind = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) SetMetadata(v *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) *ListWorkspaceAddonReleasesResponseBodyReleasesStorages {
	s.Metadata = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) SetSpec(v *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) *ListWorkspaceAddonReleasesResponseBodyReleasesStorages {
	s.Spec = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) SetStatus(v *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) *ListWorkspaceAddonReleasesResponseBodyReleasesStorages {
	s.Status = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStorages) Validate() error {
	if s.Metadata != nil {
		if err := s.Metadata.Validate(); err != nil {
			return err
		}
	}
	if s.Spec != nil {
		if err := s.Spec.Validate(); err != nil {
			return err
		}
	}
	if s.Status != nil {
		if err := s.Status.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata struct {
	// The name of the storage resource.
	//
	// example:
	//
	// storage-prometheus
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The namespace of the storage resource.
	//
	// example:
	//
	// default
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) GetName() *string {
	return s.Name
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) GetNamespace() *string {
	return s.Namespace
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) SetName(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata {
	s.Name = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) SetNamespace(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata {
	s.Namespace = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesMetadata) Validate() error {
	return dara.Validate(s)
}

type ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec struct {
	// The entity ID when narrowed down to a single entity. This field is empty if no entity is specified.
	//
	// example:
	//
	// i-bp1example
	EntityId *string `json:"entityId,omitempty" xml:"entityId,omitempty"`
	// The specified storage instance. For the Prometheus type, this is the Prometheus instance ID. For the log type, this is the LogStore name.
	//
	// example:
	//
	// prom-0123456789abcdef
	Instance *string `json:"instance,omitempty" xml:"instance,omitempty"`
	// The display name of the storage instance.
	//
	// example:
	//
	// workspace-prometheus
	InstanceName *string `json:"instanceName,omitempty" xml:"instanceName,omitempty"`
	// The project to which the logs or metrics belong.
	//
	// example:
	//
	// cms-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The region where the storage instance resides.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The sharing scope of the storage. Valid values: Environment, Region, Workspace, and Custom. Policy and Environment are both shared at the environment level.
	//
	// example:
	//
	// Workspace
	ShareScope *string `json:"shareScope,omitempty" xml:"shareScope,omitempty"`
	// The storage type. Common values include Prometheus, LogStore, TraceStore, EventStore, EntityStore, ApmStore, and PrometheusCluster.
	//
	// example:
	//
	// Prometheus
	StorageType *string `json:"storageType,omitempty" xml:"storageType,omitempty"`
	// The ID of the Alibaba Cloud account to which the storage belongs.
	//
	// example:
	//
	// 1234567890123456
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The name of the workspace to which the storage belongs.
	//
	// example:
	//
	// default
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetEntityId() *string {
	return s.EntityId
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetInstance() *string {
	return s.Instance
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetProject() *string {
	return s.Project
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetRegion() *string {
	return s.Region
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetShareScope() *string {
	return s.ShareScope
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetStorageType() *string {
	return s.StorageType
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetUserId() *string {
	return s.UserId
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetEntityId(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.EntityId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetInstance(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.Instance = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetInstanceName(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.InstanceName = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetProject(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.Project = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetRegion(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.Region = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetShareScope(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.ShareScope = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetStorageType(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.StorageType = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetUserId(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.UserId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) SetWorkspace(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec {
	s.Workspace = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesSpec) Validate() error {
	return dara.Validate(s)
}

type ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus struct {
	// The actual storage instance ID. For the Prometheus type, this is the Prometheus instance ID.
	//
	// example:
	//
	// prom-0123456789abcdef
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The public network access endpoint of the storage instance.
	//
	// example:
	//
	// https://cn-hangzhou.arms.aliyuncs.com
	InterURL *string `json:"interURL,omitempty" xml:"interURL,omitempty"`
	// The internal network access endpoint of the storage instance.
	//
	// example:
	//
	// https://cn-hangzhou-intranet.arms.aliyuncs.com
	IntraURL *string `json:"intraURL,omitempty" xml:"intraURL,omitempty"`
	// The name of the storage status record.
	//
	// example:
	//
	// storage-prometheus
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The actual project to which data is written.
	//
	// example:
	//
	// cms-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The name of the Prometheus metric store. This field is empty for non-Prometheus storage.
	//
	// example:
	//
	// metricstore-example
	PromMetricStore *string `json:"promMetricStore,omitempty" xml:"promMetricStore,omitempty"`
	// The region where the actual storage instance resides.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The actual storage type, which uses the same set of values as spec.storageType.
	//
	// example:
	//
	// Prometheus
	StorageType *string `json:"storageType,omitempty" xml:"storageType,omitempty"`
	// The name of the workspace to which the actual storage belongs.
	//
	// example:
	//
	// default
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetInterURL() *string {
	return s.InterURL
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetIntraURL() *string {
	return s.IntraURL
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetName() *string {
	return s.Name
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetProject() *string {
	return s.Project
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetPromMetricStore() *string {
	return s.PromMetricStore
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetRegion() *string {
	return s.Region
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetStorageType() *string {
	return s.StorageType
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetInstanceId(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.InstanceId = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetInterURL(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.InterURL = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetIntraURL(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.IntraURL = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetName(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.Name = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetProject(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.Project = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetPromMetricStore(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.PromMetricStore = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetRegion(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.Region = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetStorageType(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.StorageType = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) SetWorkspace(v string) *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus {
	s.Workspace = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponseBodyReleasesStoragesStatus) Validate() error {
	return dara.Validate(s)
}
