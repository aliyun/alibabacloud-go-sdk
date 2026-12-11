// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateImageCacheRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcrRegistryInfos(v []*CreateImageCacheRequestAcrRegistryInfos) *CreateImageCacheRequest
	GetAcrRegistryInfos() []*CreateImageCacheRequestAcrRegistryInfos
	SetClientToken(v string) *CreateImageCacheRequest
	GetClientToken() *string
	SetEnableBaseImageCacheMatch(v bool) *CreateImageCacheRequest
	GetEnableBaseImageCacheMatch() *bool
	SetImageCacheName(v string) *CreateImageCacheRequest
	GetImageCacheName() *string
	SetImageRegistryCredentials(v []*CreateImageCacheRequestImageRegistryCredentials) *CreateImageCacheRequest
	GetImageRegistryCredentials() []*CreateImageCacheRequestImageRegistryCredentials
	SetImages(v []*string) *CreateImageCacheRequest
	GetImages() []*string
	SetNetworkConfig(v *CreateImageCacheRequestNetworkConfig) *CreateImageCacheRequest
	GetNetworkConfig() *CreateImageCacheRequestNetworkConfig
	SetPlatform(v string) *CreateImageCacheRequest
	GetPlatform() *string
	SetRegionId(v string) *CreateImageCacheRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateImageCacheRequest
	GetResourceGroupId() *string
	SetTags(v []*CreateImageCacheRequestTags) *CreateImageCacheRequest
	GetTags() []*CreateImageCacheRequestTags
	SetType(v string) *CreateImageCacheRequest
	GetType() *string
}

