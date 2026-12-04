// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAndroidInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAndroidInstanceIds(v []*string) *DescribeAndroidInstancesRequest
	GetAndroidInstanceIds() []*string
	SetAndroidInstanceName(v string) *DescribeAndroidInstancesRequest
	GetAndroidInstanceName() *string
	SetAppManagePolicyId(v string) *DescribeAndroidInstancesRequest
	GetAppManagePolicyId() *string
	SetAuthorizedUserId(v string) *DescribeAndroidInstancesRequest
	GetAuthorizedUserId() *string
	SetBizRegionId(v string) *DescribeAndroidInstancesRequest
	GetBizRegionId() *string
	SetChargeType(v string) *DescribeAndroidInstancesRequest
	GetChargeType() *string
	SetInstanceGroupId(v string) *DescribeAndroidInstancesRequest
	GetInstanceGroupId() *string
	SetInstanceGroupIds(v []*string) *DescribeAndroidInstancesRequest
	GetInstanceGroupIds() []*string
	SetInstanceGroupName(v string) *DescribeAndroidInstancesRequest
	GetInstanceGroupName() *string
	SetInstanceVersion(v string) *DescribeAndroidInstancesRequest
	GetInstanceVersion() *string
	SetKeyPairId(v string) *DescribeAndroidInstancesRequest
	GetKeyPairId() *string
	SetMaxResults(v int32) *DescribeAndroidInstancesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeAndroidInstancesRequest
	GetNextToken() *string
	SetNodeId(v string) *DescribeAndroidInstancesRequest
	GetNodeId() *string
	SetNodeName(v string) *DescribeAndroidInstancesRequest
	GetNodeName() *string
	SetOfficeSiteIds(v []*string) *DescribeAndroidInstancesRequest
	GetOfficeSiteIds() []*string
	SetPrivateIpAddress(v string) *DescribeAndroidInstancesRequest
	GetPrivateIpAddress() *string
	SetQosRuleIds(v []*string) *DescribeAndroidInstancesRequest
	GetQosRuleIds() []*string
	SetSaleMode(v string) *DescribeAndroidInstancesRequest
	GetSaleMode() *string
	SetSortKey(v string) *DescribeAndroidInstancesRequest
	GetSortKey() *string
	SetSortType(v string) *DescribeAndroidInstancesRequest
	GetSortType() *string
	SetStatus(v string) *DescribeAndroidInstancesRequest
	GetStatus() *string
	SetTag(v []*DescribeAndroidInstancesRequestTag) *DescribeAndroidInstancesRequest
	GetTag() []*DescribeAndroidInstancesRequestTag
	SetZoneId(v string) *DescribeAndroidInstancesRequest
	GetZoneId() *string
}

