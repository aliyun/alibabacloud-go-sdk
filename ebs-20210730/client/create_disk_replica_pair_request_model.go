// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDiskReplicaPairRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBandwidth(v int64) *CreateDiskReplicaPairRequest
	GetBandwidth() *int64
	SetChargeType(v string) *CreateDiskReplicaPairRequest
	GetChargeType() *string
	SetClientToken(v string) *CreateDiskReplicaPairRequest
	GetClientToken() *string
	SetDescription(v string) *CreateDiskReplicaPairRequest
	GetDescription() *string
	SetDestinationDiskId(v string) *CreateDiskReplicaPairRequest
	GetDestinationDiskId() *string
	SetDestinationRegionId(v string) *CreateDiskReplicaPairRequest
	GetDestinationRegionId() *string
	SetDestinationZoneId(v string) *CreateDiskReplicaPairRequest
	GetDestinationZoneId() *string
	SetDiskId(v string) *CreateDiskReplicaPairRequest
	GetDiskId() *string
	SetEnableRtc(v bool) *CreateDiskReplicaPairRequest
	GetEnableRtc() *bool
	SetPairName(v string) *CreateDiskReplicaPairRequest
	GetPairName() *string
	SetPeriod(v int64) *CreateDiskReplicaPairRequest
	GetPeriod() *int64
	SetPeriodUnit(v string) *CreateDiskReplicaPairRequest
	GetPeriodUnit() *string
	SetRPO(v int64) *CreateDiskReplicaPairRequest
	GetRPO() *int64
	SetRegionId(v string) *CreateDiskReplicaPairRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateDiskReplicaPairRequest
	GetResourceGroupId() *string
	SetSourceZoneId(v string) *CreateDiskReplicaPairRequest
	GetSourceZoneId() *string
	SetTag(v []*CreateDiskReplicaPairRequestTag) *CreateDiskReplicaPairRequest
	GetTag() []*CreateDiskReplicaPairRequestTag
}

