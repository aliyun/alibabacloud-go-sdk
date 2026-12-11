// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVSwitchCidrReservationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateVSwitchCidrReservationRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateVSwitchCidrReservationRequest
	GetDryRun() *bool
	SetIpPrefixNumber(v int32) *CreateVSwitchCidrReservationRequest
	GetIpPrefixNumber() *int32
	SetIpVersion(v string) *CreateVSwitchCidrReservationRequest
	GetIpVersion() *string
	SetOwnerAccount(v string) *CreateVSwitchCidrReservationRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *CreateVSwitchCidrReservationRequest
	GetOwnerId() *int64
	SetRegionId(v string) *CreateVSwitchCidrReservationRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *CreateVSwitchCidrReservationRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateVSwitchCidrReservationRequest
	GetResourceOwnerId() *int64
	SetTag(v []*CreateVSwitchCidrReservationRequestTag) *CreateVSwitchCidrReservationRequest
	GetTag() []*CreateVSwitchCidrReservationRequestTag
	SetVSwitchCidrReservationCidr(v string) *CreateVSwitchCidrReservationRequest
	GetVSwitchCidrReservationCidr() *string
	SetVSwitchCidrReservationDescription(v string) *CreateVSwitchCidrReservationRequest
	GetVSwitchCidrReservationDescription() *string
	SetVSwitchCidrReservationMask(v string) *CreateVSwitchCidrReservationRequest
	GetVSwitchCidrReservationMask() *string
	SetVSwitchCidrReservationName(v string) *CreateVSwitchCidrReservationRequest
	GetVSwitchCidrReservationName() *string
	SetVSwitchCidrReservationType(v string) *CreateVSwitchCidrReservationRequest
	GetVSwitchCidrReservationType() *string
	SetVSwitchId(v string) *CreateVSwitchCidrReservationRequest
	GetVSwitchId() *string
}

type CreateVSwitchCidrReservationRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether it is a dry run for the request. Valid values:
	//
	// - **true**: The system performs a dry run without creating the reserved CIDR block for a vSwitch. The system checks whether required parameters are specified, the request format, and service limits. If the request fails the dry run, the system returns an error. If the request passes the dry run, the system returns the `DryRunOperation` error code.
	//
	// - **false*	- (default): The system sends a normal request. If the request passes the dry run, the system returns an HTTP 2xx status code and creates the reserved CIDR block.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The expected number of reserved IP prefixes. Valid values: 1 to 32.
	//
	// example:
	//
	// 1
	IpPrefixNumber *int32 `json:"IpPrefixNumber,omitempty" xml:"IpPrefixNumber,omitempty"`
	// The IP version of the reserved CIDR block for a vSwitch. Valid values:
	//
	// - **IPv4*	- (default)
	//
	// - **IPv6**
	//
	// > This parameter is optional when you create a reserved IPv4 CIDR block, and is required when you create a reserved IPv6 CIDR block.
	//
	// example:
	//
	// IPv4
	IpVersion    *string `json:"IpVersion,omitempty" xml:"IpVersion,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID of the vSwitch.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The resource tags.
	Tag []*CreateVSwitchCidrReservationRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The reserved CIDR block for a vSwitch.
	//
	// - If **IpVersion*	- is set to **IPv4**, the reserved CIDR block for a vSwitch must be a proper subset of the IPv4 CIDR block of the vSwitch, and the mask length cannot exceed 28.
	//
	// - If **IpVersion*	- is set to **IPv6**, the reserved CIDR block for a vSwitch must be a proper subset of the IPv6 CIDR block of the vSwitch, and the mask length cannot exceed 80.
	//
	// > - You must specify either **VSwitchCidrReservationMask*	- or **VSwitchCidrReservationCidr**.
	//
	// > - The reserved CIDR block cannot contain the system reserved IP addresses of the vSwitch to which it belongs.
	//
	// example:
	//
	// 192.168.1.64/28
	VSwitchCidrReservationCidr *string `json:"VSwitchCidrReservationCidr,omitempty" xml:"VSwitchCidrReservationCidr,omitempty"`
	// The description of the reserved CIDR block for a vSwitch. If you do not specify this parameter, it is left empty. Default value: empty.
	//
	// The description must be 1 to 256 characters in length. It must start with a letter or a Chinese character and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// ReservationDescription
	VSwitchCidrReservationDescription *string `json:"VSwitchCidrReservationDescription,omitempty" xml:"VSwitchCidrReservationDescription,omitempty"`
	// The mask of the reserved CIDR block for a vSwitch.
	//
	// - If **IpVersion*	- is set to **IPv4**, the mask length of the reserved CIDR block for a vSwitch must be at least 2 bits greater than the mask length of the IPv4 CIDR block of the vSwitch, and cannot exceed 28.
	//
	// - If **IpVersion*	- is set to **IPv6**, the mask length of the reserved CIDR block for a vSwitch must be greater than the mask length of the IPv6 CIDR block of the vSwitch, and cannot exceed 80.
	//
	// > - You must specify either **VSwitchCidrReservationMask*	- or **VSwitchCidrReservationCidr**.
	//
	// > - The reserved CIDR block cannot contain the system reserved IP addresses of the vSwitch to which it belongs.
	//
	// example:
	//
	// 28
	VSwitchCidrReservationMask *string `json:"VSwitchCidrReservationMask,omitempty" xml:"VSwitchCidrReservationMask,omitempty"`
	// The name of the reserved CIDR block for a vSwitch.
	//
	// The name must be 1 to 128 characters in length. It must start with a letter or a Chinese character and can contain digits, underscores (_), and hyphens (-). It cannot start with `http://` or `https://`.
	//
	// example:
	//
	// ReservationName
	VSwitchCidrReservationName *string `json:"VSwitchCidrReservationName,omitempty" xml:"VSwitchCidrReservationName,omitempty"`
	// The type of the reserved CIDR block for a vSwitch. Valid value: **prefix**, which indicates that addresses are allocated by prefix.
	//
	// > When users and cloud services automatically allocate CIDR blocks for elastic network interfaces (ENIs), the addresses must be allocated from the reserved CIDR block. If all addresses in the reserved CIDR block are allocated, the system returns an error.
	//
	// example:
	//
	// prefix
	VSwitchCidrReservationType *string `json:"VSwitchCidrReservationType,omitempty" xml:"VSwitchCidrReservationType,omitempty"`
	// The ID of the vSwitch to which the reserved CIDR block for a vSwitch to be created belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-25navfgbue4g****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
}

func (s CreateVSwitchCidrReservationRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVSwitchCidrReservationRequest) GoString() string {
	return s.String()
}

func (s *CreateVSwitchCidrReservationRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateVSwitchCidrReservationRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateVSwitchCidrReservationRequest) GetIpPrefixNumber() *int32 {
	return s.IpPrefixNumber
}

func (s *CreateVSwitchCidrReservationRequest) GetIpVersion() *string {
	return s.IpVersion
}

func (s *CreateVSwitchCidrReservationRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *CreateVSwitchCidrReservationRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateVSwitchCidrReservationRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateVSwitchCidrReservationRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateVSwitchCidrReservationRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateVSwitchCidrReservationRequest) GetTag() []*CreateVSwitchCidrReservationRequestTag {
	return s.Tag
}

func (s *CreateVSwitchCidrReservationRequest) GetVSwitchCidrReservationCidr() *string {
	return s.VSwitchCidrReservationCidr
}

func (s *CreateVSwitchCidrReservationRequest) GetVSwitchCidrReservationDescription() *string {
	return s.VSwitchCidrReservationDescription
}

func (s *CreateVSwitchCidrReservationRequest) GetVSwitchCidrReservationMask() *string {
	return s.VSwitchCidrReservationMask
}

func (s *CreateVSwitchCidrReservationRequest) GetVSwitchCidrReservationName() *string {
	return s.VSwitchCidrReservationName
}

func (s *CreateVSwitchCidrReservationRequest) GetVSwitchCidrReservationType() *string {
	return s.VSwitchCidrReservationType
}

func (s *CreateVSwitchCidrReservationRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateVSwitchCidrReservationRequest) SetClientToken(v string) *CreateVSwitchCidrReservationRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetDryRun(v bool) *CreateVSwitchCidrReservationRequest {
	s.DryRun = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetIpPrefixNumber(v int32) *CreateVSwitchCidrReservationRequest {
	s.IpPrefixNumber = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetIpVersion(v string) *CreateVSwitchCidrReservationRequest {
	s.IpVersion = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetOwnerAccount(v string) *CreateVSwitchCidrReservationRequest {
	s.OwnerAccount = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetOwnerId(v int64) *CreateVSwitchCidrReservationRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetRegionId(v string) *CreateVSwitchCidrReservationRequest {
	s.RegionId = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetResourceOwnerAccount(v string) *CreateVSwitchCidrReservationRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetResourceOwnerId(v int64) *CreateVSwitchCidrReservationRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetTag(v []*CreateVSwitchCidrReservationRequestTag) *CreateVSwitchCidrReservationRequest {
	s.Tag = v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetVSwitchCidrReservationCidr(v string) *CreateVSwitchCidrReservationRequest {
	s.VSwitchCidrReservationCidr = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetVSwitchCidrReservationDescription(v string) *CreateVSwitchCidrReservationRequest {
	s.VSwitchCidrReservationDescription = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetVSwitchCidrReservationMask(v string) *CreateVSwitchCidrReservationRequest {
	s.VSwitchCidrReservationMask = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetVSwitchCidrReservationName(v string) *CreateVSwitchCidrReservationRequest {
	s.VSwitchCidrReservationName = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetVSwitchCidrReservationType(v string) *CreateVSwitchCidrReservationRequest {
	s.VSwitchCidrReservationType = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) SetVSwitchId(v string) *CreateVSwitchCidrReservationRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequest) Validate() error {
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

type CreateVSwitchCidrReservationRequestTag struct {
	// The tag key of the resource. You can specify up to 20 tag keys. If you specify this parameter, you cannot enter an empty string.
	//
	// A tag key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceDept
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource. You can specify up to 20 tag values. If you specify this parameter, you can enter an empty string.
	//
	// A tag value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceJoshua
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateVSwitchCidrReservationRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateVSwitchCidrReservationRequestTag) GoString() string {
	return s.String()
}

func (s *CreateVSwitchCidrReservationRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateVSwitchCidrReservationRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateVSwitchCidrReservationRequestTag) SetKey(v string) *CreateVSwitchCidrReservationRequestTag {
	s.Key = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequestTag) SetValue(v string) *CreateVSwitchCidrReservationRequestTag {
	s.Value = &v
	return s
}

func (s *CreateVSwitchCidrReservationRequestTag) Validate() error {
	return dara.Validate(s)
}
