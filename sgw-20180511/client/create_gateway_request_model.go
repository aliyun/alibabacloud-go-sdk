// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *CreateGatewayRequest
	GetCategory() *string
	SetDescription(v string) *CreateGatewayRequest
	GetDescription() *string
	SetGatewayClass(v string) *CreateGatewayRequest
	GetGatewayClass() *string
	SetLocation(v string) *CreateGatewayRequest
	GetLocation() *string
	SetName(v string) *CreateGatewayRequest
	GetName() *string
	SetPostPaid(v bool) *CreateGatewayRequest
	GetPostPaid() *bool
	SetPublicNetworkBandwidth(v int32) *CreateGatewayRequest
	GetPublicNetworkBandwidth() *int32
	SetReleaseAfterExpiration(v bool) *CreateGatewayRequest
	GetReleaseAfterExpiration() *bool
	SetResourceRegionId(v string) *CreateGatewayRequest
	GetResourceRegionId() *string
	SetSecondaryVSwitchId(v string) *CreateGatewayRequest
	GetSecondaryVSwitchId() *string
	SetSecurityToken(v string) *CreateGatewayRequest
	GetSecurityToken() *string
	SetStorageBundleId(v string) *CreateGatewayRequest
	GetStorageBundleId() *string
	SetType(v string) *CreateGatewayRequest
	GetType() *string
	SetUntrustedEnvId(v string) *CreateGatewayRequest
	GetUntrustedEnvId() *string
	SetUntrustedEnvInstanceType(v string) *CreateGatewayRequest
	GetUntrustedEnvInstanceType() *string
	SetVSwitchId(v string) *CreateGatewayRequest
	GetVSwitchId() *string
}