type CreateDiskReplicaPairRequest struct {
	// The bandwidth for asynchronous data replication between cloud disks. Unit: Kbit/s. Valid values:
	//
	// - 10240
	//
	// - 20480
	//
	// - 51200
	//
	// - 102400
	//
	// Default value: 10240.
	//
	// When `ChargeType` is set to `POSTPAY`, you cannot specify this parameter. The system sets the value to 0, which indicates that the bandwidth is dynamically allocated based on data write changes during asynchronous replication of cloud disks.
	//
	// example:
	//
	// 10240
	Bandwidth *int64 `json:"Bandwidth,omitempty" xml:"Bandwidth,omitempty"`
	// The billing method of the asynchronous replication relationship. Valid values:
	//
	// - PREPAY: subscription.
	//
	// - POSTPAY: pay-as-you-go.
	//
	// Default value: POSTPAY.
	//
	// example:
	//
	// PREPAY
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must make sure that the token is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see [How to ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the asynchronous replication relationship. The description must be 2 to 256 characters in length and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// This is description.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the destination cloud disk (secondary disk).
	//
	// This parameter is required.
	//
	// example:
	//
	// d-sa1f82p58p1tdw9g****
	DestinationDiskId *string `json:"DestinationDiskId,omitempty" xml:"DestinationDiskId,omitempty"`
	// The region ID of the destination cloud disk (secondary disk). You can call the [DescribeRegions](https://help.aliyun.com/document_detail/354276.html) operation to query the regions supported by the asynchronous replication feature.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	DestinationRegionId *string `json:"DestinationRegionId,omitempty" xml:"DestinationRegionId,omitempty"`
	// The zone ID of the destination cloud disk (secondary disk).
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai-e
	DestinationZoneId *string `json:"DestinationZoneId,omitempty" xml:"DestinationZoneId,omitempty"`
	// The ID of the source cloud disk (primary disk).
	//
	// This parameter is required.
	//
	// example:
	//
	// d-iq80sgp4d0xbk24q****
	DiskId *string `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	// Specifies whether to enable replication time control (RTC). Valid values:
	//
	// - false: disables RTC.
	//
	// - true: enables RTC.
	//
	// Default value: false.
	//
	// > If the replication pair is added to a replication group, the property remains consistent with that of the replication group.
	//
	// example:
	//
	// true
	EnableRtc *bool `json:"EnableRtc,omitempty" xml:"EnableRtc,omitempty"`
	// The name of the asynchronous replication relationship. The name must be 2 to 128 characters in length and must start with a letter or a Chinese character. It cannot start with `http://` or `https://`. It can contain Chinese characters, letters, digits, colons (:), underscores (_), periods (.), and hyphens (-).
	//
	// example:
	//
	// TestReplicaPair
	PairName *string `json:"PairName,omitempty" xml:"PairName,omitempty"`
	// The subscription duration of the asynchronous replication relationship. This parameter is required when `ChargeType` is set to `PREPAY`. The unit of the duration is specified by `PeriodUnit`. Valid values: 1, 2, 3, 6, 12, 24, 36, and 60.
	//
	// example:
	//
	// 1
	Period *int64 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The unit of the subscription duration of the asynchronous replication relationship. Currently, only Month is supported.
	//
	// Month: month.
	//
	// example:
	//
	// Month
	PeriodUnit *string `json:"PeriodUnit,omitempty" xml:"PeriodUnit,omitempty"`
	// The RPO value set for the cloud disk asynchronous replication relationship. Unit: seconds. Currently, only 900 seconds is supported.
	//
	// example:
	//
	// 900
	RPO *int64 `json:"RPO,omitempty" xml:"RPO,omitempty"`
	// The region ID of the asynchronous replication relationship.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the asynchronous replication pair belongs.
	//
	// example:
	//
	// rg-acfmvs****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The zone ID of the source cloud disk (primary disk).
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing-f
	SourceZoneId *string `json:"SourceZoneId,omitempty" xml:"SourceZoneId,omitempty"`
	// The list of tags. Up to 20 tags are supported.
	Tag []*CreateDiskReplicaPairRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateDiskReplicaPairRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDiskReplicaPairRequest) GoString() string {
	return s.String()
}

func (s *CreateDiskReplicaPairRequest) GetBandwidth() *int64 {
	return s.Bandwidth
}

func (s *CreateDiskReplicaPairRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *CreateDiskReplicaPairRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateDiskReplicaPairRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateDiskReplicaPairRequest) GetDestinationDiskId() *string {
	return s.DestinationDiskId
}

func (s *CreateDiskReplicaPairRequest) GetDestinationRegionId() *string {
	return s.DestinationRegionId
}

func (s *CreateDiskReplicaPairRequest) GetDestinationZoneId() *string {
	return s.DestinationZoneId
}

func (s *CreateDiskReplicaPairRequest) GetDiskId() *string {
	return s.DiskId
}

func (s *CreateDiskReplicaPairRequest) GetEnableRtc() *bool {
	return s.EnableRtc
}

func (s *CreateDiskReplicaPairRequest) GetPairName() *string {
	return s.PairName
}

func (s *CreateDiskReplicaPairRequest) GetPeriod() *int64 {
	return s.Period
}

func (s *CreateDiskReplicaPairRequest) GetPeriodUnit() *string {
	return s.PeriodUnit
}

func (s *CreateDiskReplicaPairRequest) GetRPO() *int64 {
	return s.RPO
}

func (s *CreateDiskReplicaPairRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDiskReplicaPairRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateDiskReplicaPairRequest) GetSourceZoneId() *string {
	return s.SourceZoneId
}

func (s *CreateDiskReplicaPairRequest) GetTag() []*CreateDiskReplicaPairRequestTag {
	return s.Tag
}

func (s *CreateDiskReplicaPairRequest) SetBandwidth(v int64) *CreateDiskReplicaPairRequest {
	s.Bandwidth = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetChargeType(v string) *CreateDiskReplicaPairRequest {
	s.ChargeType = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetClientToken(v string) *CreateDiskReplicaPairRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetDescription(v string) *CreateDiskReplicaPairRequest {
	s.Description = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetDestinationDiskId(v string) *CreateDiskReplicaPairRequest {
	s.DestinationDiskId = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetDestinationRegionId(v string) *CreateDiskReplicaPairRequest {
	s.DestinationRegionId = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetDestinationZoneId(v string) *CreateDiskReplicaPairRequest {
	s.DestinationZoneId = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetDiskId(v string) *CreateDiskReplicaPairRequest {
	s.DiskId = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetEnableRtc(v bool) *CreateDiskReplicaPairRequest {
	s.EnableRtc = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetPairName(v string) *CreateDiskReplicaPairRequest {
	s.PairName = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetPeriod(v int64) *CreateDiskReplicaPairRequest {
	s.Period = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetPeriodUnit(v string) *CreateDiskReplicaPairRequest {
	s.PeriodUnit = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetRPO(v int64) *CreateDiskReplicaPairRequest {
	s.RPO = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetRegionId(v string) *CreateDiskReplicaPairRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetResourceGroupId(v string) *CreateDiskReplicaPairRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetSourceZoneId(v string) *CreateDiskReplicaPairRequest {
	s.SourceZoneId = &v
	return s
}

func (s *CreateDiskReplicaPairRequest) SetTag(v []*CreateDiskReplicaPairRequestTag) *CreateDiskReplicaPairRequest {
	s.Tag = v
	return s
}

func (s *CreateDiskReplicaPairRequest) Validate() error {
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

type CreateDiskReplicaPairRequestTag struct {
	// The tag key of the asynchronous replication pair.
	//
	// example:
	//
	// TestKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the asynchronous replication pair.
	//
	// example:
	//
	// TestValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateDiskReplicaPairRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateDiskReplicaPairRequestTag) GoString() string {
	return s.String()
}

func (s *CreateDiskReplicaPairRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateDiskReplicaPairRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateDiskReplicaPairRequestTag) SetKey(v string) *CreateDiskReplicaPairRequestTag {
	s.Key = &v
	return s
}

func (s *CreateDiskReplicaPairRequestTag) SetValue(v string) *CreateDiskReplicaPairRequestTag {
	s.Value = &v
	return s
}

func (s *CreateDiskReplicaPairRequestTag) Validate() error {
	return dara.Validate(s)
}
