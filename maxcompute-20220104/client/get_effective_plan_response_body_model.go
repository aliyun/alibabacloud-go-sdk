// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEffectivePlanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetEffectivePlanResponseBodyData) *GetEffectivePlanResponseBody
	GetData() *GetEffectivePlanResponseBodyData
	SetErrorCode(v string) *GetEffectivePlanResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetEffectivePlanResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetEffectivePlanResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetEffectivePlanResponseBody
	GetRequestId() *string
}

type GetEffectivePlanResponseBody struct {
	// The information about the currently active quota plan.
	Data *GetEffectivePlanResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID, which can be used to locate server-side call logs.
	//
	// example:
	//
	// EFAB5AA9-394A-5B28-81FB-A32F03C4DD13
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetEffectivePlanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBody) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBody) GetData() *GetEffectivePlanResponseBodyData {
	return s.Data
}

func (s *GetEffectivePlanResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetEffectivePlanResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetEffectivePlanResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetEffectivePlanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetEffectivePlanResponseBody) SetData(v *GetEffectivePlanResponseBodyData) *GetEffectivePlanResponseBody {
	s.Data = v
	return s
}

func (s *GetEffectivePlanResponseBody) SetErrorCode(v string) *GetEffectivePlanResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetEffectivePlanResponseBody) SetErrorMsg(v string) *GetEffectivePlanResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetEffectivePlanResponseBody) SetHttpCode(v int32) *GetEffectivePlanResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetEffectivePlanResponseBody) SetRequestId(v string) *GetEffectivePlanResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetEffectivePlanResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEffectivePlanResponseBodyData struct {
	// The time when the plan was created, in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-11-01 08:00:00
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The name of the currently active quota plan.
	//
	// example:
	//
	// daytime_plan
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The quota groups and their configurations in the quota plan.
	Quota *GetEffectivePlanResponseBodyDataQuota `json:"quota,omitempty" xml:"quota,omitempty" type:"Struct"`
}

func (s GetEffectivePlanResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyData) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetEffectivePlanResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetEffectivePlanResponseBodyData) GetQuota() *GetEffectivePlanResponseBodyDataQuota {
	return s.Quota
}

func (s *GetEffectivePlanResponseBodyData) SetCreateTime(v string) *GetEffectivePlanResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyData) SetName(v string) *GetEffectivePlanResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetEffectivePlanResponseBodyData) SetQuota(v *GetEffectivePlanResponseBodyDataQuota) *GetEffectivePlanResponseBodyData {
	s.Quota = v
	return s
}