type CreateGatewayRequest struct {
	// The category of the gateway. Default value: `Aliyun`.
	//
	// example:
	//
	// Aliyun
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The description of the gateway. The description must be 0 to 255 characters in length.
	//
	// example:
	//
	// For testing
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// <props="china">The specifications of the gateway. **This parameter affects billing**. **For more information**, see [Billable items and billing methods](https://help.aliyun.com/document_detail/126872.html?spm=a2c4g.11186623.2.18.2d7376e8ZmSIJp#concept-126872-zh).
	//
	// <props="intl">The specifications of the gateway. **This parameter affects billing**. **For more information**, see [Billable items and billing methods](https://www.alibabacloud.com/help/zh/csg/billable-items-and-billing-methods).
	//
	//
	// If your gateway is deployed in an on-premises data center, you can ignore this parameter.
	//
	// If your gateway is deployed on Alibaba Cloud, valid values are:
	//
	// - Basic: Basic
	//
	// - Standard: Standard
	//
	// - Enhanced: Enhanced
	//
	// - Advanced: Advanced
	//
	// example:
	//
	// Basic
	GatewayClass *string `json:"GatewayClass,omitempty" xml:"GatewayClass,omitempty"`
	// The location of the gateway. Valid values:
	//
	// - Cloud: cloud gateway.
	//
	// - On_Premise: on-premises gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// Cloud
	Location *string `json:"Location,omitempty" xml:"Location,omitempty"`
	// The name of the gateway. The name must be 1 to 60 characters in length, start with a letter or a Chinese character, and can contain letters, Chinese characters, digits, underscores (_), hyphens (-), and periods (.).
	//
	// This parameter is required.
	//
	// example:
	//
	// alex***
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// <props="china">The billing method of the gateway. **This parameter affects billing**. **For more information**, see [Billable items and billing methods](https://help.aliyun.com/document_detail/126872.html?spm=a2c4g.11186623.2.18.2d7376e8ZmSIJp#concept-126872-zh).
	//
	// <props="intl">The billing method of the gateway. **This parameter affects billing**. **For more information**, see [Billable items and billing methods](https://www.alibabacloud.com/help/zh/csg/billable-items-and-billing-methods).
	//
	// Valid values:
	//
	// - true: pay-as-you-go.
	//
	// - false: subscription.
	//
	// Default value: false (subscription).
	//
	// example:
	//
	// true
	PostPaid *bool `json:"PostPaid,omitempty" xml:"PostPaid,omitempty"`
	// <props="china">The Internet bandwidth for data transmission. Unit: Mbit/s. Valid values: 5 to 200. **This parameter affects billing**. **For more information**, see [Billable items and billing methods](https://help.aliyun.com/document_detail/126872.html?spm=a2c4g.11186623.2.18.2d7376e8ZmSIJp#concept-126872-zh).
	//
	// <props="intl">The Internet bandwidth for data transmission. Unit: Mbit/s. Valid values: 5 to 200. **This parameter affects billing**. **For more information**, see [Billable items and billing methods](https://www.alibabacloud.com/help/zh/csg/billable-items-and-billing-methods).
	//
	// > - This parameter is supported only by cloud gateways. Ignore this parameter for on-premises gateways.
	//
	// > - Configure this parameter only when you need to mount OSS buckets across regions.
	//
	// > - If you set this parameter to 0 or leave it empty, the default value 5 is used.
	//
	// example:
	//
	// 5
	PublicNetworkBandwidth *int32 `json:"PublicNetworkBandwidth,omitempty" xml:"PublicNetworkBandwidth,omitempty"`
	// Specifies whether to release the gateway upon expiration when the billing method is upfront. Valid values:
	//
	// - true: The gateway undergoes automatic release and is directly accepted back upon expiration.
	//
	// - false: The billing method of the gateway is automatically changed to the pay-as-you-go pattern after the upfront billing expires.
	//
	// example:
	//
	// true
	ReleaseAfterExpiration *bool `json:"ReleaseAfterExpiration,omitempty" xml:"ReleaseAfterExpiration,omitempty"`
	// The ID of the resource region.
	//
	// example:
	//
	// cn-hangzhou
	ResourceRegionId *string `json:"ResourceRegionId,omitempty" xml:"ResourceRegionId,omitempty"`
	// The ID of the vSwitch for the secondary node of the high-availability gateway.
	//
	// example:
	//
	// vsw-bp1krhkglx3nahcx9s***
	SecondaryVSwitchId *string `json:"SecondaryVSwitchId,omitempty" xml:"SecondaryVSwitchId,omitempty"`
	SecurityToken      *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the gateway cluster. This parameter is required if you do not specify the ResourceRegionId parameter.
	//
	// example:
	//
	// sb-0001b2otnkdxrigeq***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	// The type of the gateway. Valid values:
	//
	// - File: file gateway.
	//
	// - Iscsi: block gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// File
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// <props="china">Instance ID of the untrusted ([CloudBox](https://www.alibabacloud.com/help/en/csg/user-guide/whatis-csg-on-cloud-box)) instance.
	//
	// <props="intl">Instance ID of the untrusted ([CloudBox](https://www.alibabacloud.com/help/zh/csg/product-overview/whatis-csg-on-cloud-box)) instance.
	//
	// example:
	//
	// cb-2vcdsa32432***
	UntrustedEnvId *string `json:"UntrustedEnvId,omitempty" xml:"UntrustedEnvId,omitempty"`
	// <props="china">The actual specifications of the gateway in an untrusted ([CloudBox](https://www.alibabacloud.com/help/en/csg/user-guide/whatis-csg-on-cloud-box)) scenario.
	//
	// <props="intl">The actual specifications of the gateway in an untrusted ([CloudBox](https://www.alibabacloud.com/help/zh/csg/product-overview/whatis-csg-on-cloud-box)) scenario.
	//
	// example:
	//
	// ecs.g6.large
	UntrustedEnvInstanceType *string `json:"UntrustedEnvInstanceType,omitempty" xml:"UntrustedEnvInstanceType,omitempty"`
	// The ID of the vSwitch. If your gateway is deployed in an on-premises data center, you can ignore this parameter.
	//
	// - The vSwitch must be in the same VPC as the Elastic Computing Service server that you want to mount.
	//
	// - If no gateway resources can be allocated in the active zone where the current vSwitch is deployed, create a vSwitch in another zone.
	//
	// example:
	//
	// vsw-bp1krhkglx3nahkb9s***
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
}

