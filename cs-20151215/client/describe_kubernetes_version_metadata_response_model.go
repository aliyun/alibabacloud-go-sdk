// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKubernetesVersionMetadataResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeKubernetesVersionMetadataResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeKubernetesVersionMetadataResponse
	GetStatusCode() *int32
	SetBody(v []*DescribeKubernetesVersionMetadataResponseBody) *DescribeKubernetesVersionMetadataResponse
	GetBody() []*DescribeKubernetesVersionMetadataResponseBody
}

type DescribeKubernetesVersionMetadataResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       []*DescribeKubernetesVersionMetadataResponseBody `json:"body,omitempty" xml:"body,omitempty" type:"Repeated"`
}

func (s DescribeKubernetesVersionMetadataResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeKubernetesVersionMetadataResponse) GoString() string {
	return s.String()
}

func (s *DescribeKubernetesVersionMetadataResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeKubernetesVersionMetadataResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeKubernetesVersionMetadataResponse) GetBody() []*DescribeKubernetesVersionMetadataResponseBody {
	return s.Body
}

func (s *DescribeKubernetesVersionMetadataResponse) SetHeaders(v map[string]*string) *DescribeKubernetesVersionMetadataResponse {
	s.Headers = v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponse) SetStatusCode(v int32) *DescribeKubernetesVersionMetadataResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponse) SetBody(v []*DescribeKubernetesVersionMetadataResponseBody) *DescribeKubernetesVersionMetadataResponse {
	s.Body = v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponse) Validate() error {
	if s.Body != nil {
		for _, item := range s.Body {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeKubernetesVersionMetadataResponseBody struct {
	// The features of the Kubernetes version.
	//
	// example:
	//
	// {
	//
	//       "AnyAZ": true,
	//
	//       "ChargeType": "PostPaid"
	//
	// }
	Capabilities map[string]interface{} `json:"capabilities,omitempty" xml:"capabilities,omitempty"`
	// Indicates whether the Kubernetes version can be used to create clusters.
	//
	// example:
	//
	// true
	Creatable *bool `json:"creatable,omitempty" xml:"creatable,omitempty"`
	// The expiration time of the Kubernetes version, in ISO 8601 format with time zone information.
	//
	// example:
	//
	// 2026-01-30T00:00:00Z
	ExpirationDate *string `json:"expiration_date,omitempty" xml:"expiration_date,omitempty"`
	// The expiration time of the extended support for the Kubernetes version, in ISO 8601 UTC format, such as 2026-04-30T00:00:00Z. An empty value indicates that extended support is not provided for this version.
	//
	// example:
	//
	// 2026-04-30T00:00:00Z
	ExtendedExpirationDate *string `json:"extended_expiration_date,omitempty" xml:"extended_expiration_date,omitempty"`
	// The list of system images.
	Images []*DescribeKubernetesVersionMetadataResponseBodyImages `json:"images,omitempty" xml:"images,omitempty" type:"Repeated"`
	// The metadata of the Kubernetes version.
	//
	// example:
	//
	// {
	//
	//       "KubernetesVersion": "1.31.1-aliyun.1",
	//
	//       "SubClass": "default",
	//
	//       "ServiceCIDR": ""
	//
	// }
	MetaData map[string]interface{} `json:"meta_data,omitempty" xml:"meta_data,omitempty"`
	// The release time of the Kubernetes version, in ISO 8601 format with time zone information.
	//
	// example:
	//
	// 2025-01-30T00:00:00Z
	ReleaseDate *string `json:"release_date,omitempty" xml:"release_date,omitempty"`
	// The container runtime configurations.
	Runtimes []*Runtime `json:"runtimes,omitempty" xml:"runtimes,omitempty" type:"Repeated"`
	// The support policy required to obtain this patch version. The value is case-sensitive. Valid values:
	//
	// - Standard: Standard patch version.
	//
	// - Extended: Patch version exclusive to the extended support period, which includes backported CVE and critical bug fixes. Only clusters with extended support enabled can be upgraded to this version.
	//
	// This field always has a value. It shares the same name and value range as the support_policy of the cluster. You can directly compare the policy enabled for the cluster with the policy required for this version.
	//
	// example:
	//
	// Extended
	SupportPolicy *string `json:"support_policy,omitempty" xml:"support_policy,omitempty"`
	// The list of upgradable versions.
	UpgradableVersions []*string `json:"upgradable_versions,omitempty" xml:"upgradable_versions,omitempty" type:"Repeated"`
	// The Kubernetes version released by ACK. For more information about versions, see [Kubernetes version release overview](https://help.aliyun.com/document_detail/185269.html).
	//
	// example:
	//
	// 1.31.1-aliyun.1
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s DescribeKubernetesVersionMetadataResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeKubernetesVersionMetadataResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetCapabilities() map[string]interface{} {
	return s.Capabilities
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetCreatable() *bool {
	return s.Creatable
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetExpirationDate() *string {
	return s.ExpirationDate
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetExtendedExpirationDate() *string {
	return s.ExtendedExpirationDate
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetImages() []*DescribeKubernetesVersionMetadataResponseBodyImages {
	return s.Images
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetMetaData() map[string]interface{} {
	return s.MetaData
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetReleaseDate() *string {
	return s.ReleaseDate
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetRuntimes() []*Runtime {
	return s.Runtimes
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetSupportPolicy() *string {
	return s.SupportPolicy
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetUpgradableVersions() []*string {
	return s.UpgradableVersions
}

func (s *DescribeKubernetesVersionMetadataResponseBody) GetVersion() *string {
	return s.Version
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetCapabilities(v map[string]interface{}) *DescribeKubernetesVersionMetadataResponseBody {
	s.Capabilities = v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetCreatable(v bool) *DescribeKubernetesVersionMetadataResponseBody {
	s.Creatable = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetExpirationDate(v string) *DescribeKubernetesVersionMetadataResponseBody {
	s.ExpirationDate = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetExtendedExpirationDate(v string) *DescribeKubernetesVersionMetadataResponseBody {
	s.ExtendedExpirationDate = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetImages(v []*DescribeKubernetesVersionMetadataResponseBodyImages) *DescribeKubernetesVersionMetadataResponseBody {
	s.Images = v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetMetaData(v map[string]interface{}) *DescribeKubernetesVersionMetadataResponseBody {
	s.MetaData = v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetReleaseDate(v string) *DescribeKubernetesVersionMetadataResponseBody {
	s.ReleaseDate = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetRuntimes(v []*Runtime) *DescribeKubernetesVersionMetadataResponseBody {
	s.Runtimes = v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetSupportPolicy(v string) *DescribeKubernetesVersionMetadataResponseBody {
	s.SupportPolicy = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetUpgradableVersions(v []*string) *DescribeKubernetesVersionMetadataResponseBody {
	s.UpgradableVersions = v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) SetVersion(v string) *DescribeKubernetesVersionMetadataResponseBody {
	s.Version = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBody) Validate() error {
	if s.Images != nil {
		for _, item := range s.Images {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Runtimes != nil {
		for _, item := range s.Runtimes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeKubernetesVersionMetadataResponseBodyImages struct {
	// The image architecture.
	//
	// example:
	//
	// x86_64
	Architecture *string `json:"architecture,omitempty" xml:"architecture,omitempty"`
	// The image category. Valid values:
	//
	// - `system`: Public images.
	//
	// - `self`: Custom images.
	//
	// - `others`: Shared images.
	//
	// - `marketplace`: Alibaba Cloud Marketplace images.
	//
	// example:
	//
	// system
	ImageCategory *string `json:"image_category,omitempty" xml:"image_category,omitempty"`
	// The image ID.
	//
	// example:
	//
	// aliyun_3_x64_20G_alibase_20241218.vhd
	ImageId *string `json:"image_id,omitempty" xml:"image_id,omitempty"`
	// The image name.
	//
	// example:
	//
	// Alibaba Cloud Linux 3.2104
	ImageName *string `json:"image_name,omitempty" xml:"image_name,omitempty"`
	// The operating system distribution type. We recommend that you use this field to specify the node operating system. Valid values:
	//
	// - `CentOS`
	//
	// - `AliyunLinux`
	//
	// - `AliyunLinux Qboot`
	//
	// - `AliyunLinuxUEFI`
	//
	// - `AliyunLinux3`
	//
	// - `Windows`
	//
	// - `WindowsCore`
	//
	// - `AliyunLinux3Arm64`
	//
	// - `ContainerOS`
	//
	// example:
	//
	// AliyunLinux3
	ImageType *string `json:"image_type,omitempty" xml:"image_type,omitempty"`
	// The operating system type. Valid values:
	//
	// - `Windows`
	//
	// - `Linux`
	//
	// example:
	//
	// Linux
	OsType *string `json:"os_type,omitempty" xml:"os_type,omitempty"`
	// The image version.
	//
	// example:
	//
	// 3.2104
	OsVersion *string `json:"os_version,omitempty" xml:"os_version,omitempty"`
	// The operating system platform. Valid values:
	//
	// - `AliyunLinux`
	//
	// - `CentOS`
	//
	// - `Windows`
	//
	// - `WindowsCore`
	//
	// example:
	//
	// AliyunLinux
	Platform *string `json:"platform,omitempty" xml:"platform,omitempty"`
}

func (s DescribeKubernetesVersionMetadataResponseBodyImages) String() string {
	return dara.Prettify(s)
}

func (s DescribeKubernetesVersionMetadataResponseBodyImages) GoString() string {
	return s.String()
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetArchitecture() *string {
	return s.Architecture
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetImageCategory() *string {
	return s.ImageCategory
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetImageType() *string {
	return s.ImageType
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetOsType() *string {
	return s.OsType
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetOsVersion() *string {
	return s.OsVersion
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) GetPlatform() *string {
	return s.Platform
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetArchitecture(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.Architecture = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetImageCategory(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.ImageCategory = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetImageId(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.ImageId = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetImageName(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.ImageName = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetImageType(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.ImageType = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetOsType(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.OsType = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetOsVersion(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.OsVersion = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) SetPlatform(v string) *DescribeKubernetesVersionMetadataResponseBodyImages {
	s.Platform = &v
	return s
}

func (s *DescribeKubernetesVersionMetadataResponseBodyImages) Validate() error {
	return dara.Validate(s)
}
