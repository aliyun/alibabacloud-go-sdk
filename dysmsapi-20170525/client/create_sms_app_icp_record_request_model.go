// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSmsAppIcpRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppApprovalDate(v string) *CreateSmsAppIcpRecordRequest
	GetAppApprovalDate() *string
	SetAppIcpLicenseNumber(v string) *CreateSmsAppIcpRecordRequest
	GetAppIcpLicenseNumber() *string
	SetAppIcpRecordPic(v string) *CreateSmsAppIcpRecordRequest
	GetAppIcpRecordPic() *string
	SetAppPrincipalUnitName(v string) *CreateSmsAppIcpRecordRequest
	GetAppPrincipalUnitName() *string
	SetAppRuntimePic(v string) *CreateSmsAppIcpRecordRequest
	GetAppRuntimePic() *string
	SetAppServiceName(v string) *CreateSmsAppIcpRecordRequest
	GetAppServiceName() *string
	SetAppStoreDownloadPic(v string) *CreateSmsAppIcpRecordRequest
	GetAppStoreDownloadPic() *string
	SetDomain(v string) *CreateSmsAppIcpRecordRequest
	GetDomain() *string
	SetOwnerId(v int64) *CreateSmsAppIcpRecordRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *CreateSmsAppIcpRecordRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateSmsAppIcpRecordRequest
	GetResourceOwnerId() *int64
}

type CreateSmsAppIcpRecordRequest struct {
	// The ICP filing approval date. The format is YYYY-MM-DD.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2025-05-22
	AppApprovalDate *string `json:"AppApprovalDate,omitempty" xml:"AppApprovalDate,omitempty"`
	// The ICP filing/license number. The length cannot exceed 15 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// 浙B2-20080101
	AppIcpLicenseNumber *string `json:"AppIcpLicenseNumber,omitempty" xml:"AppIcpLicenseNumber,omitempty"`
	// The fileKey of the APP-ICP filing details screenshot.
	//
	// 1. ICP filing query method:
	//
	// Go to the [MIIT Service Platform](https://beian.miit.gov.cn/#/Integrated/recordQuery) to query the ICP filing and go to the details page.
	//
	// 2. ICP filing file information uploaded to OSS. File upload requirements:
	//
	// - The name of the file to be uploaded cannot contain Chinese characters or special characters.
	//
	// - Only JPG, PNG, GIF, and JPEG image formats are supported. The image size cannot exceed 5 MB.
	//
	// - The screenshot must contain the complete URL.
	//
	// - Select APP for the filing type in the search.
	//
	// - The name of the sponsoring unit must be exactly the same as the name of the enterprise or institution associated with the signature qualification.
	//
	// - The ICP filing/license number must be complete and clear.
	//
	// - The service name must be exactly the same as the signature name.
	//
	// 3. How to obtain the fileKey: [Upload files through OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456/test1719383196031.jpg
	AppIcpRecordPic *string `json:"AppIcpRecordPic,omitempty" xml:"AppIcpRecordPic,omitempty"`
	// ICP filing: the name of the sponsoring unit. The length cannot exceed 50 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud Computing Ltd
	AppPrincipalUnitName *string `json:"AppPrincipalUnitName,omitempty" xml:"AppPrincipalUnitName,omitempty"`
	// The OSS key of the APP actual runtime screenshot.
	//
	// example:
	//
	// Sample value sample value sample value
	AppRuntimePic *string `json:"AppRuntimePic,omitempty" xml:"AppRuntimePic,omitempty"`
	// ICP filing: the service name. The length cannot exceed 15 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud
	AppServiceName *string `json:"AppServiceName,omitempty" xml:"AppServiceName,omitempty"`
	// The OSS key of the APP app store download screenshot.
	//
	// example:
	//
	// Sample value sample value sample value
	AppStoreDownloadPic *string `json:"AppStoreDownloadPic,omitempty" xml:"AppStoreDownloadPic,omitempty"`
	// The APP app store link.
	//
	// >
	//
	// > - The link must start with http:// or https://.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://apps.apple.com/cn/app/alibaba-cloud/id981011420
	Domain               *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s CreateSmsAppIcpRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSmsAppIcpRecordRequest) GoString() string {
	return s.String()
}

func (s *CreateSmsAppIcpRecordRequest) GetAppApprovalDate() *string {
	return s.AppApprovalDate
}

func (s *CreateSmsAppIcpRecordRequest) GetAppIcpLicenseNumber() *string {
	return s.AppIcpLicenseNumber
}

func (s *CreateSmsAppIcpRecordRequest) GetAppIcpRecordPic() *string {
	return s.AppIcpRecordPic
}

func (s *CreateSmsAppIcpRecordRequest) GetAppPrincipalUnitName() *string {
	return s.AppPrincipalUnitName
}

func (s *CreateSmsAppIcpRecordRequest) GetAppRuntimePic() *string {
	return s.AppRuntimePic
}

func (s *CreateSmsAppIcpRecordRequest) GetAppServiceName() *string {
	return s.AppServiceName
}

func (s *CreateSmsAppIcpRecordRequest) GetAppStoreDownloadPic() *string {
	return s.AppStoreDownloadPic
}

func (s *CreateSmsAppIcpRecordRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateSmsAppIcpRecordRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateSmsAppIcpRecordRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateSmsAppIcpRecordRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateSmsAppIcpRecordRequest) SetAppApprovalDate(v string) *CreateSmsAppIcpRecordRequest {
	s.AppApprovalDate = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetAppIcpLicenseNumber(v string) *CreateSmsAppIcpRecordRequest {
	s.AppIcpLicenseNumber = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetAppIcpRecordPic(v string) *CreateSmsAppIcpRecordRequest {
	s.AppIcpRecordPic = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetAppPrincipalUnitName(v string) *CreateSmsAppIcpRecordRequest {
	s.AppPrincipalUnitName = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetAppRuntimePic(v string) *CreateSmsAppIcpRecordRequest {
	s.AppRuntimePic = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetAppServiceName(v string) *CreateSmsAppIcpRecordRequest {
	s.AppServiceName = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetAppStoreDownloadPic(v string) *CreateSmsAppIcpRecordRequest {
	s.AppStoreDownloadPic = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetDomain(v string) *CreateSmsAppIcpRecordRequest {
	s.Domain = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetOwnerId(v int64) *CreateSmsAppIcpRecordRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetResourceOwnerAccount(v string) *CreateSmsAppIcpRecordRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) SetResourceOwnerId(v int64) *CreateSmsAppIcpRecordRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateSmsAppIcpRecordRequest) Validate() error {
	return dara.Validate(s)
}
