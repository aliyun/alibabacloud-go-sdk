// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogRetrievalStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *ModifyLogRetrievalStatusRequest
	GetDomain() *string
	SetEnabled(v int32) *ModifyLogRetrievalStatusRequest
	GetEnabled() *int32
	SetInstanceId(v string) *ModifyLogRetrievalStatusRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyLogRetrievalStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyLogRetrievalStatusRequest
	GetResourceGroupId() *string
}

type ModifyLogRetrievalStatusRequest struct {
	// The name of the added domain name.
	//
	// > You can call the [DescribeDomainNames](https://help.aliyun.com/document_detail/86373.html) operation to query all added domain names.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Specifies whether to enable the log search feature. Valid values:
	//
	// - **0**: disables the feature.
	//
	// - **1**: enables the feature.
	//
	// > WAF records access request logs for a domain name only after the log search feature is enabled for the domain name. If you disable the log search feature, access request logs during the disabled period are not recorded. Even if you re-enable the log search feature, you cannot query the access request logs generated during the disabled period.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Enabled *int32 `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query instance ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance resides.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the WAF instance belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s ModifyLogRetrievalStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogRetrievalStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyLogRetrievalStatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyLogRetrievalStatusRequest) GetEnabled() *int32 {
	return s.Enabled
}

func (s *ModifyLogRetrievalStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyLogRetrievalStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyLogRetrievalStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyLogRetrievalStatusRequest) SetDomain(v string) *ModifyLogRetrievalStatusRequest {
	s.Domain = &v
	return s
}

func (s *ModifyLogRetrievalStatusRequest) SetEnabled(v int32) *ModifyLogRetrievalStatusRequest {
	s.Enabled = &v
	return s
}

func (s *ModifyLogRetrievalStatusRequest) SetInstanceId(v string) *ModifyLogRetrievalStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyLogRetrievalStatusRequest) SetRegionId(v string) *ModifyLogRetrievalStatusRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyLogRetrievalStatusRequest) SetResourceGroupId(v string) *ModifyLogRetrievalStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyLogRetrievalStatusRequest) Validate() error {
	return dara.Validate(s)
}
