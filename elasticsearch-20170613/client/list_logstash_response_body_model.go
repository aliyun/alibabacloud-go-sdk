// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLogstashResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v *ListLogstashResponseBodyHeaders) *ListLogstashResponseBody
	GetHeaders() *ListLogstashResponseBodyHeaders
	SetRequestId(v string) *ListLogstashResponseBody
	GetRequestId() *string
	SetResult(v []*ListLogstashResponseBodyResult) *ListLogstashResponseBody
	GetResult() []*ListLogstashResponseBodyResult
}

type ListLogstashResponseBody struct {
	// The request headers.
	Headers *ListLogstashResponseBodyHeaders `json:"Headers,omitempty" xml:"Headers,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// AC442F2F-5068-4434-AA21-E78947A9****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of instances returned by the current request.
	Result []*ListLogstashResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Repeated"`
}

func (s ListLogstashResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLogstashResponseBody) GoString() string {
	return s.String()
}

func (s *ListLogstashResponseBody) GetHeaders() *ListLogstashResponseBodyHeaders {
	return s.Headers
}

func (s *ListLogstashResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLogstashResponseBody) GetResult() []*ListLogstashResponseBodyResult {
	return s.Result
}

func (s *ListLogstashResponseBody) SetHeaders(v *ListLogstashResponseBodyHeaders) *ListLogstashResponseBody {
	s.Headers = v
	return s
}

func (s *ListLogstashResponseBody) SetRequestId(v string) *ListLogstashResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLogstashResponseBody) SetResult(v []*ListLogstashResponseBodyResult) *ListLogstashResponseBody {
	s.Result = v
	return s
}

func (s *ListLogstashResponseBody) Validate() error {
	if s.Headers != nil {
		if err := s.Headers.Validate(); err != nil {
			return err
		}
	}
	if s.Result != nil {
		for _, item := range s.Result {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLogstashResponseBodyHeaders struct {
	// The total number of instances.
	//
	// example:
	//
	// 10
	XTotalCount *int32 `json:"X-Total-Count,omitempty" xml:"X-Total-Count,omitempty"`
}

func (s ListLogstashResponseBodyHeaders) String() string {
	return dara.Prettify(s)
}

func (s ListLogstashResponseBodyHeaders) GoString() string {
	return s.String()
}

func (s *ListLogstashResponseBodyHeaders) GetXTotalCount() *int32 {
	return s.XTotalCount
}

func (s *ListLogstashResponseBodyHeaders) SetXTotalCount(v int32) *ListLogstashResponseBodyHeaders {
	s.XTotalCount = &v
	return s
}

func (s *ListLogstashResponseBodyHeaders) Validate() error {
	return dara.Validate(s)
}

type ListLogstashResponseBodyResult struct {
	// The instance tags.
	Tags []*ListLogstashResponseBodyResultTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The time when the instance was created.
	//
	// example:
	//
	// 2018-07-13T03:58:07.253Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The name of the instance.
	//
	// example:
	//
	// ls-cn-abc
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The expiration time of the subscription instance.
	//
	// example:
	//
	// 4928745600000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// ls-cn-n6w1o5jq****
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The network configurations.
	NetworkConfig *ListLogstashResponseBodyResultNetworkConfig `json:"networkConfig,omitempty" xml:"networkConfig,omitempty" type:"Struct"`
	// The number of nodes in the instance.
	//
	// example:
	//
	// 2
	NodeAmount *int32 `json:"nodeAmount,omitempty" xml:"nodeAmount,omitempty"`
	// The configurations of the data node.
	NodeSpec *ListLogstashResponseBodyResultNodeSpec `json:"nodeSpec,omitempty" xml:"nodeSpec,omitempty" type:"Struct"`
	// The billing method of the instance. Valid values:
	//
	// - prepaid: subscription.
	//
	// - postpaid: pay-as-you-go.
	//
	// example:
	//
	// postpaid
	PaymentType *string `json:"paymentType,omitempty" xml:"paymentType,omitempty"`
	// The ID of the resource group to which the Logstash instance belongs.
	//
	// example:
	//
	// rg-acfm2h5vbzd****
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The status of the instance. Valid values:
	//
	// - active: normal.
	//
	// - activating: activating.
	//
	// - inactive: frozen.
	//
	// - invalid: invalid.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The time when the instance was last updated.
	//
	// example:
	//
	// 2018-07-18T10:10:04.484Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The version of the instance. Only 6.7.0_with_X-Pack and 7.4.0_with_X-Pack are supported.
	//
	// example:
	//
	// 6.7.0_with_X-Pack
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListLogstashResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s ListLogstashResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListLogstashResponseBodyResult) GetTags() []*ListLogstashResponseBodyResultTags {
	return s.Tags
}

func (s *ListLogstashResponseBodyResult) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListLogstashResponseBodyResult) GetDescription() *string {
	return s.Description
}

func (s *ListLogstashResponseBodyResult) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListLogstashResponseBodyResult) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListLogstashResponseBodyResult) GetNetworkConfig() *ListLogstashResponseBodyResultNetworkConfig {
	return s.NetworkConfig
}

