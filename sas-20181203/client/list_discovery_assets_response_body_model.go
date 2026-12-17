// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDiscoveryAssetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDiscoveryAssets(v []*ListDiscoveryAssetsResponseBodyDiscoveryAssets) *ListDiscoveryAssetsResponseBody
	GetDiscoveryAssets() []*ListDiscoveryAssetsResponseBodyDiscoveryAssets
	SetPageInfo(v *ListDiscoveryAssetsResponseBodyPageInfo) *ListDiscoveryAssetsResponseBody
	GetPageInfo() *ListDiscoveryAssetsResponseBodyPageInfo
	SetRequestId(v string) *ListDiscoveryAssetsResponseBody
	GetRequestId() *string
}

type ListDiscoveryAssetsResponseBody struct {
	// The asset discovery list.
	DiscoveryAssets []*ListDiscoveryAssetsResponseBodyDiscoveryAssets `json:"DiscoveryAssets,omitempty" xml:"DiscoveryAssets,omitempty" type:"Repeated"`
	// The pagination information.
	PageInfo *ListDiscoveryAssetsResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 3B3F3A90-46A5-4023-A2D8-D68B14262F96
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListDiscoveryAssetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDiscoveryAssetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDiscoveryAssetsResponseBody) GetDiscoveryAssets() []*ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	return s.DiscoveryAssets
}

func (s *ListDiscoveryAssetsResponseBody) GetPageInfo() *ListDiscoveryAssetsResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListDiscoveryAssetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDiscoveryAssetsResponseBody) SetDiscoveryAssets(v []*ListDiscoveryAssetsResponseBodyDiscoveryAssets) *ListDiscoveryAssetsResponseBody {
	s.DiscoveryAssets = v
	return s
}

