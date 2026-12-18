// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDtsJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDedicatedClusterId(v string) *DescribeDtsJobsRequest
	GetDedicatedClusterId() *string
	SetDestProductType(v string) *DescribeDtsJobsRequest
	GetDestProductType() *string
	SetDtsBisLabel(v string) *DescribeDtsJobsRequest
	GetDtsBisLabel() *string
	SetDtsInstanceId(v string) *DescribeDtsJobsRequest
	GetDtsInstanceId() *string
	SetDtsJobId(v string) *DescribeDtsJobsRequest
	GetDtsJobId() *string
	SetGroupId(v string) *DescribeDtsJobsRequest
	GetGroupId() *string
	SetInstanceId(v string) *DescribeDtsJobsRequest
	GetInstanceId() *string
	SetInstanceType(v string) *DescribeDtsJobsRequest
	GetInstanceType() *string
	SetJobType(v string) *DescribeDtsJobsRequest
	GetJobType() *string
	SetOrderColumn(v string) *DescribeDtsJobsRequest
	GetOrderColumn() *string
	SetOrderDirection(v string) *DescribeDtsJobsRequest
	GetOrderDirection() *string
	SetOwnerId(v string) *DescribeDtsJobsRequest
	GetOwnerId() *string
	SetPageNumber(v int32) *DescribeDtsJobsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDtsJobsRequest
	GetPageSize() *int32
	SetParams(v string) *DescribeDtsJobsRequest
	GetParams() *string
	SetRegion(v string) *DescribeDtsJobsRequest
	GetRegion() *string
	SetRegionId(v string) *DescribeDtsJobsRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeDtsJobsRequest
	GetResourceGroupId() *string
	SetSrcProductType(v string) *DescribeDtsJobsRequest
	GetSrcProductType() *string
	SetStatus(v string) *DescribeDtsJobsRequest
	GetStatus() *string
	SetTags(v string) *DescribeDtsJobsRequest
	GetTags() *string
	SetType(v string) *DescribeDtsJobsRequest
	GetType() *string
	SetWithoutDbList(v bool) *DescribeDtsJobsRequest
	GetWithoutDbList() *bool
	SetZeroEtlJob(v bool) *DescribeDtsJobsRequest
	GetZeroEtlJob() *bool
}

