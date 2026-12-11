// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateImageCacheShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcrRegistryInfos(v []*CreateImageCacheShrinkRequestAcrRegistryInfos) *CreateImageCacheShrinkRequest
	GetAcrRegistryInfos() []*CreateImageCacheShrinkRequestAcrRegistryInfos
	SetClientToken(v string) *CreateImageCacheShrinkRequest
	GetClientToken() *string
	SetEnableBaseImageCacheMatch(v bool) *CreateImageCacheShrinkRequest
	GetEnableBaseImageCacheMatch() *bool
	SetImageCacheName(v string) *CreateImageCacheShrinkRequest
	GetImageCacheName() *string
	SetImageRegistryCredentials(v []*CreateImageCacheShrinkRequestImageRegistryCredentials) *CreateImageCacheShrinkRequest
	GetImageRegistryCredentials() []*CreateImageCacheShrinkRequestImageRegistryCredentials
	SetImages(v []*string) *CreateImageCacheShrinkRequest
	GetImages() []*string
	SetNetworkConfigShrink(v string) *CreateImageCacheShrinkRequest
	GetNetworkConfigShrink() *string
	SetPlatform(v string) *CreateImageCacheShrinkRequest
	GetPlatform() *string
	SetRegionId(v string) *CreateImageCacheShrinkRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateImageCacheShrinkRequest
	GetResourceGroupId() *string
	SetTags(v []*CreateImageCacheShrinkRequestTags) *CreateImageCacheShrinkRequest
	GetTags() []*CreateImageCacheShrinkRequestTags
	SetType(v string) *CreateImageCacheShrinkRequest
	GetType() *string
}

type CreateImageCacheShrinkRequest struct {
	// The ACR Enterprise instance information.
	AcrRegistryInfos []*CreateImageCacheShrinkRequestAcrRegistryInfos `json:"AcrRegistryInfos,omitempty" xml:"AcrRegistryInfos,omitempty" type:"Repeated"`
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
	ImageRegistryCredentials []*CreateImageCacheShrinkRequestImageRegistryCredentials `json:"ImageRegistryCredentials,omitempty" xml:"ImageRegistryCredentials,omitempty" type:"Repeated"`
	// The container images used to create the image cache. Currently, only one image is supported.
	//
	// This parameter is required.
	Images []*string `json:"Images,omitempty" xml:"Images,omitempty" type:"Repeated"`
	// The network configurations for pulling images when creating the image cache.
	//
	// This parameter is required.
	NetworkConfigShrink *string `json:"NetworkConfig,omitempty" xml:"NetworkConfig,omitempty"`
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
	Tags []*CreateImageCacheShrinkRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The type of the image cache. Valid values: `General` and `Base`. Default value: `General`.
	//
	// example:
	//
	// General
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateImageCacheShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateImageCacheShrinkRequest) GetAcrRegistryInfos() []*CreateImageCacheShrinkRequestAcrRegistryInfos {
	return s.AcrRegistryInfos
}

func (s *CreateImageCacheShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateImageCacheShrinkRequest) GetEnableBaseImageCacheMatch() *bool {
	return s.EnableBaseImageCacheMatch
}

func (s *CreateImageCacheShrinkRequest) GetImageCacheName() *string {
	return s.ImageCacheName
}

func (s *CreateImageCacheShrinkRequest) GetImageRegistryCredentials() []*CreateImageCacheShrinkRequestImageRegistryCredentials {
	return s.ImageRegistryCredentials
}

func (s *CreateImageCacheShrinkRequest) GetImages() []*string {
	return s.Images
}

func (s *CreateImageCacheShrinkRequest) GetNetworkConfigShrink() *string {
	return s.NetworkConfigShrink
}

func (s *CreateImageCacheShrinkRequest) GetPlatform() *string {
	return s.Platform
}

func (s *CreateImageCacheShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateImageCacheShrinkRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateImageCacheShrinkRequest) GetTags() []*CreateImageCacheShrinkRequestTags {
	return s.Tags
}

func (s *CreateImageCacheShrinkRequest) GetType() *string {
	return s.Type
}