func (s *ListDiscoveryAssetsResponseBody) SetPageInfo(v *ListDiscoveryAssetsResponseBodyPageInfo) *ListDiscoveryAssetsResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListDiscoveryAssetsResponseBody) SetRequestId(v string) *ListDiscoveryAssetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBody) Validate() error {
	if s.DiscoveryAssets != nil {
		for _, item := range s.DiscoveryAssets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDiscoveryAssetsResponseBodyDiscoveryAssets struct {
	// The public key algorithm of the certificate.
	//
	// example:
	//
	// RSA
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The list of application components.
	ApplicationList []*string `json:"ApplicationList,omitempty" xml:"ApplicationList,omitempty" type:"Repeated"`
	// The number of cloud assets associated with the IP address.
	//
	// example:
	//
	// 3
	AssetCount *int32 `json:"AssetCount,omitempty" xml:"AssetCount,omitempty"`
	// The asset details. The value is a JSON string and is returned only in the subdomain scenario. Keys include portPreview (port preview list), portTotalCount, urlCount, pageUrlCount, apiUrlCount, staticUrlCount, and apiCount.
	//
	// example:
	//
	// {"portPreview":["80","443"],"portTotalCount":2,"urlCount":10,"pageUrlCount":6,"apiUrlCount":4,"staticUrlCount":3,"apiCount":2}
	AssetDetail *string `json:"AssetDetail,omitempty" xml:"AssetDetail,omitempty"`
	// The associated cloud asset information.
	AssetInfo *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo `json:"AssetInfo,omitempty" xml:"AssetInfo,omitempty" type:"Struct"`
	// The organization of the certificate subject.
	//
	// example:
	//
	// Example Organization
	Brand *string `json:"Brand,omitempty" xml:"Brand,omitempty"`
	// The certificate type.
	//
	// example:
	//
	// DV
	CertType *string `json:"CertType,omitempty" xml:"CertType,omitempty"`
	// The certificate version.
	//
	// example:
	//
	// 3
	CertVersion *string `json:"CertVersion,omitempty" xml:"CertVersion,omitempty"`
	// The country to which the IP address belongs.
	//
	// example:
	//
	// CN
	Country *string `json:"Country,omitempty" xml:"Country,omitempty"`
	// The creation time. The value is a UNIX timestamp in milliseconds. In the subdomain scenario, this is the WHOIS registration time. In the certificate scenario, this is the effective period of the certificate. In the website scenario, this is the discovery time.
	//
	// example:
	//
	// 1657244824669
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The WHOIS name server information. The value is a raw string and may be a JSON array string.
	//
	// example:
	//
	// ["ns1.example.test"]
	Dns *string `json:"Dns,omitempty" xml:"Dns,omitempty"`
	// The subdomain. In the domain name details scenario, this is a concatenation of the domain name and port. In the cloud resource scenario, this is the asset key.
	//
	// example:
	//
	// www.example.test
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The original WHOIS domain name status.
	//
	// example:
	//
	// ok
	DomainStatus *string `json:"DomainStatus,omitempty" xml:"DomainStatus,omitempty"`
	// The expiration time. The value is a UNIX timestamp in milliseconds. In the subdomain scenario, this is the WHOIS expiration time. In the certificate scenario, this is the expiration time of the certificate.
	//
	// example:
	//
	// 1688780824669
	ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The ISP to which the IP address belongs.
	//
	// example:
	//
	// Alibaba
	ISP *string `json:"ISP,omitempty" xml:"ISP,omitempty"`
	// The ID of the asset record.
	//
	// example:
	//
	// 12345
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The IP address.
	//
	// example:
	//
	// 1.2.3.4
	IpAddress *string `json:"IpAddress,omitempty" xml:"IpAddress,omitempty"`
	// The organization of the certificate issuer.
	//
	// example:
	//
	// Example CA
	Issuer *string `json:"Issuer,omitempty" xml:"Issuer,omitempty"`
	// The certificate status. Valid values:
	//
	// - **ASSIGNED**: Normal.
	//
	// - **EXPIRED**: Expired.
	//
	// - **INVALID**: Invalid.
	//
	// example:
	//
	// ASSIGNED
	LicenseStatus *string `json:"LicenseStatus,omitempty" xml:"LicenseStatus,omitempty"`
	// The owning department. This field is returned only in the subdomain scenario.
	//
	// example:
	//
	// Security Department
	OwnerDepartment *string `json:"OwnerDepartment,omitempty" xml:"OwnerDepartment,omitempty"`
	// The port.
	//
	// example:
	//
	// 8443
	Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
	// The number of open ports for the IP address.
	//
	// example:
	//
	// 5
	PortCount *int32 `json:"PortCount,omitempty" xml:"PortCount,omitempty"`
	// The product fingerprint.
	//
	// example:
	//
	// nginx
	Product *string `json:"Product,omitempty" xml:"Product,omitempty"`
	// The protocol.
	//
	// example:
	//
	// https
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The domain name registrar.
	//
	// example:
	//
	// DNSPod, Inc.
	Reg *string `json:"Reg,omitempty" xml:"Reg,omitempty"`
	// The list of associated domain names.
	RelatedDomain []*string `json:"RelatedDomain,omitempty" xml:"RelatedDomain,omitempty" type:"Repeated"`
	// The list of associated IP addresses.
	RelatedIP []*string `json:"RelatedIP,omitempty" xml:"RelatedIP,omitempty" type:"Repeated"`
	// The ID of the cloud resource associated with the certificate.
	//
	// example:
	//
	// cas-8vb3a9f2****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The name of the cloud resource associated with the certificate.
	//
	// example:
	//
	// example-cert-resource
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
	// The root domain name.
	//
	// example:
	//
	// example.test
	RootDomain *string `json:"RootDomain,omitempty" xml:"RootDomain,omitempty"`
	// The certificate serial number sequence.
	//
	// example:
	//
	// 0A1B2C3D4E5F
	SerialNumber *string `json:"SerialNumber,omitempty" xml:"SerialNumber,omitempty"`
	// The service fingerprint.
	//
	// example:
	//
	// https
	Service *string `json:"Service,omitempty" xml:"Service,omitempty"`
	// The asset source. Valid values:
	//
	// - **CLOUD_ASSET**: Cloud asset.
	//
	// - **MULTI_CLOUD_ASSET**: Multi-cloud asset.
	//
	// - **OUT_CLOUD**: Asset outside the cloud.
	//
	// - **BLUE_TEAM_SCAN**: Blue team scan.
	//
	// - **ALIYUN_OPENAPI**: Alibaba Cloud OpenAPI.
	//
	// - **BLUE_TEAM_CUSTOM_FEATURE**: Blue team custom feature.
	//
	// example:
	//
	// CLOUD_ASSET
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The ownership status of the asset. Valid values:
	//
	// - **ASSIGNED**: Confirmed.
	//
	// - **UNCONFIRMED**: Unconfirmed.
	//
	// - **UNDER_INVESTIGATION**: Under investigation.
	//
	// - **IGNORED**: Ignored.
	//
	// - **NOT_OWNED**: Not owned.
	//
	// example:
	//
	// ASSIGNED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subdomain to which the website belongs.
	//
	// example:
	//
	// www.example.test
	SubDomain *string `json:"SubDomain,omitempty" xml:"SubDomain,omitempty"`
	// The list of asset tags. The list returns only TagId.
	TagList []*ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList `json:"TagList,omitempty" xml:"TagList,omitempty" type:"Repeated"`
	// The website name. This field is not returned in the current version.
	//
	// example:
	//
	// example-site
	WebName *string `json:"WebName,omitempty" xml:"WebName,omitempty"`
	// The website URL.
	//
	// example:
	//
	// https://www.example.test/one
	WebUrl *string `json:"WebUrl,omitempty" xml:"WebUrl,omitempty"`
	// The website version. This field is not returned in the current version.
	//
	// example:
	//
	// 1.0
	WebVersion *string `json:"WebVersion,omitempty" xml:"WebVersion,omitempty"`
}

func (s ListDiscoveryAssetsResponseBodyDiscoveryAssets) String() string {
	return dara.Prettify(s)
}

func (s ListDiscoveryAssetsResponseBodyDiscoveryAssets) GoString() string {
	return s.String()
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetApplicationList() []*string {
	return s.ApplicationList
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetAssetCount() *int32 {
	return s.AssetCount
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetAssetDetail() *string {
	return s.AssetDetail
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetAssetInfo() *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo {
	return s.AssetInfo
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetBrand() *string {
	return s.Brand
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetCertType() *string {
	return s.CertType
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetCertVersion() *string {
	return s.CertVersion
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetCountry() *string {
	return s.Country
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetDns() *string {
	return s.Dns
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetDomain() *string {
	return s.Domain
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetDomainStatus() *string {
	return s.DomainStatus
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetExpireTime() *int64 {
	return s.ExpireTime
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetISP() *string {
	return s.ISP
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetId() *int64 {
	return s.Id
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetIpAddress() *string {
	return s.IpAddress
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetIssuer() *string {
	return s.Issuer
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetLicenseStatus() *string {
	return s.LicenseStatus
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetOwnerDepartment() *string {
	return s.OwnerDepartment
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetPort() *string {
	return s.Port
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetPortCount() *int32 {
	return s.PortCount
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetProduct() *string {
	return s.Product
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetProtocol() *string {
	return s.Protocol
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetReg() *string {
	return s.Reg
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetRelatedDomain() []*string {
	return s.RelatedDomain
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetRelatedIP() []*string {
	return s.RelatedIP
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetResourceName() *string {
	return s.ResourceName
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetRootDomain() *string {
	return s.RootDomain
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetSerialNumber() *string {
	return s.SerialNumber
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetService() *string {
	return s.Service
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetSource() *string {
	return s.Source
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetStatus() *string {
	return s.Status
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetSubDomain() *string {
	return s.SubDomain
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetTagList() []*ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList {
	return s.TagList
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetWebName() *string {
	return s.WebName
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetWebUrl() *string {
	return s.WebUrl
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) GetWebVersion() *string {
	return s.WebVersion
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetAlgorithm(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Algorithm = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetApplicationList(v []*string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.ApplicationList = v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetAssetCount(v int32) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.AssetCount = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetAssetDetail(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.AssetDetail = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetAssetInfo(v *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.AssetInfo = v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetBrand(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Brand = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetCertType(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.CertType = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetCertVersion(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.CertVersion = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetCountry(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Country = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetCreateTime(v int64) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.CreateTime = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetDns(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Dns = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetDomain(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Domain = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetDomainStatus(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.DomainStatus = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetExpireTime(v int64) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.ExpireTime = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetISP(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.ISP = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetId(v int64) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Id = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetIpAddress(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.IpAddress = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetIssuer(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Issuer = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetLicenseStatus(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.LicenseStatus = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetOwnerDepartment(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.OwnerDepartment = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetPort(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Port = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetPortCount(v int32) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.PortCount = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetProduct(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Product = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetProtocol(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Protocol = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetReg(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Reg = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetRelatedDomain(v []*string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.RelatedDomain = v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetRelatedIP(v []*string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.RelatedIP = v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetResourceId(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.ResourceId = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetResourceName(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.ResourceName = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetRootDomain(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.RootDomain = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetSerialNumber(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.SerialNumber = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetService(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Service = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetSource(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Source = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetStatus(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.Status = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetSubDomain(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.SubDomain = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetTagList(v []*ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.TagList = v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetWebName(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.WebName = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetWebUrl(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.WebUrl = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) SetWebVersion(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssets {
	s.WebVersion = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssets) Validate() error {
	if s.AssetInfo != nil {
		if err := s.AssetInfo.Validate(); err != nil {
			return err
		}
	}
	if s.TagList != nil {
		for _, item := range s.TagList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo struct {
	// The subtype of the cloud asset.
	//
	// example:
	//
	// 0
	AssetSubType *int32 `json:"AssetSubType,omitempty" xml:"AssetSubType,omitempty"`
	// The cloud asset type.
	//
	// example:
	//
	// 0
	AssetType *int32 `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The instance ID of the cloud asset.
	//
	// example:
	//
	// i-bp18ifsr1tu1dx39****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the cloud asset instance. If the name is empty, the instance ID is returned.
	//
	// example:
	//
	// db-server-01
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The region ID of the cloud asset.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The vendor of the cloud asset. A value of 0 indicates Alibaba Cloud.
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) String() string {
	return dara.Prettify(s)
}

func (s ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) GoString() string {
	return s.String()
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) GetAssetSubType() *int32 {
	return s.AssetSubType
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) GetAssetType() *int32 {
	return s.AssetType
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) GetVendor() *int32 {
	return s.Vendor
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) SetAssetSubType(v int32) *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo {
	s.AssetSubType = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) SetAssetType(v int32) *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo {
	s.AssetType = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) SetInstanceId(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo {
	s.InstanceId = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) SetInstanceName(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo {
	s.InstanceName = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) SetRegionId(v string) *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo {
	s.RegionId = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) SetVendor(v int32) *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo {
	s.Vendor = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsAssetInfo) Validate() error {
	return dara.Validate(s)
}

type ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList struct {
	// The tag ID.
	//
	// example:
	//
	// 1
	TagId *int64 `json:"TagId,omitempty" xml:"TagId,omitempty"`
}

func (s ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList) String() string {
	return dara.Prettify(s)
}

func (s ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList) GoString() string {
	return s.String()
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList) GetTagId() *int64 {
	return s.TagId
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList) SetTagId(v int64) *ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList {
	s.TagId = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyDiscoveryAssetsTagList) Validate() error {
	return dara.Validate(s)
}

type ListDiscoveryAssetsResponseBodyPageInfo struct {
	// The number of entries on the current page.
	//
	// example:
	//
	// 10
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 100
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDiscoveryAssetsResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListDiscoveryAssetsResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) SetCount(v int32) *ListDiscoveryAssetsResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) SetCurrentPage(v int32) *ListDiscoveryAssetsResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) SetPageSize(v int32) *ListDiscoveryAssetsResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) SetTotalCount(v int32) *ListDiscoveryAssetsResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListDiscoveryAssetsResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