func (s *GetEffectivePlanResponseBodyData) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEffectivePlanResponseBodyDataQuota struct {
	// The billing configuration of the quota.
	BillingPolicy *GetEffectivePlanResponseBodyDataQuotaBillingPolicy `json:"billingPolicy,omitempty" xml:"billingPolicy,omitempty" type:"Struct"`
	// The name of the compute cluster to which the quota belongs.
	//
	// example:
	//
	// example_cluster
	Cluster *string `json:"cluster,omitempty" xml:"cluster,omitempty"`
	// The UNIX timestamp when the quota was created, in milliseconds.
	//
	// example:
	//
	// 1793520000000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The ID of the user who created the quota.
	//
	// example:
	//
	// 1234567890123456
	CreatorId *string `json:"creatorId,omitempty" xml:"creatorId,omitempty"`
	// The name of the resource group to which the quota belongs.
	//
	// example:
	//
	// example_group
	GroupName *string `json:"groupName,omitempty" xml:"groupName,omitempty"`
	// The quota identifier.
	//
	// example:
	//
	// quota_example_001
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The quota name in the quota configuration.
	//
	// example:
	//
	// example_quota
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The display name of the quota.
	//
	// example:
	//
	// example_quota
	NickName *string `json:"nickName,omitempty" xml:"nickName,omitempty"`
	// The extended configuration, which depends on the quota type.
	//
	// example:
	//
	// {}
	Parameter interface{} `json:"parameter,omitempty" xml:"parameter,omitempty"`
	// The ID of the parent quota to which the quota belongs.
	//
	// example:
	//
	// quota_example_001
	ParentId *string `json:"parentId,omitempty" xml:"parentId,omitempty"`
	// The ID of the region where the quota resides.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The sales tag information associated with the purchased resources.
	SaleTag *GetEffectivePlanResponseBodyDataQuotaSaleTag `json:"saleTag,omitempty" xml:"saleTag,omitempty" type:"Struct"`
	// The scheduling status of the quota plan, including the current plan and the next plan.
	ScheduleInfo *GetEffectivePlanResponseBodyDataQuotaScheduleInfo `json:"scheduleInfo,omitempty" xml:"scheduleInfo,omitempty" type:"Struct"`
	// The quota status. ON indicates that the quota is enabled, and OFF indicates that the quota is disabled.
	//
	// example:
	//
	// ON
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The configurations of each sub-quota in the quota group.
	SubQuotaInfoList []*GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList `json:"subQuotaInfoList,omitempty" xml:"subQuotaInfoList,omitempty" type:"Repeated"`
	// The quota preference tag of the scheduler.
	//
	// example:
	//
	// example_tag
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty"`
	// The ID of the MaxCompute tenant to which the quota belongs.
	//
	// example:
	//
	// 123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The compute resource system type corresponding to the quota.
	//
	// example:
	//
	// FUXI_OFFLINE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The configuration version of the quota.
	//
	// example:
	//
	// 1
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuota) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuota) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetBillingPolicy() *GetEffectivePlanResponseBodyDataQuotaBillingPolicy {
	return s.BillingPolicy
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetCluster() *string {
	return s.Cluster
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetCreatorId() *string {
	return s.CreatorId
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetGroupName() *string {
	return s.GroupName
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetId() *string {
	return s.Id
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetName() *string {
	return s.Name
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetNickName() *string {
	return s.NickName
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetParameter() interface{} {
	return s.Parameter
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetParentId() *string {
	return s.ParentId
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetRegionId() *string {
	return s.RegionId
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetSaleTag() *GetEffectivePlanResponseBodyDataQuotaSaleTag {
	return s.SaleTag
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetScheduleInfo() *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	return s.ScheduleInfo
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetStatus() *string {
	return s.Status
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetSubQuotaInfoList() []*GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	return s.SubQuotaInfoList
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetTag() *string {
	return s.Tag
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetTenantId() *string {
	return s.TenantId
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetType() *string {
	return s.Type
}

func (s *GetEffectivePlanResponseBodyDataQuota) GetVersion() *string {
	return s.Version
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetBillingPolicy(v *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) *GetEffectivePlanResponseBodyDataQuota {
	s.BillingPolicy = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetCluster(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.Cluster = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetCreateTime(v int64) *GetEffectivePlanResponseBodyDataQuota {
	s.CreateTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetCreatorId(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.CreatorId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetGroupName(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.GroupName = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetId(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.Id = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetName(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.Name = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetNickName(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.NickName = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetParameter(v interface{}) *GetEffectivePlanResponseBodyDataQuota {
	s.Parameter = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetParentId(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.ParentId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetRegionId(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.RegionId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetSaleTag(v *GetEffectivePlanResponseBodyDataQuotaSaleTag) *GetEffectivePlanResponseBodyDataQuota {
	s.SaleTag = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetScheduleInfo(v *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) *GetEffectivePlanResponseBodyDataQuota {
	s.ScheduleInfo = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetStatus(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.Status = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetSubQuotaInfoList(v []*GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) *GetEffectivePlanResponseBodyDataQuota {
	s.SubQuotaInfoList = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetTag(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.Tag = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetTenantId(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.TenantId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetType(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.Type = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) SetVersion(v string) *GetEffectivePlanResponseBodyDataQuota {
	s.Version = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuota) Validate() error {
	if s.BillingPolicy != nil {
		if err := s.BillingPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.SaleTag != nil {
		if err := s.SaleTag.Validate(); err != nil {
			return err
		}
	}
	if s.ScheduleInfo != nil {
		if err := s.ScheduleInfo.Validate(); err != nil {
			return err
		}
	}
	if s.SubQuotaInfoList != nil {
		for _, item := range s.SubQuotaInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEffectivePlanResponseBodyDataQuotaBillingPolicy struct {
	// The billable methods of the quota. A value of PAYASYOUGO indicates the pay-as-you-go billing method.
	//
	// example:
	//
	// PAYASYOUGO
	BillingMethod *string `json:"billingMethod,omitempty" xml:"billingMethod,omitempty"`
	// The ID of the associated billing instance.
	//
	// example:
	//
	// 1234567890
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The specification code of the MaxCompute order.
	//
	// example:
	//
	// example_spec
	OdpsSpecCode *string `json:"odpsSpecCode,omitempty" xml:"odpsSpecCode,omitempty"`
	// The ID of the associated order.
	//
	// example:
	//
	// 1234567890
	OrderId *string `json:"orderId,omitempty" xml:"orderId,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuotaBillingPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuotaBillingPolicy) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) GetBillingMethod() *string {
	return s.BillingMethod
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) GetOdpsSpecCode() *string {
	return s.OdpsSpecCode
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) GetOrderId() *string {
	return s.OrderId
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) SetBillingMethod(v string) *GetEffectivePlanResponseBodyDataQuotaBillingPolicy {
	s.BillingMethod = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) SetInstanceId(v string) *GetEffectivePlanResponseBodyDataQuotaBillingPolicy {
	s.InstanceId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) SetOdpsSpecCode(v string) *GetEffectivePlanResponseBodyDataQuotaBillingPolicy {
	s.OdpsSpecCode = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) SetOrderId(v string) *GetEffectivePlanResponseBodyDataQuotaBillingPolicy {
	s.OrderId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaBillingPolicy) Validate() error {
	return dara.Validate(s)
}

type GetEffectivePlanResponseBodyDataQuotaSaleTag struct {
	// The list of IDs of the associated purchased resources.
	ResourceIds []*string `json:"resourceIds,omitempty" xml:"resourceIds,omitempty" type:"Repeated"`
	// The type of the purchased resource.
	//
	// example:
	//
	// example_resource_type
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuotaSaleTag) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuotaSaleTag) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuotaSaleTag) GetResourceIds() []*string {
	return s.ResourceIds
}

func (s *GetEffectivePlanResponseBodyDataQuotaSaleTag) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetEffectivePlanResponseBodyDataQuotaSaleTag) SetResourceIds(v []*string) *GetEffectivePlanResponseBodyDataQuotaSaleTag {
	s.ResourceIds = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSaleTag) SetResourceType(v string) *GetEffectivePlanResponseBodyDataQuotaSaleTag {
	s.ResourceType = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSaleTag) Validate() error {
	return dara.Validate(s)
}

type GetEffectivePlanResponseBodyDataQuotaScheduleInfo struct {
	// The name of the quota plan that is currently in effect based on the scheduling rule.
	//
	// example:
	//
	// daytime_plan
	CurrPlan *string `json:"currPlan,omitempty" xml:"currPlan,omitempty"`
	// The effective time of the current scheduling plan, in the 24-hour HH:mm:ss format.
	//
	// example:
	//
	// 08:00:00
	CurrTime *string `json:"currTime,omitempty" xml:"currTime,omitempty"`
	// The name of the quota plan that will take effect in the next scheduling.
	//
	// example:
	//
	// night_plan
	NextPlan *string `json:"nextPlan,omitempty" xml:"nextPlan,omitempty"`
	// The effective time of the next scheduling plan, in the 24-hour HH:mm:ss format.
	//
	// example:
	//
	// 20:00:00
	NextTime *string `json:"nextTime,omitempty" xml:"nextTime,omitempty"`
	// The name of the quota plan that is manually triggered to take effect.
	//
	// example:
	//
	// manual_plan
	OncePlan *string `json:"oncePlan,omitempty" xml:"oncePlan,omitempty"`
	// The time when the quota plan is manually triggered to take effect, in the 24-hour HH:mm:ss format.
	//
	// example:
	//
	// 12:00:00
	OnceTime *string `json:"onceTime,omitempty" xml:"onceTime,omitempty"`
	// The name of the operator who manually triggers the quota plan to take effect.
	//
	// example:
	//
	// example_operator
	OperatorName *string `json:"operatorName,omitempty" xml:"operatorName,omitempty"`
	// The time zone identifier used for the scheduling time.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuotaScheduleInfo) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetCurrPlan() *string {
	return s.CurrPlan
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetCurrTime() *string {
	return s.CurrTime
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetNextPlan() *string {
	return s.NextPlan
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetNextTime() *string {
	return s.NextTime
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetOncePlan() *string {
	return s.OncePlan
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetOnceTime() *string {
	return s.OnceTime
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetOperatorName() *string {
	return s.OperatorName
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) GetTimezone() *string {
	return s.Timezone
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetCurrPlan(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.CurrPlan = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetCurrTime(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.CurrTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetNextPlan(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.NextPlan = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetNextTime(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.NextTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetOncePlan(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.OncePlan = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetOnceTime(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.OnceTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetOperatorName(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.OperatorName = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) SetTimezone(v string) *GetEffectivePlanResponseBodyDataQuotaScheduleInfo {
	s.Timezone = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaScheduleInfo) Validate() error {
	return dara.Validate(s)
}

type GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList struct {
	// The billing configuration of the quota.
	BillingPolicy *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy `json:"billingPolicy,omitempty" xml:"billingPolicy,omitempty" type:"Struct"`
	// The name of the compute cluster to which the quota belongs.
	//
	// example:
	//
	// example_cluster
	Cluster *string `json:"cluster,omitempty" xml:"cluster,omitempty"`
	// The UNIX timestamp when the quota was created, in milliseconds.
	//
	// example:
	//
	// 1793520000000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The ID of the user who created the quota.
	//
	// example:
	//
	// 1234567890123456
	CreatorId *string `json:"creatorId,omitempty" xml:"creatorId,omitempty"`
	// The name of the resource group to which the quota belongs.
	//
	// example:
	//
	// example_group
	GroupName *string `json:"groupName,omitempty" xml:"groupName,omitempty"`
	// The quota identifier.
	//
	// example:
	//
	// quota_example_001
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The quota name in the quota configuration.
	//
	// example:
	//
	// example_quota
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The display name of the quota.
	//
	// example:
	//
	// example_quota
	NickName *string `json:"nickName,omitempty" xml:"nickName,omitempty"`
	// The extended configuration, which depends on the quota type.
	//
	// example:
	//
	// {}
	Parameter interface{} `json:"parameter,omitempty" xml:"parameter,omitempty"`
	// The ID of the parent quota to which the quota belongs.
	//
	// example:
	//
	// quota_example_001
	ParentId *string `json:"parentId,omitempty" xml:"parentId,omitempty"`
	// The ID of the region where the quota resides.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The sales tag information associated with the purchased resources.
	SaleTag *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag `json:"saleTag,omitempty" xml:"saleTag,omitempty" type:"Struct"`
	// The scheduling status of the quota plan, including the current plan and the next plan.
	ScheduleInfo *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo `json:"scheduleInfo,omitempty" xml:"scheduleInfo,omitempty" type:"Struct"`
	// The quota status. ON indicates that the quota is enabled, and OFF indicates that the quota is disabled.
	//
	// example:
	//
	// ON
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The quota preference tag of the scheduler.
	//
	// example:
	//
	// example_tag
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty"`
	// The ID of the MaxCompute tenant to which the quota belongs.
	//
	// example:
	//
	// 123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The compute resource system type corresponding to the quota.
	//
	// example:
	//
	// FUXI_OFFLINE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The configuration version of the quota.
	//
	// example:
	//
	// 1
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetBillingPolicy() *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy {
	return s.BillingPolicy
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetCluster() *string {
	return s.Cluster
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetCreatorId() *string {
	return s.CreatorId
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetGroupName() *string {
	return s.GroupName
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetId() *string {
	return s.Id
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetName() *string {
	return s.Name
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetNickName() *string {
	return s.NickName
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetParameter() interface{} {
	return s.Parameter
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetParentId() *string {
	return s.ParentId
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetRegionId() *string {
	return s.RegionId
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetSaleTag() *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag {
	return s.SaleTag
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetScheduleInfo() *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	return s.ScheduleInfo
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetStatus() *string {
	return s.Status
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetTag() *string {
	return s.Tag
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetTenantId() *string {
	return s.TenantId
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetType() *string {
	return s.Type
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) GetVersion() *string {
	return s.Version
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetBillingPolicy(v *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.BillingPolicy = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetCluster(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Cluster = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetCreateTime(v int64) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.CreateTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetCreatorId(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.CreatorId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetGroupName(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.GroupName = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetId(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Id = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetName(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Name = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetNickName(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.NickName = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetParameter(v interface{}) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Parameter = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetParentId(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.ParentId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetRegionId(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.RegionId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetSaleTag(v *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.SaleTag = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetScheduleInfo(v *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.ScheduleInfo = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetStatus(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Status = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetTag(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Tag = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetTenantId(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.TenantId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetType(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Type = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) SetVersion(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList {
	s.Version = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoList) Validate() error {
	if s.BillingPolicy != nil {
		if err := s.BillingPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.SaleTag != nil {
		if err := s.SaleTag.Validate(); err != nil {
			return err
		}
	}
	if s.ScheduleInfo != nil {
		if err := s.ScheduleInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy struct {
	// The billable methods of the quota. A value of PAYASYOUGO indicates the pay-as-you-go billing method.
	//
	// example:
	//
	// PAYASYOUGO
	BillingMethod *string `json:"billingMethod,omitempty" xml:"billingMethod,omitempty"`
	// The ID of the associated billing instance.
	//
	// example:
	//
	// 1234567890
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The specification code of the MaxCompute order.
	//
	// example:
	//
	// example_spec
	OdpsSpecCode *string `json:"odpsSpecCode,omitempty" xml:"odpsSpecCode,omitempty"`
	// The ID of the associated order.
	//
	// example:
	//
	// 1234567890
	OrderId *string `json:"orderId,omitempty" xml:"orderId,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) GetBillingMethod() *string {
	return s.BillingMethod
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) GetOdpsSpecCode() *string {
	return s.OdpsSpecCode
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) GetOrderId() *string {
	return s.OrderId
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) SetBillingMethod(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy {
	s.BillingMethod = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) SetInstanceId(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy {
	s.InstanceId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) SetOdpsSpecCode(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy {
	s.OdpsSpecCode = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) SetOrderId(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy {
	s.OrderId = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListBillingPolicy) Validate() error {
	return dara.Validate(s)
}

type GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag struct {
	// The list of IDs of the associated purchased resources.
	ResourceIds []*string `json:"resourceIds,omitempty" xml:"resourceIds,omitempty" type:"Repeated"`
	// The type of the purchased resource.
	//
	// example:
	//
	// example_resource_type
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) GetResourceIds() []*string {
	return s.ResourceIds
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) SetResourceIds(v []*string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag {
	s.ResourceIds = v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) SetResourceType(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag {
	s.ResourceType = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListSaleTag) Validate() error {
	return dara.Validate(s)
}

type GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo struct {
	// The name of the quota plan that is currently in effect based on the scheduling rule.
	//
	// example:
	//
	// daytime_plan
	CurrPlan *string `json:"currPlan,omitempty" xml:"currPlan,omitempty"`
	// The effective time of the current scheduling plan, in the 24-hour HH:mm:ss format.
	//
	// example:
	//
	// 08:00:00
	CurrTime *string `json:"currTime,omitempty" xml:"currTime,omitempty"`
	// The name of the quota plan that will take effect in the next scheduling.
	//
	// example:
	//
	// night_plan
	NextPlan *string `json:"nextPlan,omitempty" xml:"nextPlan,omitempty"`
	// The effective time of the next scheduling plan, in the 24-hour HH:mm:ss format.
	//
	// example:
	//
	// 20:00:00
	NextTime *string `json:"nextTime,omitempty" xml:"nextTime,omitempty"`
	// The name of the quota plan that is manually triggered to take effect.
	//
	// example:
	//
	// manual_plan
	OncePlan *string `json:"oncePlan,omitempty" xml:"oncePlan,omitempty"`
	// The time when the quota plan is manually triggered to take effect, in the 24-hour HH:mm:ss format.
	//
	// example:
	//
	// 12:00:00
	OnceTime *string `json:"onceTime,omitempty" xml:"onceTime,omitempty"`
	// The name of the operator who manually triggers the quota plan to take effect.
	//
	// example:
	//
	// example_operator
	OperatorName *string `json:"operatorName,omitempty" xml:"operatorName,omitempty"`
	// The time zone identifier used for the scheduling time.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetCurrPlan() *string {
	return s.CurrPlan
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetCurrTime() *string {
	return s.CurrTime
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetNextPlan() *string {
	return s.NextPlan
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetNextTime() *string {
	return s.NextTime
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetOncePlan() *string {
	return s.OncePlan
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetOnceTime() *string {
	return s.OnceTime
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetOperatorName() *string {
	return s.OperatorName
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) GetTimezone() *string {
	return s.Timezone
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetCurrPlan(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.CurrPlan = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetCurrTime(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.CurrTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetNextPlan(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.NextPlan = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetNextTime(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.NextTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetOncePlan(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.OncePlan = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetOnceTime(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.OnceTime = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetOperatorName(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.OperatorName = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) SetTimezone(v string) *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo {
	s.Timezone = &v
	return s
}

func (s *GetEffectivePlanResponseBodyDataQuotaSubQuotaInfoListScheduleInfo) Validate() error {
	return dara.Validate(s)
}