func (s CreateGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequest) GetCategory() *string {
	return s.Category
}

func (s *CreateGatewayRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateGatewayRequest) GetGatewayClass() *string {
	return s.GatewayClass
}

func (s *CreateGatewayRequest) GetLocation() *string {
	return s.Location
}

func (s *CreateGatewayRequest) GetName() *string {
	return s.Name
}

func (s *CreateGatewayRequest) GetPostPaid() *bool {
	return s.PostPaid
}

func (s *CreateGatewayRequest) GetPublicNetworkBandwidth() *int32 {
	return s.PublicNetworkBandwidth
}

func (s *CreateGatewayRequest) GetReleaseAfterExpiration() *bool {
	return s.ReleaseAfterExpiration
}

func (s *CreateGatewayRequest) GetResourceRegionId() *string {
	return s.ResourceRegionId
}

func (s *CreateGatewayRequest) GetSecondaryVSwitchId() *string {
	return s.SecondaryVSwitchId
}

func (s *CreateGatewayRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateGatewayRequest) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *CreateGatewayRequest) GetType() *string {
	return s.Type
}

func (s *CreateGatewayRequest) GetUntrustedEnvId() *string {
	return s.UntrustedEnvId
}

func (s *CreateGatewayRequest) GetUntrustedEnvInstanceType() *string {
	return s.UntrustedEnvInstanceType
}

func (s *CreateGatewayRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateGatewayRequest) SetCategory(v string) *CreateGatewayRequest {
	s.Category = &v
	return s
}

func (s *CreateGatewayRequest) SetDescription(v string) *CreateGatewayRequest {
	s.Description = &v
	return s
}

func (s *CreateGatewayRequest) SetGatewayClass(v string) *CreateGatewayRequest {
	s.GatewayClass = &v
	return s
}

func (s *CreateGatewayRequest) SetLocation(v string) *CreateGatewayRequest {
	s.Location = &v
	return s
}

func (s *CreateGatewayRequest) SetName(v string) *CreateGatewayRequest {
	s.Name = &v
	return s
}

func (s *CreateGatewayRequest) SetPostPaid(v bool) *CreateGatewayRequest {
	s.PostPaid = &v
	return s
}

func (s *CreateGatewayRequest) SetPublicNetworkBandwidth(v int32) *CreateGatewayRequest {
	s.PublicNetworkBandwidth = &v
	return s
}

func (s *CreateGatewayRequest) SetReleaseAfterExpiration(v bool) *CreateGatewayRequest {
	s.ReleaseAfterExpiration = &v
	return s
}

func (s *CreateGatewayRequest) SetResourceRegionId(v string) *CreateGatewayRequest {
	s.ResourceRegionId = &v
	return s
}

func (s *CreateGatewayRequest) SetSecondaryVSwitchId(v string) *CreateGatewayRequest {
	s.SecondaryVSwitchId = &v
	return s
}

func (s *CreateGatewayRequest) SetSecurityToken(v string) *CreateGatewayRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateGatewayRequest) SetStorageBundleId(v string) *CreateGatewayRequest {
	s.StorageBundleId = &v
	return s
}

func (s *CreateGatewayRequest) SetType(v string) *CreateGatewayRequest {
	s.Type = &v
	return s
}

func (s *CreateGatewayRequest) SetUntrustedEnvId(v string) *CreateGatewayRequest {
	s.UntrustedEnvId = &v
	return s
}

func (s *CreateGatewayRequest) SetUntrustedEnvInstanceType(v string) *CreateGatewayRequest {
	s.UntrustedEnvInstanceType = &v
	return s
}

func (s *CreateGatewayRequest) SetVSwitchId(v string) *CreateGatewayRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateGatewayRequest) Validate() error {
	return dara.Validate(s)
}