type CreateImageCacheRequest struct {
	// The ACR Enterprise instance information.
	AcrRegistryInfos []*CreateImageCacheRequestAcrRegistryInfos `json:"AcrRegistryInfos,omitempty" xml:"AcrRegistryInfos,omitempty" type:"Repeated"`
	// The idempotency token.
	//
	// example:
	//
	// 7f3a2c18-6c47-4eb7-a6bb-8432a394a620
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to enable base image cache matching. Default value: `false`.
	//
	// example:
	//
	// false
	EnableBaseImageCacheMatch *bool `json:"EnableBaseImageCacheMatch,omitempty" xml:"EnableBaseImageCacheMatch,omitempty"`
	// The name of the image cache.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-imc
	ImageCacheName *string `json:"ImageCacheName,omitempty" xml:"ImageCacheName,omitempty"`
	// The credentials of the image registry.
	ImageRegistryCredentials []*CreateImageCacheRequestImageRegistryCredentials `json:"ImageRegistryCredentials,omitempty" xml:"ImageRegistryCredentials,omitempty" type:"Repeated"`
	// The container images used to create the image cache. Currently, only one image is supported.
	//
	// This parameter is required.
	Images []*string `json:"Images,omitempty" xml:"Images,omitempty" type:"Repeated"`
	// The network configurations for pulling images when creating the image cache.
	//
	// This parameter is required.
	NetworkConfig *CreateImageCacheRequestNetworkConfig `json:"NetworkConfig,omitempty" xml:"NetworkConfig,omitempty" type:"Struct"`
	// The platform type of the image cache. Valid values: linux/amd64 and windows/amd64. Default value: linux/amd64.
	//
	// example:
	//
	// windows/amd64
	Platform *string `json:"Platform,omitempty" xml:"Platform,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aekzh43v*****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The tags of the image cache. You can specify up to 20 tags.
	Tags []*CreateImageCacheRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The type of the image cache. Valid values: `General` and `Base`. Default value: `General`.
	//
	// example:
	//
	// General
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateImageCacheRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheRequest) GoString() string {
	return s.String()
}

func (s *CreateImageCacheRequest) GetAcrRegistryInfos() []*CreateImageCacheRequestAcrRegistryInfos {
	return s.AcrRegistryInfos
}

func (s *CreateImageCacheRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateImageCacheRequest) GetEnableBaseImageCacheMatch() *bool {
	return s.EnableBaseImageCacheMatch
}

func (s *CreateImageCacheRequest) GetImageCacheName() *string {
	return s.ImageCacheName
}

func (s *CreateImageCacheRequest) GetImageRegistryCredentials() []*CreateImageCacheRequestImageRegistryCredentials {
	return s.ImageRegistryCredentials
}

func (s *CreateImageCacheRequest) GetImages() []*string {
	return s.Images
}

func (s *CreateImageCacheRequest) GetNetworkConfig() *CreateImageCacheRequestNetworkConfig {
	return s.NetworkConfig
}

func (s *CreateImageCacheRequest) GetPlatform() *string {
	return s.Platform
}

func (s *CreateImageCacheRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateImageCacheRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateImageCacheRequest) GetTags() []*CreateImageCacheRequestTags {
	return s.Tags
}

func (s *CreateImageCacheRequest) GetType() *string {
	return s.Type
}

func (s *CreateImageCacheRequest) SetAcrRegistryInfos(v []*CreateImageCacheRequestAcrRegistryInfos) *CreateImageCacheRequest {
	s.AcrRegistryInfos = v
	return s
}

func (s *CreateImageCacheRequest) SetClientToken(v string) *CreateImageCacheRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateImageCacheRequest) SetEnableBaseImageCacheMatch(v bool) *CreateImageCacheRequest {
	s.EnableBaseImageCacheMatch = &v
	return s
}

func (s *CreateImageCacheRequest) SetImageCacheName(v string) *CreateImageCacheRequest {
	s.ImageCacheName = &v
	return s
}

func (s *CreateImageCacheRequest) SetImageRegistryCredentials(v []*CreateImageCacheRequestImageRegistryCredentials) *CreateImageCacheRequest {
	s.ImageRegistryCredentials = v
	return s
}

func (s *CreateImageCacheRequest) SetImages(v []*string) *CreateImageCacheRequest {
	s.Images = v
	return s
}

func (s *CreateImageCacheRequest) SetNetworkConfig(v *CreateImageCacheRequestNetworkConfig) *CreateImageCacheRequest {
	s.NetworkConfig = v
	return s
}

func (s *CreateImageCacheRequest) SetPlatform(v string) *CreateImageCacheRequest {
	s.Platform = &v
	return s
}

func (s *CreateImageCacheRequest) SetRegionId(v string) *CreateImageCacheRequest {
	s.RegionId = &v
	return s
}

func (s *CreateImageCacheRequest) SetResourceGroupId(v string) *CreateImageCacheRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateImageCacheRequest) SetTags(v []*CreateImageCacheRequestTags) *CreateImageCacheRequest {
	s.Tags = v
	return s
}

func (s *CreateImageCacheRequest) SetType(v string) *CreateImageCacheRequest {
	s.Type = &v
	return s
}

func (s *CreateImageCacheRequest) Validate() error {
	if s.AcrRegistryInfos != nil {
		for _, item := range s.AcrRegistryInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ImageRegistryCredentials != nil {
		for _, item := range s.ImageRegistryCredentials {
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
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateImageCacheRequestAcrRegistryInfos struct {
	// The ID of the ACR Enterprise instance.
	//
	// example:
	//
	// cri-nwj395hgf6f*****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region to which the ACR Enterprise instance belongs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateImageCacheRequestAcrRegistryInfos) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheRequestAcrRegistryInfos) GoString() string {
	return s.String()
}

func (s *CreateImageCacheRequestAcrRegistryInfos) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateImageCacheRequestAcrRegistryInfos) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateImageCacheRequestAcrRegistryInfos) SetInstanceId(v string) *CreateImageCacheRequestAcrRegistryInfos {
	s.InstanceId = &v
	return s
}

func (s *CreateImageCacheRequestAcrRegistryInfos) SetRegionId(v string) *CreateImageCacheRequestAcrRegistryInfos {
	s.RegionId = &v
	return s
}

func (s *CreateImageCacheRequestAcrRegistryInfos) Validate() error {
	return dara.Validate(s)
}

type CreateImageCacheRequestImageRegistryCredentials struct {
	// The password of the image registry.
	//
	// example:
	//
	// mypassword
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The address of the image registry without the http:// or https:// prefix.
	//
	// example:
	//
	// registry-vpc.cn-hangzhou.aliyuncs.com
	Server *string `json:"Server,omitempty" xml:"Server,omitempty"`
	// Specifies whether to skip certificate verification when you create an image cache by using images from a self-managed image registry that uses a self-signed certificate to prevent image pull failures caused by certificate verification failures.
	//
	// Default value: `false`.
	//
	// example:
	//
	// false
	SkipCertVerification *bool `json:"SkipCertVerification,omitempty" xml:"SkipCertVerification,omitempty"`
	// Specifies whether the service uses the HTTP protocol to pull images to prevent image pull failures caused by protocol mismatches.
	//
	// Default value: `false`.
	//
	// example:
	//
	// false
	UsePlainHttp *bool `json:"UsePlainHttp,omitempty" xml:"UsePlainHttp,omitempty"`
	// The username of the image registry.
	//
	// example:
	//
	// myusername
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s CreateImageCacheRequestImageRegistryCredentials) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheRequestImageRegistryCredentials) GoString() string {
	return s.String()
}

func (s *CreateImageCacheRequestImageRegistryCredentials) GetPassword() *string {
	return s.Password
}

func (s *CreateImageCacheRequestImageRegistryCredentials) GetServer() *string {
	return s.Server
}

func (s *CreateImageCacheRequestImageRegistryCredentials) GetSkipCertVerification() *bool {
	return s.SkipCertVerification
}

func (s *CreateImageCacheRequestImageRegistryCredentials) GetUsePlainHttp() *bool {
	return s.UsePlainHttp
}

func (s *CreateImageCacheRequestImageRegistryCredentials) GetUsername() *string {
	return s.Username
}

func (s *CreateImageCacheRequestImageRegistryCredentials) SetPassword(v string) *CreateImageCacheRequestImageRegistryCredentials {
	s.Password = &v
	return s
}

func (s *CreateImageCacheRequestImageRegistryCredentials) SetServer(v string) *CreateImageCacheRequestImageRegistryCredentials {
	s.Server = &v
	return s
}

func (s *CreateImageCacheRequestImageRegistryCredentials) SetSkipCertVerification(v bool) *CreateImageCacheRequestImageRegistryCredentials {
	s.SkipCertVerification = &v
	return s
}

func (s *CreateImageCacheRequestImageRegistryCredentials) SetUsePlainHttp(v bool) *CreateImageCacheRequestImageRegistryCredentials {
	s.UsePlainHttp = &v
	return s
}

func (s *CreateImageCacheRequestImageRegistryCredentials) SetUsername(v string) *CreateImageCacheRequestImageRegistryCredentials {
	s.Username = &v
	return s
}

func (s *CreateImageCacheRequestImageRegistryCredentials) Validate() error {
	return dara.Validate(s)
}

type CreateImageCacheRequestNetworkConfig struct {
	// The configurations of the elastic IP address (EIP) instance.
	EipInstance *CreateImageCacheRequestNetworkConfigEipInstance `json:"EipInstance,omitempty" xml:"EipInstance,omitempty" type:"Struct"`
	// The ID of the security group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sg-0jlgektkddwa42n*****
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The IDs of the vSwitches. You can specify up to 10 vSwitch IDs. One of the vSwitches is selected to pull the image.
	//
	// This parameter is required.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
}

func (s CreateImageCacheRequestNetworkConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheRequestNetworkConfig) GoString() string {
	return s.String()
}

func (s *CreateImageCacheRequestNetworkConfig) GetEipInstance() *CreateImageCacheRequestNetworkConfigEipInstance {
	return s.EipInstance
}

func (s *CreateImageCacheRequestNetworkConfig) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateImageCacheRequestNetworkConfig) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateImageCacheRequestNetworkConfig) SetEipInstance(v *CreateImageCacheRequestNetworkConfigEipInstance) *CreateImageCacheRequestNetworkConfig {
	s.EipInstance = v
	return s
}

func (s *CreateImageCacheRequestNetworkConfig) SetSecurityGroupId(v string) *CreateImageCacheRequestNetworkConfig {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateImageCacheRequestNetworkConfig) SetVSwitchIds(v []*string) *CreateImageCacheRequestNetworkConfig {
	s.VSwitchIds = v
	return s
}

func (s *CreateImageCacheRequestNetworkConfig) Validate() error {
	if s.EipInstance != nil {
		if err := s.EipInstance.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateImageCacheRequestNetworkConfigEipInstance struct {
	// Specifies whether automatic creation of an EIP is enabled.
	//
	// example:
	//
	// true
	AutoCreate *bool `json:"AutoCreate,omitempty" xml:"AutoCreate,omitempty"`
	// The bandwidth of the EIP for automatic creation. Unit: Mbit/s.
	//
	// example:
	//
	// 100
	Bandwidth *int32 `json:"Bandwidth,omitempty" xml:"Bandwidth,omitempty"`
	// The elastic IP address. This parameter takes precedence. If you specify this parameter, other parameters are ignored.
	//
	// example:
	//
	// eip-0jl0bx3fnpnjc9i4*****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s CreateImageCacheRequestNetworkConfigEipInstance) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheRequestNetworkConfigEipInstance) GoString() string {
	return s.String()
}

func (s *CreateImageCacheRequestNetworkConfigEipInstance) GetAutoCreate() *bool {
	return s.AutoCreate
}

func (s *CreateImageCacheRequestNetworkConfigEipInstance) GetBandwidth() *int32 {
	return s.Bandwidth
}

func (s *CreateImageCacheRequestNetworkConfigEipInstance) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateImageCacheRequestNetworkConfigEipInstance) SetAutoCreate(v bool) *CreateImageCacheRequestNetworkConfigEipInstance {
	s.AutoCreate = &v
	return s
}

func (s *CreateImageCacheRequestNetworkConfigEipInstance) SetBandwidth(v int32) *CreateImageCacheRequestNetworkConfigEipInstance {
	s.Bandwidth = &v
	return s
}

func (s *CreateImageCacheRequestNetworkConfigEipInstance) SetInstanceId(v string) *CreateImageCacheRequestNetworkConfigEipInstance {
	s.InstanceId = &v
	return s
}

func (s *CreateImageCacheRequestNetworkConfigEipInstance) Validate() error {
	return dara.Validate(s)
}

type CreateImageCacheRequestTags struct {
	// The tag key of the image cache.
	//
	// example:
	//
	// imc
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the image cache.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateImageCacheRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheRequestTags) GoString() string {
	return s.String()
}

func (s *CreateImageCacheRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateImageCacheRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateImageCacheRequestTags) SetKey(v string) *CreateImageCacheRequestTags {
	s.Key = &v
	return s
}

func (s *CreateImageCacheRequestTags) SetValue(v string) *CreateImageCacheRequestTags {
	s.Value = &v
	return s
}

func (s *CreateImageCacheRequestTags) Validate() error {
	return dara.Validate(s)
}