type DescribeAndroidInstancesRequest struct {
	// The list of instance IDs.
	AndroidInstanceIds []*string `json:"AndroidInstanceIds,omitempty" xml:"AndroidInstanceIds,omitempty" type:"Repeated"`
	// The name of the instance.
	//
	// example:
	//
	// name
	AndroidInstanceName *string `json:"AndroidInstanceName,omitempty" xml:"AndroidInstanceName,omitempty"`
	// The ID of the application control rule.
	//
	// example:
	//
	// amp-shigvudbyeuib****
	AppManagePolicyId *string `json:"AppManagePolicyId,omitempty" xml:"AppManagePolicyId,omitempty"`
	// The ID of the user assigned to the instance, which is the Wuying convenience account ID.
	//
	// example:
	//
	// user
	AuthorizedUserId *string `json:"AuthorizedUserId,omitempty" xml:"AuthorizedUserId,omitempty"`
	// <props="china">The region ID. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/2807298.html) operation to query the list of regions where different versions of cloud phones (Instance Edition and Matrix Edition) are available for purchase.
	//
	// <props="intl">The region ID. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/2807298.html) operation to query the list of regions where cloud phones are available for purchase.
	//
	// example:
	//
	// cn-shanghai
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// The billing method.
	//
	// example:
	//
	// PostPaid
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The ID of the instance group.
	//
	// example:
	//
	// ag-25nt4kk9whjh****
	InstanceGroupId *string `json:"InstanceGroupId,omitempty" xml:"InstanceGroupId,omitempty"`
	// The list of instance group IDs.
	InstanceGroupIds []*string `json:"InstanceGroupIds,omitempty" xml:"InstanceGroupIds,omitempty" type:"Repeated"`
	// The name of the instance group.
	//
	// example:
	//
	// test
	InstanceGroupName *string `json:"InstanceGroupName,omitempty" xml:"InstanceGroupName,omitempty"`
	// The instance version. Default value: basic, which queries Wuying cloud phone instances.
	//
	// example:
	//
	// EnterpriseAi
	InstanceVersion *string `json:"InstanceVersion,omitempty" xml:"InstanceVersion,omitempty"`
	// The ID of the associated key pair.
	//
	// example:
	//
	// kp-5hh431emkpuoi****
	KeyPairId *string `json:"KeyPairId,omitempty" xml:"KeyPairId,omitempty"`
	// The maximum number of entries per page for paging. Valid values: 1 to 100. Default value: 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that specifies the starting position of the query. If you leave this parameter empty, the query starts from the beginning.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0pfERHZN5pu6kw9dGL5jves2FS9RLq****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// <props="china">The matrix ID.
	//
	// <props="intl">This parameter is not publicly available.
	//
	// example:
	//
	// node_id
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// <props="china">The name of the matrix.
	//
	// <props="intl">This parameter is not publicly available.
	//
	// example:
	//
	// node_name
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The ID of the cloud phone network.
	OfficeSiteIds []*string `json:"OfficeSiteIds,omitempty" xml:"OfficeSiteIds,omitempty" type:"Repeated"`
	// The private IP address of the instance.
	//
	// example:
	//
	// 10.0.162.136
	PrivateIpAddress *string `json:"PrivateIpAddress,omitempty" xml:"PrivateIpAddress,omitempty"`
	// The ID of the public network throttling rule group. This specifies the throttling rules for instances in the basic shared network.
	QosRuleIds []*string `json:"QosRuleIds,omitempty" xml:"QosRuleIds,omitempty" type:"Repeated"`
	// The sales mode.
	//
	// example:
	//
	// Instance
	SaleMode *string `json:"SaleMode,omitempty" xml:"SaleMode,omitempty"`
	// The sort key used when querying resources. This parameter must be used together with SortType. Valid values: CreationTime and ExpiredTime. A value of CreationTime sorts the results by creation time. A value of ExpiredTime sorts the results by expiration time. By default, the results are sorted in descending order of creation time.
	//
	// example:
	//
	// CreationTime
	SortKey *string `json:"SortKey,omitempty" xml:"SortKey,omitempty"`
	// The sort order. Default value: DESC. Valid values:
	//
	// - ASC: Ascending order.
	//
	// - DESC: Descending order.
	//
	// example:
	//
	// ASC
	SortType *string `json:"SortType,omitempty" xml:"SortType,omitempty"`
	// The instance status.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tags of the resource.
	Tag []*DescribeAndroidInstancesRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The zone ID. This parameter is optional. If you specify this parameter, only instances in the specified zone are returned. If you leave this parameter empty, instances are not filtered by zone.
	//
	// example:
	//
	// cn-hangzhou-b
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeAndroidInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAndroidInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeAndroidInstancesRequest) GetAndroidInstanceIds() []*string {
	return s.AndroidInstanceIds
}

func (s *DescribeAndroidInstancesRequest) GetAndroidInstanceName() *string {
	return s.AndroidInstanceName
}

func (s *DescribeAndroidInstancesRequest) GetAppManagePolicyId() *string {
	return s.AppManagePolicyId
}

func (s *DescribeAndroidInstancesRequest) GetAuthorizedUserId() *string {
	return s.AuthorizedUserId
}

func (s *DescribeAndroidInstancesRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *DescribeAndroidInstancesRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *DescribeAndroidInstancesRequest) GetInstanceGroupId() *string {
	return s.InstanceGroupId
}

func (s *DescribeAndroidInstancesRequest) GetInstanceGroupIds() []*string {
	return s.InstanceGroupIds
}

func (s *DescribeAndroidInstancesRequest) GetInstanceGroupName() *string {
	return s.InstanceGroupName
}

func (s *DescribeAndroidInstancesRequest) GetInstanceVersion() *string {
	return s.InstanceVersion
}

func (s *DescribeAndroidInstancesRequest) GetKeyPairId() *string {
	return s.KeyPairId
}

func (s *DescribeAndroidInstancesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeAndroidInstancesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeAndroidInstancesRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *DescribeAndroidInstancesRequest) GetNodeName() *string {
	return s.NodeName
}