func (s *ListLogstashResponseBodyResult) GetNodeAmount() *int32 {
	return s.NodeAmount
}

func (s *ListLogstashResponseBodyResult) GetNodeSpec() *ListLogstashResponseBodyResultNodeSpec {
	return s.NodeSpec
}

func (s *ListLogstashResponseBodyResult) GetPaymentType() *string {
	return s.PaymentType
}

func (s *ListLogstashResponseBodyResult) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListLogstashResponseBodyResult) GetStatus() *string {
	return s.Status
}

func (s *ListLogstashResponseBodyResult) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListLogstashResponseBodyResult) GetVersion() *string {
	return s.Version
}

func (s *ListLogstashResponseBodyResult) SetTags(v []*ListLogstashResponseBodyResultTags) *ListLogstashResponseBodyResult {
	s.Tags = v
	return s
}

func (s *ListLogstashResponseBodyResult) SetCreatedAt(v string) *ListLogstashResponseBodyResult {
	s.CreatedAt = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetDescription(v string) *ListLogstashResponseBodyResult {
	s.Description = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetEndTime(v int64) *ListLogstashResponseBodyResult {
	s.EndTime = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetInstanceId(v string) *ListLogstashResponseBodyResult {
	s.InstanceId = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetNetworkConfig(v *ListLogstashResponseBodyResultNetworkConfig) *ListLogstashResponseBodyResult {
	s.NetworkConfig = v
	return s
}

func (s *ListLogstashResponseBodyResult) SetNodeAmount(v int32) *ListLogstashResponseBodyResult {
	s.NodeAmount = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetNodeSpec(v *ListLogstashResponseBodyResultNodeSpec) *ListLogstashResponseBodyResult {
	s.NodeSpec = v
	return s
}

func (s *ListLogstashResponseBodyResult) SetPaymentType(v string) *ListLogstashResponseBodyResult {
	s.PaymentType = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetResourceGroupId(v string) *ListLogstashResponseBodyResult {
	s.ResourceGroupId = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetStatus(v string) *ListLogstashResponseBodyResult {
	s.Status = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetUpdatedAt(v string) *ListLogstashResponseBodyResult {
	s.UpdatedAt = &v
	return s
}

func (s *ListLogstashResponseBodyResult) SetVersion(v string) *ListLogstashResponseBodyResult {
	s.Version = &v
	return s
}

func (s *ListLogstashResponseBodyResult) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NetworkConfig != nil {
		if err := s.NetworkConfig.Validate(); err != nil {
			return err
		}
	}
	if s.NodeSpec != nil {
		if err := s.NodeSpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListLogstashResponseBodyResultTags struct {
	// The tag key.
	//
	// example:
	//
	// env
	TagKey *string `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	// The tag value.
	//
	// example:
	//
	// dev
	TagValue *string `json:"TagValue,omitempty" xml:"TagValue,omitempty"`
}

func (s ListLogstashResponseBodyResultTags) String() string {
	return dara.Prettify(s)
}

func (s ListLogstashResponseBodyResultTags) GoString() string {
	return s.String()
}

func (s *ListLogstashResponseBodyResultTags) GetTagKey() *string {
	return s.TagKey
}

func (s *ListLogstashResponseBodyResultTags) GetTagValue() *string {
	return s.TagValue
}

func (s *ListLogstashResponseBodyResultTags) SetTagKey(v string) *ListLogstashResponseBodyResultTags {
	s.TagKey = &v
	return s
}

func (s *ListLogstashResponseBodyResultTags) SetTagValue(v string) *ListLogstashResponseBodyResultTags {
	s.TagValue = &v
	return s
}

func (s *ListLogstashResponseBodyResultTags) Validate() error {
	return dara.Validate(s)
}

type ListLogstashResponseBodyResultNetworkConfig struct {
	// The network type. Only VPC is supported.
	//
	// example:
	//
	// vpc
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The ID of the virtual private cloud (VPC).
	//
	// example:
	//
	// vpc-abc
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// The zone where the instance is deployed.
	//
	// example:
	//
	// cn-hangzhou-*
	VsArea *string `json:"vsArea,omitempty" xml:"vsArea,omitempty"`
	// The ID of the vSwitch.
	//
	// example:
	//
	// vsw-def
	VswitchId *string `json:"vswitchId,omitempty" xml:"vswitchId,omitempty"`
}

func (s ListLogstashResponseBodyResultNetworkConfig) String() string {
	return dara.Prettify(s)
}

func (s ListLogstashResponseBodyResultNetworkConfig) GoString() string {
	return s.String()
}

func (s *ListLogstashResponseBodyResultNetworkConfig) GetType() *string {
	return s.Type
}

func (s *ListLogstashResponseBodyResultNetworkConfig) GetVpcId() *string {
	return s.VpcId
}

func (s *ListLogstashResponseBodyResultNetworkConfig) GetVsArea() *string {
	return s.VsArea
}

func (s *ListLogstashResponseBodyResultNetworkConfig) GetVswitchId() *string {
	return s.VswitchId
}

func (s *ListLogstashResponseBodyResultNetworkConfig) SetType(v string) *ListLogstashResponseBodyResultNetworkConfig {
	s.Type = &v
	return s
}

func (s *ListLogstashResponseBodyResultNetworkConfig) SetVpcId(v string) *ListLogstashResponseBodyResultNetworkConfig {
	s.VpcId = &v
	return s
}

func (s *ListLogstashResponseBodyResultNetworkConfig) SetVsArea(v string) *ListLogstashResponseBodyResultNetworkConfig {
	s.VsArea = &v
	return s
}

func (s *ListLogstashResponseBodyResultNetworkConfig) SetVswitchId(v string) *ListLogstashResponseBodyResultNetworkConfig {
	s.VswitchId = &v
	return s
}

func (s *ListLogstashResponseBodyResultNetworkConfig) Validate() error {
	return dara.Validate(s)
}

type ListLogstashResponseBodyResultNodeSpec struct {
	// The disk size of the node.
	//
	// example:
	//
	// 50
	Disk *int32 `json:"disk,omitempty" xml:"disk,omitempty"`
	// Specifies whether disk encryption is enabled. Valid values:
	//
	// - true: enabled.
	//
	// - false: disabled.
	//
	// example:
	//
	// false
	DiskEncryption *bool `json:"diskEncryption,omitempty" xml:"diskEncryption,omitempty"`
	// The disk type.
	//
	// example:
	//
	// cloud_ssd
	DiskType *string `json:"diskType,omitempty" xml:"diskType,omitempty"`
	// The node specifications.
	//
	// example:
	//
	// logstash.n4.small
	Spec *string `json:"spec,omitempty" xml:"spec,omitempty"`
}

func (s ListLogstashResponseBodyResultNodeSpec) String() string {
	return dara.Prettify(s)
}

func (s ListLogstashResponseBodyResultNodeSpec) GoString() string {
	return s.String()
}

func (s *ListLogstashResponseBodyResultNodeSpec) GetDisk() *int32 {
	return s.Disk
}

func (s *ListLogstashResponseBodyResultNodeSpec) GetDiskEncryption() *bool {
	return s.DiskEncryption
}

func (s *ListLogstashResponseBodyResultNodeSpec) GetDiskType() *string {
	return s.DiskType
}

func (s *ListLogstashResponseBodyResultNodeSpec) GetSpec() *string {
	return s.Spec
}

func (s *ListLogstashResponseBodyResultNodeSpec) SetDisk(v int32) *ListLogstashResponseBodyResultNodeSpec {
	s.Disk = &v
	return s
}

func (s *ListLogstashResponseBodyResultNodeSpec) SetDiskEncryption(v bool) *ListLogstashResponseBodyResultNodeSpec {
	s.DiskEncryption = &v
	return s
}

func (s *ListLogstashResponseBodyResultNodeSpec) SetDiskType(v string) *ListLogstashResponseBodyResultNodeSpec {
	s.DiskType = &v
	return s
}

func (s *ListLogstashResponseBodyResultNodeSpec) SetSpec(v string) *ListLogstashResponseBodyResultNodeSpec {
	s.Spec = &v
	return s
}

func (s *ListLogstashResponseBodyResultNodeSpec) Validate() error {
	return dara.Validate(s)
}