func (s *CreateImageCacheShrinkRequest) SetAcrRegistryInfos(v []*CreateImageCacheShrinkRequestAcrRegistryInfos) *CreateImageCacheShrinkRequest {
	s.AcrRegistryInfos = v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetClientToken(v string) *CreateImageCacheShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetEnableBaseImageCacheMatch(v bool) *CreateImageCacheShrinkRequest {
	s.EnableBaseImageCacheMatch = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetImageCacheName(v string) *CreateImageCacheShrinkRequest {
	s.ImageCacheName = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetImageRegistryCredentials(v []*CreateImageCacheShrinkRequestImageRegistryCredentials) *CreateImageCacheShrinkRequest {
	s.ImageRegistryCredentials = v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetImages(v []*string) *CreateImageCacheShrinkRequest {
	s.Images = v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetNetworkConfigShrink(v string) *CreateImageCacheShrinkRequest {
	s.NetworkConfigShrink = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetPlatform(v string) *CreateImageCacheShrinkRequest {
	s.Platform = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetRegionId(v string) *CreateImageCacheShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetResourceGroupId(v string) *CreateImageCacheShrinkRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetTags(v []*CreateImageCacheShrinkRequestTags) *CreateImageCacheShrinkRequest {
	s.Tags = v
	return s
}

func (s *CreateImageCacheShrinkRequest) SetType(v string) *CreateImageCacheShrinkRequest {
	s.Type = &v
	return s
}

func (s *CreateImageCacheShrinkRequest) Validate() error {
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

type CreateImageCacheShrinkRequestAcrRegistryInfos struct {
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

func (s CreateImageCacheShrinkRequestAcrRegistryInfos) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheShrinkRequestAcrRegistryInfos) GoString() string {
	return s.String()
}

func (s *CreateImageCacheShrinkRequestAcrRegistryInfos) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateImageCacheShrinkRequestAcrRegistryInfos) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateImageCacheShrinkRequestAcrRegistryInfos) SetInstanceId(v string) *CreateImageCacheShrinkRequestAcrRegistryInfos {
	s.InstanceId = &v
	return s
}

func (s *CreateImageCacheShrinkRequestAcrRegistryInfos) SetRegionId(v string) *CreateImageCacheShrinkRequestAcrRegistryInfos {
	s.RegionId = &v
	return s
}

func (s *CreateImageCacheShrinkRequestAcrRegistryInfos) Validate() error {
	return dara.Validate(s)
}

type CreateImageCacheShrinkRequestImageRegistryCredentials struct {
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

func (s CreateImageCacheShrinkRequestImageRegistryCredentials) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheShrinkRequestImageRegistryCredentials) GoString() string {
	return s.String()
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) GetPassword() *string {
	return s.Password
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) GetServer() *string {
	return s.Server
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) GetSkipCertVerification() *bool {
	return s.SkipCertVerification
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) GetUsePlainHttp() *bool {
	return s.UsePlainHttp
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) GetUsername() *string {
	return s.Username
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) SetPassword(v string) *CreateImageCacheShrinkRequestImageRegistryCredentials {
	s.Password = &v
	return s
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) SetServer(v string) *CreateImageCacheShrinkRequestImageRegistryCredentials {
	s.Server = &v
	return s
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) SetSkipCertVerification(v bool) *CreateImageCacheShrinkRequestImageRegistryCredentials {
	s.SkipCertVerification = &v
	return s
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) SetUsePlainHttp(v bool) *CreateImageCacheShrinkRequestImageRegistryCredentials {
	s.UsePlainHttp = &v
	return s
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) SetUsername(v string) *CreateImageCacheShrinkRequestImageRegistryCredentials {
	s.Username = &v
	return s
}

func (s *CreateImageCacheShrinkRequestImageRegistryCredentials) Validate() error {
	return dara.Validate(s)
}

type CreateImageCacheShrinkRequestTags struct {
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

func (s CreateImageCacheShrinkRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateImageCacheShrinkRequestTags) GoString() string {
	return s.String()
}

func (s *CreateImageCacheShrinkRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateImageCacheShrinkRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateImageCacheShrinkRequestTags) SetKey(v string) *CreateImageCacheShrinkRequestTags {
	s.Key = &v
	return s
}

func (s *CreateImageCacheShrinkRequestTags) SetValue(v string) *CreateImageCacheShrinkRequestTags {
	s.Value = &v
	return s
}

func (s *CreateImageCacheShrinkRequestTags) Validate() error {
	return dara.Validate(s)
}