type DescribeDtsJobsRequest struct {
	// The ID of the DTS dedicated cluster.
	//
	// example:
	//
	// dtscluster_atyl3b5214uk***
	DedicatedClusterId *string `json:"DedicatedClusterId,omitempty" xml:"DedicatedClusterId,omitempty"`
	// The type of the destination database instance.
	//
	// example:
	//
	// RDS
	DestProductType *string `json:"DestProductType,omitempty" xml:"DestProductType,omitempty"`
	// The environment tag of the DTS instance. Valid values:
	//
	// - **normal**: Normal.
	//
	// - **online**: Online.
	//
	// example:
	//
	// normal
	DtsBisLabel *string `json:"DtsBisLabel,omitempty" xml:"DtsBisLabel,omitempty"`
	// The ID of the data migration, data synchronization, or change tracking instance.
	//
	// > Separate multiple instance IDs with commas (,). Make sure that the **JobType*	- parameter is set as expected.
	//
	// example:
	//
	// dtsi03e3zty16i****
	DtsInstanceId *string `json:"DtsInstanceId,omitempty" xml:"DtsInstanceId,omitempty"`
	// The ID of the data migration, data synchronization, or change tracking task.
	//
	// >  - Separate multiple task IDs with commas (,). Make sure that the **JobType*	- parameter is set as expected.
	//
	// - This parameter does not fully support exact filtering by DtsJobId. To query the details of a single task by DtsJobId, call the [DescribeDtsJobDetail](https://help.aliyun.com/document_detail/208925.html) operation.
	//
	// example:
	//
	// qa110wq5r93hb49
	DtsJobId *string `json:"DtsJobId,omitempty" xml:"DtsJobId,omitempty"`
	// The ID of the DTS task.
	//
	// > Generally, you do not need to specify this parameter.
	//
	// example:
	//
	// pk13r731m****
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ID of the source or destination database instance corresponding to the **InstanceType*	- request parameter.
	//
	// example:
	//
	// rm-bp1966yuut4w3****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The type of the source or destination database instance.
	//
	// example:
	//
	// RDS
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The task type of the DTS instance. Valid values:
	//
	// - **MIGRATION**: Data migration (default).
	//
	// - **SYNC**: Data synchronization.
	//
	// - **SUBSCRIBE**: Change tracking.
	//
	// example:
	//
	// MIGRATION
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// Specifies the sorting basis for the instances when the response contains multiple DTS instances. Valid values:
	//
	// - **CreateTime**: Sorts by the creation time of the tasks.
	//
	// - **FinishTime**: Sorts by the completion time of the tasks.
	//
	// - **duLimit*	- (dedicated cluster tasks): Sorts by the upper limit of DUs used by the DTS tasks. This value is supported only for dedicated clusters.
	//
	// > You can also specify the **OrderDirection*	- parameter to set the sort order to ascending or descending.
	//
	// example:
	//
	// CreateTime
	OrderColumn *string `json:"OrderColumn,omitempty" xml:"OrderColumn,omitempty"`
	// Specifies the sort order of the instances. Valid values:
	//
	// - **ASC**: Ascending order.
	//
	// - **DESC**: Descending order (default).
	//
	// example:
	//
	// ASC
	OrderDirection *string `json:"OrderDirection,omitempty" xml:"OrderDirection,omitempty"`
	OwnerId        *string `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The page number. The value must be greater than **0*	- and cannot exceed the maximum value of the Integer data type. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: **10**, **20**, and **30**. Default value: **20**. Maximum value: **30**.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The specific content of the query condition.
	//
	// > You must specify the **Type*	- parameter in advance to define the query condition.
	//
	// example:
	//
	// dtspk3f13r731m****
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// The region where the DTS instance resides. For more information, see [Supported regions](https://help.aliyun.com/document_detail/141033.html).
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// None
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzawhxxc****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The type of the source database instance.
	//
	// example:
	//
	// RDS
	SrcProductType *string `json:"SrcProductType,omitempty" xml:"SrcProductType,omitempty"`
	// The status of the DTS instance. Valid values:
	//
	// Status of a data migration task:
	//
	// - **NotStarted**: Not started.
	//
	// - **Prechecking**: Prechecking.
	//
	// - **PrecheckFailed**: Precheck failed.
	//
	// - **PreCheckPass**: Precheck passed.
	//
	// - **NotConfigured**: Not configured.
	//
	// - **Migrating**: Migrating.
	//
	// - **Suspending**: Suspending.
	//
	// - **MigrationFailed**: Migration failed.
	//
	// - **Finished**: Completed.
	//
	// - **Retrying**: Retrying.
	//
	// - **Upgrade**: Upgrading.
	//
	// - **Locked**: Locked.
	//
	// - **Downgrade**: Downgrading.
	//
	// Status of a data synchronization task:
	//
	// - **NotStarted**: Not started.
	//
	// - **Prechecking**: Prechecking.
	//
	// - **PrecheckFailed**: Precheck failed.
	//
	// - **PreCheckPass**: Precheck passed.
	//
	// - **NotConfigured**: Not configured.
	//
	// - **Initializing**: Initial synchronization in progress.
	//
	// - **InitializeFailed**: Initial synchronization failed.
	//
	// - **Synchronizing**: Synchronizing.
	//
	// - **Failed**: Synchronization failed.
	//
	// - **Suspending**: Suspending.
	//
	// - **Modifying**: Modifying synchronization objects.
	//
	// - **Finished**: Completed.
	//
	// - **Retrying**: Retrying.
	//
	// - **Upgrade**: Upgrading.
	//
	// - **Locked**: Locked.
	//
	// - **Downgrade**: Downgrading.
	//
	// Status of a change tracking task:
	//
	// - **NotConfigured**: Not configured.
	//
	// - **NotStarted**: Not started.
	//
	// - **Prechecking**: Prechecking.
	//
	// - **PrecheckFailed**: Precheck failed.
	//
	// - **PreCheckPass**: Precheck passed.
	//
	// - **Starting**: Starting.
	//
	// - **Normal**: Normal.
	//
	// - **Retrying**: Retrying.
	//
	// - **Abnormal**: Abnormal.
	//
	// - **Upgrade**: Upgrading.
	//
	// - **Locked**: Locked.
	//
	// - **Downgrade**: Downgrading.
	//
	// example:
	//
	// Migrating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tag search condition in JSON format.
	//
	// > You can call the **ListTagResources*	- operation to query the keys and values of tags.
	//
	// example:
	//
	// [     {         \"key\": \"testK\",         \"value\": \"testV\"     }  ]
	Tags *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// Specifies the query condition. Valid values:
	//
	// - **instance**: queries by DTS instance ID.
	//
	// - **name**: queries by DTS instance name. Fuzzy match is supported.
	//
	// - **srcRds**: queries by the ID of the source RDS instance.
	//
	// - **rds**: queries by the ID of the destination RDS instance.
	//
	// > You must specify the **Params*	- parameter to define the specific content of the query condition.
	//
	// example:
	//
	// instance
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// Specifies whether to exclude task objects from the response parameters (the **DbObject*	- parameter is not returned). Valid values:
	//
	// - **true**: Yes. The **DbObject*	- parameter is not included in the response.
	//
	// - **false**: No. The **DbObject*	- parameter is included in the response, which can improve the response speed of the operation.
	//
	// example:
	//
	// true
	WithoutDbList *bool `json:"WithoutDbList,omitempty" xml:"WithoutDbList,omitempty"`
	// Specifies whether the task is a seamless integration (Zero-ETL) task. Valid values:
	//
	// - **false**: No.
	//
	// - **true**: Yes.
	//
	// example:
	//
	// false
	ZeroEtlJob *bool `json:"ZeroEtlJob,omitempty" xml:"ZeroEtlJob,omitempty"`
}

func (s DescribeDtsJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDtsJobsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDtsJobsRequest) GetDedicatedClusterId() *string {
	return s.DedicatedClusterId
}

func (s *DescribeDtsJobsRequest) GetDestProductType() *string {
	return s.DestProductType
}

func (s *DescribeDtsJobsRequest) GetDtsBisLabel() *string {
	return s.DtsBisLabel
}

func (s *DescribeDtsJobsRequest) GetDtsInstanceId() *string {
	return s.DtsInstanceId
}

func (s *DescribeDtsJobsRequest) GetDtsJobId() *string {
	return s.DtsJobId
}

func (s *DescribeDtsJobsRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *DescribeDtsJobsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDtsJobsRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *DescribeDtsJobsRequest) GetJobType() *string {
	return s.JobType
}

func (s *DescribeDtsJobsRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *DescribeDtsJobsRequest) GetOrderDirection() *string {
	return s.OrderDirection
}

func (s *DescribeDtsJobsRequest) GetOwnerId() *string {
	return s.OwnerId
}

func (s *DescribeDtsJobsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDtsJobsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDtsJobsRequest) GetParams() *string {
	return s.Params
}

func (s *DescribeDtsJobsRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeDtsJobsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDtsJobsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDtsJobsRequest) GetSrcProductType() *string {
	return s.SrcProductType
}

func (s *DescribeDtsJobsRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeDtsJobsRequest) GetTags() *string {
	return s.Tags
}

func (s *DescribeDtsJobsRequest) GetType() *string {
	return s.Type
}

func (s *DescribeDtsJobsRequest) GetWithoutDbList() *bool {
	return s.WithoutDbList
}

func (s *DescribeDtsJobsRequest) GetZeroEtlJob() *bool {
	return s.ZeroEtlJob
}

func (s *DescribeDtsJobsRequest) SetDedicatedClusterId(v string) *DescribeDtsJobsRequest {
	s.DedicatedClusterId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetDestProductType(v string) *DescribeDtsJobsRequest {
	s.DestProductType = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetDtsBisLabel(v string) *DescribeDtsJobsRequest {
	s.DtsBisLabel = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetDtsInstanceId(v string) *DescribeDtsJobsRequest {
	s.DtsInstanceId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetDtsJobId(v string) *DescribeDtsJobsRequest {
	s.DtsJobId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetGroupId(v string) *DescribeDtsJobsRequest {
	s.GroupId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetInstanceId(v string) *DescribeDtsJobsRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetInstanceType(v string) *DescribeDtsJobsRequest {
	s.InstanceType = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetJobType(v string) *DescribeDtsJobsRequest {
	s.JobType = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetOrderColumn(v string) *DescribeDtsJobsRequest {
	s.OrderColumn = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetOrderDirection(v string) *DescribeDtsJobsRequest {
	s.OrderDirection = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetOwnerId(v string) *DescribeDtsJobsRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetPageNumber(v int32) *DescribeDtsJobsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetPageSize(v int32) *DescribeDtsJobsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetParams(v string) *DescribeDtsJobsRequest {
	s.Params = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetRegion(v string) *DescribeDtsJobsRequest {
	s.Region = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetRegionId(v string) *DescribeDtsJobsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetResourceGroupId(v string) *DescribeDtsJobsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetSrcProductType(v string) *DescribeDtsJobsRequest {
	s.SrcProductType = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetStatus(v string) *DescribeDtsJobsRequest {
	s.Status = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetTags(v string) *DescribeDtsJobsRequest {
	s.Tags = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetType(v string) *DescribeDtsJobsRequest {
	s.Type = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetWithoutDbList(v bool) *DescribeDtsJobsRequest {
	s.WithoutDbList = &v
	return s
}

func (s *DescribeDtsJobsRequest) SetZeroEtlJob(v bool) *DescribeDtsJobsRequest {
	s.ZeroEtlJob = &v
	return s
}

func (s *DescribeDtsJobsRequest) Validate() error {
	return dara.Validate(s)
}