func (s *DescribeAndroidInstancesRequest) GetOfficeSiteIds() []*string {
	return s.OfficeSiteIds
}

func (s *DescribeAndroidInstancesRequest) GetPrivateIpAddress() *string {
	return s.PrivateIpAddress
}

func (s *DescribeAndroidInstancesRequest) GetQosRuleIds() []*string {
	return s.QosRuleIds
}

func (s *DescribeAndroidInstancesRequest) GetSaleMode() *string {
	return s.SaleMode
}

func (s *DescribeAndroidInstancesRequest) GetSortKey() *string {
	return s.SortKey
}

func (s *DescribeAndroidInstancesRequest) GetSortType() *string {
	return s.SortType
}

func (s *DescribeAndroidInstancesRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeAndroidInstancesRequest) GetTag() []*DescribeAndroidInstancesRequestTag {
	return s.Tag
}

func (s *DescribeAndroidInstancesRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeAndroidInstancesRequest) SetAndroidInstanceIds(v []*string) *DescribeAndroidInstancesRequest {
	s.AndroidInstanceIds = v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetAndroidInstanceName(v string) *DescribeAndroidInstancesRequest {
	s.AndroidInstanceName = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetAppManagePolicyId(v string) *DescribeAndroidInstancesRequest {
	s.AppManagePolicyId = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetAuthorizedUserId(v string) *DescribeAndroidInstancesRequest {
	s.AuthorizedUserId = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetBizRegionId(v string) *DescribeAndroidInstancesRequest {
	s.BizRegionId = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetChargeType(v string) *DescribeAndroidInstancesRequest {
	s.ChargeType = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetInstanceGroupId(v string) *DescribeAndroidInstancesRequest {
	s.InstanceGroupId = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetInstanceGroupIds(v []*string) *DescribeAndroidInstancesRequest {
	s.InstanceGroupIds = v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetInstanceGroupName(v string) *DescribeAndroidInstancesRequest {
	s.InstanceGroupName = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetInstanceVersion(v string) *DescribeAndroidInstancesRequest {
	s.InstanceVersion = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetKeyPairId(v string) *DescribeAndroidInstancesRequest {
	s.KeyPairId = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetMaxResults(v int32) *DescribeAndroidInstancesRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetNextToken(v string) *DescribeAndroidInstancesRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetNodeId(v string) *DescribeAndroidInstancesRequest {
	s.NodeId = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetNodeName(v string) *DescribeAndroidInstancesRequest {
	s.NodeName = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetOfficeSiteIds(v []*string) *DescribeAndroidInstancesRequest {
	s.OfficeSiteIds = v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetPrivateIpAddress(v string) *DescribeAndroidInstancesRequest {
	s.PrivateIpAddress = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetQosRuleIds(v []*string) *DescribeAndroidInstancesRequest {
	s.QosRuleIds = v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetSaleMode(v string) *DescribeAndroidInstancesRequest {
	s.SaleMode = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetSortKey(v string) *DescribeAndroidInstancesRequest {
	s.SortKey = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetSortType(v string) *DescribeAndroidInstancesRequest {
	s.SortType = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetStatus(v string) *DescribeAndroidInstancesRequest {
	s.Status = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetTag(v []*DescribeAndroidInstancesRequestTag) *DescribeAndroidInstancesRequest {
	s.Tag = v
	return s
}

func (s *DescribeAndroidInstancesRequest) SetZoneId(v string) *DescribeAndroidInstancesRequest {
	s.ZoneId = &v
	return s
}

func (s *DescribeAndroidInstancesRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAndroidInstancesRequestTag struct {
	// The tag key.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeAndroidInstancesRequestTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeAndroidInstancesRequestTag) GoString() string {
	return s.String()
}

func (s *DescribeAndroidInstancesRequestTag) GetKey() *string {
	return s.Key
}

func (s *DescribeAndroidInstancesRequestTag) GetValue() *string {
	return s.Value
}

func (s *DescribeAndroidInstancesRequestTag) SetKey(v string) *DescribeAndroidInstancesRequestTag {
	s.Key = &v
	return s
}

func (s *DescribeAndroidInstancesRequestTag) SetValue(v string) *DescribeAndroidInstancesRequestTag {
	s.Value = &v
	return s
}

func (s *DescribeAndroidInstancesRequestTag) Validate() error {
	return dara.Validate(s)
}
