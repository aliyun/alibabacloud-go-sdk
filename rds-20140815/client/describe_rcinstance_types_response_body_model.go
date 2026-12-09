// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRCInstanceTypesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceTypes(v *DescribeRCInstanceTypesResponseBodyInstanceTypes) *DescribeRCInstanceTypesResponseBody
	GetInstanceTypes() *DescribeRCInstanceTypesResponseBodyInstanceTypes
	SetRequestId(v string) *DescribeRCInstanceTypesResponseBody
	GetRequestId() *string
}

type DescribeRCInstanceTypesResponseBody struct {
	InstanceTypes *DescribeRCInstanceTypesResponseBodyInstanceTypes `json:"InstanceTypes,omitempty" xml:"InstanceTypes,omitempty" type:"Struct"`
	RequestId     *string                                           `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeRCInstanceTypesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstanceTypesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRCInstanceTypesResponseBody) GetInstanceTypes() *DescribeRCInstanceTypesResponseBodyInstanceTypes {
	return s.InstanceTypes
}

func (s *DescribeRCInstanceTypesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRCInstanceTypesResponseBody) SetInstanceTypes(v *DescribeRCInstanceTypesResponseBodyInstanceTypes) *DescribeRCInstanceTypesResponseBody {
	s.InstanceTypes = v
	return s
}

func (s *DescribeRCInstanceTypesResponseBody) SetRequestId(v string) *DescribeRCInstanceTypesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBody) Validate() error {
	if s.InstanceTypes != nil {
		if err := s.InstanceTypes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeRCInstanceTypesResponseBodyInstanceTypes struct {
	InstanceType []*DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType `json:"InstanceType,omitempty" xml:"InstanceType,omitempty" type:"Repeated"`
}

func (s DescribeRCInstanceTypesResponseBodyInstanceTypes) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstanceTypesResponseBodyInstanceTypes) GoString() string {
	return s.String()
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypes) GetInstanceType() []*DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	return s.InstanceType
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypes) SetInstanceType(v []*DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) *DescribeRCInstanceTypesResponseBodyInstanceTypes {
	s.InstanceType = v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypes) Validate() error {
	if s.InstanceType != nil {
		for _, item := range s.InstanceType {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType struct {
	BaselineCredit *int32 `json:"BaselineCredit,omitempty" xml:"BaselineCredit,omitempty"`
	CpuCoreCount   *int32 `json:"CpuCoreCount,omitempty" xml:"CpuCoreCount,omitempty"`
	// example:
	//
	// 16
	DiskQuantity                *int64                                                                          `json:"DiskQuantity,omitempty" xml:"DiskQuantity,omitempty"`
	EniIpv6AddressQuantity      *int32                                                                          `json:"EniIpv6AddressQuantity,omitempty" xml:"EniIpv6AddressQuantity,omitempty"`
	EniPrivateIpAddressQuantity *int32                                                                          `json:"EniPrivateIpAddressQuantity,omitempty" xml:"EniPrivateIpAddressQuantity,omitempty"`
	EniQuantity                 *int32                                                                          `json:"EniQuantity,omitempty" xml:"EniQuantity,omitempty"`
	EniTotalQuantity            *int32                                                                          `json:"EniTotalQuantity,omitempty" xml:"EniTotalQuantity,omitempty"`
	EniTrunkSupported           *bool                                                                           `json:"EniTrunkSupported,omitempty" xml:"EniTrunkSupported,omitempty"`
	EriQuantity                 *int32                                                                          `json:"EriQuantity,omitempty" xml:"EriQuantity,omitempty"`
	InitialCredit               *int32                                                                          `json:"InitialCredit,omitempty" xml:"InitialCredit,omitempty"`
	InstanceBandwidthRx         *int64                                                                          `json:"InstanceBandwidthRx,omitempty" xml:"InstanceBandwidthRx,omitempty"`
	InstanceBandwidthTx         *int64                                                                          `json:"InstanceBandwidthTx,omitempty" xml:"InstanceBandwidthTx,omitempty"`
	InstanceCategory            *string                                                                         `json:"InstanceCategory,omitempty" xml:"InstanceCategory,omitempty"`
	InstanceFamilyLevel         *string                                                                         `json:"InstanceFamilyLevel,omitempty" xml:"InstanceFamilyLevel,omitempty"`
	InstancePpsRx               *int64                                                                          `json:"InstancePpsRx,omitempty" xml:"InstancePpsRx,omitempty"`
	InstancePpsTx               *int64                                                                          `json:"InstancePpsTx,omitempty" xml:"InstancePpsTx,omitempty"`
	InstanceTypeFamily          *string                                                                         `json:"InstanceTypeFamily,omitempty" xml:"InstanceTypeFamily,omitempty"`
	InstanceTypeId              *string                                                                         `json:"InstanceTypeId,omitempty" xml:"InstanceTypeId,omitempty"`
	JumboFrameSupport           *bool                                                                           `json:"JumboFrameSupport,omitempty" xml:"JumboFrameSupport,omitempty"`
	LocalStorageAmount          *int32                                                                          `json:"LocalStorageAmount,omitempty" xml:"LocalStorageAmount,omitempty"`
	LocalStorageCapacity        *int64                                                                          `json:"LocalStorageCapacity,omitempty" xml:"LocalStorageCapacity,omitempty"`
	LocalStorageCategory        *string                                                                         `json:"LocalStorageCategory,omitempty" xml:"LocalStorageCategory,omitempty"`
	MaximumQueueNumberPerEni    *int32                                                                          `json:"MaximumQueueNumberPerEni,omitempty" xml:"MaximumQueueNumberPerEni,omitempty"`
	MemorySize                  *int32                                                                          `json:"MemorySize,omitempty" xml:"MemorySize,omitempty"`
	NetworkCardQuantity         *int32                                                                          `json:"NetworkCardQuantity,omitempty" xml:"NetworkCardQuantity,omitempty"`
	NetworkEncryptionSupport    *bool                                                                           `json:"NetworkEncryptionSupport,omitempty" xml:"NetworkEncryptionSupport,omitempty"`
	NvmeSupport                 *string                                                                         `json:"NvmeSupport,omitempty" xml:"NvmeSupport,omitempty"`
	PrimaryEniQueueNumber       *int32                                                                          `json:"PrimaryEniQueueNumber,omitempty" xml:"PrimaryEniQueueNumber,omitempty"`
	QueuePairNumber             *int32                                                                          `json:"QueuePairNumber,omitempty" xml:"QueuePairNumber,omitempty"`
	SecondaryEniQueueNumber     *int32                                                                          `json:"SecondaryEniQueueNumber,omitempty" xml:"SecondaryEniQueueNumber,omitempty"`
	SupportedBootModes          *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes `json:"SupportedBootModes,omitempty" xml:"SupportedBootModes,omitempty" type:"Struct"`
	TotalEniQueueQuantity       *int32                                                                          `json:"TotalEniQueueQuantity,omitempty" xml:"TotalEniQueueQuantity,omitempty"`
}

func (s DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GoString() string {
	return s.String()
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetBaselineCredit() *int32 {
	return s.BaselineCredit
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetCpuCoreCount() *int32 {
	return s.CpuCoreCount
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetDiskQuantity() *int64 {
	return s.DiskQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetEniIpv6AddressQuantity() *int32 {
	return s.EniIpv6AddressQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetEniPrivateIpAddressQuantity() *int32 {
	return s.EniPrivateIpAddressQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetEniQuantity() *int32 {
	return s.EniQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetEniTotalQuantity() *int32 {
	return s.EniTotalQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetEniTrunkSupported() *bool {
	return s.EniTrunkSupported
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetEriQuantity() *int32 {
	return s.EriQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInitialCredit() *int32 {
	return s.InitialCredit
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstanceBandwidthRx() *int64 {
	return s.InstanceBandwidthRx
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstanceBandwidthTx() *int64 {
	return s.InstanceBandwidthTx
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstanceCategory() *string {
	return s.InstanceCategory
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstanceFamilyLevel() *string {
	return s.InstanceFamilyLevel
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstancePpsRx() *int64 {
	return s.InstancePpsRx
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstancePpsTx() *int64 {
	return s.InstancePpsTx
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstanceTypeFamily() *string {
	return s.InstanceTypeFamily
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetInstanceTypeId() *string {
	return s.InstanceTypeId
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetJumboFrameSupport() *bool {
	return s.JumboFrameSupport
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetLocalStorageAmount() *int32 {
	return s.LocalStorageAmount
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetLocalStorageCapacity() *int64 {
	return s.LocalStorageCapacity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetLocalStorageCategory() *string {
	return s.LocalStorageCategory
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetMaximumQueueNumberPerEni() *int32 {
	return s.MaximumQueueNumberPerEni
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetMemorySize() *int32 {
	return s.MemorySize
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetNetworkCardQuantity() *int32 {
	return s.NetworkCardQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetNetworkEncryptionSupport() *bool {
	return s.NetworkEncryptionSupport
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetNvmeSupport() *string {
	return s.NvmeSupport
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetPrimaryEniQueueNumber() *int32 {
	return s.PrimaryEniQueueNumber
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetQueuePairNumber() *int32 {
	return s.QueuePairNumber
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetSecondaryEniQueueNumber() *int32 {
	return s.SecondaryEniQueueNumber
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetSupportedBootModes() *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes {
	return s.SupportedBootModes
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) GetTotalEniQueueQuantity() *int32 {
	return s.TotalEniQueueQuantity
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetBaselineCredit(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.BaselineCredit = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetCpuCoreCount(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.CpuCoreCount = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetDiskQuantity(v int64) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.DiskQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetEniIpv6AddressQuantity(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.EniIpv6AddressQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetEniPrivateIpAddressQuantity(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.EniPrivateIpAddressQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetEniQuantity(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.EniQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetEniTotalQuantity(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.EniTotalQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetEniTrunkSupported(v bool) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.EniTrunkSupported = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetEriQuantity(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.EriQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInitialCredit(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InitialCredit = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstanceBandwidthRx(v int64) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstanceBandwidthRx = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstanceBandwidthTx(v int64) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstanceBandwidthTx = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstanceCategory(v string) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstanceCategory = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstanceFamilyLevel(v string) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstanceFamilyLevel = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstancePpsRx(v int64) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstancePpsRx = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstancePpsTx(v int64) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstancePpsTx = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstanceTypeFamily(v string) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstanceTypeFamily = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetInstanceTypeId(v string) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.InstanceTypeId = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetJumboFrameSupport(v bool) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.JumboFrameSupport = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetLocalStorageAmount(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.LocalStorageAmount = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetLocalStorageCapacity(v int64) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.LocalStorageCapacity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetLocalStorageCategory(v string) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.LocalStorageCategory = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetMaximumQueueNumberPerEni(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.MaximumQueueNumberPerEni = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetMemorySize(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.MemorySize = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetNetworkCardQuantity(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.NetworkCardQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetNetworkEncryptionSupport(v bool) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.NetworkEncryptionSupport = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetNvmeSupport(v string) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.NvmeSupport = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetPrimaryEniQueueNumber(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.PrimaryEniQueueNumber = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetQueuePairNumber(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.QueuePairNumber = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetSecondaryEniQueueNumber(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.SecondaryEniQueueNumber = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetSupportedBootModes(v *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.SupportedBootModes = v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) SetTotalEniQueueQuantity(v int32) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType {
	s.TotalEniQueueQuantity = &v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceType) Validate() error {
	if s.SupportedBootModes != nil {
		if err := s.SupportedBootModes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes struct {
	SupportedBootMode []*string `json:"SupportedBootMode,omitempty" xml:"SupportedBootMode,omitempty" type:"Repeated"`
}

func (s DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes) GoString() string {
	return s.String()
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes) GetSupportedBootMode() []*string {
	return s.SupportedBootMode
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes) SetSupportedBootMode(v []*string) *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes {
	s.SupportedBootMode = v
	return s
}

func (s *DescribeRCInstanceTypesResponseBodyInstanceTypesInstanceTypeSupportedBootModes) Validate() error {
	return dara.Validate(s)
}
