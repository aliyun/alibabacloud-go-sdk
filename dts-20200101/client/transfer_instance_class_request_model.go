// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransferInstanceClassRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatabaseCount(v int32) *TransferInstanceClassRequest
	GetDatabaseCount() *int32
	SetDtsJobId(v string) *TransferInstanceClassRequest
	GetDtsJobId() *string
	SetInstanceClass(v string) *TransferInstanceClassRequest
	GetInstanceClass() *string
	SetOrderType(v string) *TransferInstanceClassRequest
	GetOrderType() *string
	SetRegionId(v string) *TransferInstanceClassRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *TransferInstanceClassRequest
	GetResourceGroupId() *string
}

type TransferInstanceClassRequest struct {
	// The number of subtasks for the destination ApsaraDB for Redis Cluster Edition instance. This parameter is used only to upgrade or downgrade the number of Redis subtasks. Valid values: 1 to 64. When you upgrade the configuration, the value must be greater than the current number and cannot exceed the number of shards in the source. When you downgrade the configuration, the value must be less than the current number.
	//
	// example:
	//
	// 16
	DatabaseCount *int32 `json:"DatabaseCount,omitempty" xml:"DatabaseCount,omitempty"`
	// The ID of the data migration or synchronization task. You can call the [DescribeDtsJobs](https://help.aliyun.com/document_detail/209702.html) operation to query the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// r4yr723m199****
	DtsJobId *string `json:"DtsJobId,omitempty" xml:"DtsJobId,omitempty"`
	// The instance specifications after the upgrade. You can call the [DescribeDtsJobDetail](https://help.aliyun.com/document_detail/208925.html) operation to query the instance specifications before the upgrade.
	//
	// > For more information about the supported specifications and the upper limit of performance (RPS), see [Specifications of data migration links](https://help.aliyun.com/document_detail/26606.html) and [Specifications of data synchronization links](https://help.aliyun.com/document_detail/26605.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// large
	InstanceClass *string `json:"InstanceClass,omitempty" xml:"InstanceClass,omitempty"`
	// The order type. Set the value to **UPGRADE**.
	//
	// This parameter is required.
	//
	// example:
	//
	// UPGRADE
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The region ID of the DTS instance. For more information, see [Supported regions](https://help.aliyun.com/document_detail/141033.html).
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzawhxxc****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s TransferInstanceClassRequest) String() string {
	return dara.Prettify(s)
}

func (s TransferInstanceClassRequest) GoString() string {
	return s.String()
}

func (s *TransferInstanceClassRequest) GetDatabaseCount() *int32 {
	return s.DatabaseCount
}

func (s *TransferInstanceClassRequest) GetDtsJobId() *string {
	return s.DtsJobId
}

func (s *TransferInstanceClassRequest) GetInstanceClass() *string {
	return s.InstanceClass
}

func (s *TransferInstanceClassRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *TransferInstanceClassRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *TransferInstanceClassRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *TransferInstanceClassRequest) SetDatabaseCount(v int32) *TransferInstanceClassRequest {
	s.DatabaseCount = &v
	return s
}

func (s *TransferInstanceClassRequest) SetDtsJobId(v string) *TransferInstanceClassRequest {
	s.DtsJobId = &v
	return s
}

func (s *TransferInstanceClassRequest) SetInstanceClass(v string) *TransferInstanceClassRequest {
	s.InstanceClass = &v
	return s
}

func (s *TransferInstanceClassRequest) SetOrderType(v string) *TransferInstanceClassRequest {
	s.OrderType = &v
	return s
}

func (s *TransferInstanceClassRequest) SetRegionId(v string) *TransferInstanceClassRequest {
	s.RegionId = &v
	return s
}

func (s *TransferInstanceClassRequest) SetResourceGroupId(v string) *TransferInstanceClassRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *TransferInstanceClassRequest) Validate() error {
	return dara.Validate(s)
}
