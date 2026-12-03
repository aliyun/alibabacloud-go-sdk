// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeToRCSSignatureRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v int64) *UpgradeToRCSSignatureRequest
	GetCategory() *int64
	SetDescription(v string) *UpgradeToRCSSignatureRequest
	GetDescription() *string
	SetLatitude(v string) *UpgradeToRCSSignatureRequest
	GetLatitude() *string
	SetLogo(v string) *UpgradeToRCSSignatureRequest
	GetLogo() *string
	SetLongitude(v string) *UpgradeToRCSSignatureRequest
	GetLongitude() *string
	SetOfficeAddress(v string) *UpgradeToRCSSignatureRequest
	GetOfficeAddress() *string
	SetServiceEmail(v string) *UpgradeToRCSSignatureRequest
	GetServiceEmail() *string
	SetServicePhone(v string) *UpgradeToRCSSignatureRequest
	GetServicePhone() *string
	SetServiceTerms(v string) *UpgradeToRCSSignatureRequest
	GetServiceTerms() *string
	SetServiceWebsite(v string) *UpgradeToRCSSignatureRequest
	GetServiceWebsite() *string
	SetSignName(v string) *UpgradeToRCSSignatureRequest
	GetSignName() *string
}

type UpgradeToRCSSignatureRequest struct {
	// The industry type number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Category *int64 `json:"Category,omitempty" xml:"Category,omitempty"`
	// The description. Must not contain double quotation marks, backslashes, or emoji.
	//
	// This parameter is required.
	//
	// example:
	//
	// Aliyun official Chatbot
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The latitude of the address location. Must be in numeric format with up to three decimal places.
	//
	// example:
	//
	// 30.000
	Latitude *string `json:"Latitude,omitempty" xml:"Latitude,omitempty"`
	// The fileKey of the logo image. Obtain this value by uploading the image through the [GetOSSInfoForUploadFile](~~GetOSSInfoForUploadFile~~) operation. The logo image must not exceed 50 KB in size and must be 400 × 400 pixels.
	//
	// This parameter is required.
	Logo *string `json:"Logo,omitempty" xml:"Logo,omitempty"`
	// The longitude of the address location. Must be in numeric format with up to three decimal places.
	//
	// example:
	//
	// 120.000
	Longitude *string `json:"Longitude,omitempty" xml:"Longitude,omitempty"`
	// The office address. Must not contain square brackets in Chinese or English.
	//
	// example:
	//
	// No.XX, XX Road, Xihu District, Hangzhou
	OfficeAddress *string `json:"OfficeAddress,omitempty" xml:"OfficeAddress,omitempty"`
	// The service email address. Must not contain Chinese characters.
	//
	// example:
	//
	// service@example.com
	ServiceEmail *string `json:"ServiceEmail,omitempty" xml:"ServiceEmail,omitempty"`
	// The service phone number. Must not contain Chinese characters.
	//
	// example:
	//
	// 400-800-****
	ServicePhone *string `json:"ServicePhone,omitempty" xml:"ServicePhone,omitempty"`
	// The URL of the terms of service. Must start with `http://` or `https://`.
	//
	// example:
	//
	// https://www.example.com/terms
	ServiceTerms *string `json:"ServiceTerms,omitempty" xml:"ServiceTerms,omitempty"`
	// The URL of the service website. Must start with `http://` or `https://`.
	//
	// example:
	//
	// https://www.example.com
	ServiceWebsite *string `json:"ServiceWebsite,omitempty" xml:"ServiceWebsite,omitempty"`
	// The signature name. Must be an existing, available SMS signature.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
}

func (s UpgradeToRCSSignatureRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeToRCSSignatureRequest) GoString() string {
	return s.String()
}

func (s *UpgradeToRCSSignatureRequest) GetCategory() *int64 {
	return s.Category
}

func (s *UpgradeToRCSSignatureRequest) GetDescription() *string {
	return s.Description
}

func (s *UpgradeToRCSSignatureRequest) GetLatitude() *string {
	return s.Latitude
}

func (s *UpgradeToRCSSignatureRequest) GetLogo() *string {
	return s.Logo
}

func (s *UpgradeToRCSSignatureRequest) GetLongitude() *string {
	return s.Longitude
}

func (s *UpgradeToRCSSignatureRequest) GetOfficeAddress() *string {
	return s.OfficeAddress
}

func (s *UpgradeToRCSSignatureRequest) GetServiceEmail() *string {
	return s.ServiceEmail
}

func (s *UpgradeToRCSSignatureRequest) GetServicePhone() *string {
	return s.ServicePhone
}

func (s *UpgradeToRCSSignatureRequest) GetServiceTerms() *string {
	return s.ServiceTerms
}

func (s *UpgradeToRCSSignatureRequest) GetServiceWebsite() *string {
	return s.ServiceWebsite
}

func (s *UpgradeToRCSSignatureRequest) GetSignName() *string {
	return s.SignName
}

func (s *UpgradeToRCSSignatureRequest) SetCategory(v int64) *UpgradeToRCSSignatureRequest {
	s.Category = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetDescription(v string) *UpgradeToRCSSignatureRequest {
	s.Description = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetLatitude(v string) *UpgradeToRCSSignatureRequest {
	s.Latitude = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetLogo(v string) *UpgradeToRCSSignatureRequest {
	s.Logo = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetLongitude(v string) *UpgradeToRCSSignatureRequest {
	s.Longitude = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetOfficeAddress(v string) *UpgradeToRCSSignatureRequest {
	s.OfficeAddress = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetServiceEmail(v string) *UpgradeToRCSSignatureRequest {
	s.ServiceEmail = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetServicePhone(v string) *UpgradeToRCSSignatureRequest {
	s.ServicePhone = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetServiceTerms(v string) *UpgradeToRCSSignatureRequest {
	s.ServiceTerms = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetServiceWebsite(v string) *UpgradeToRCSSignatureRequest {
	s.ServiceWebsite = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) SetSignName(v string) *UpgradeToRCSSignatureRequest {
	s.SignName = &v
	return s
}

func (s *UpgradeToRCSSignatureRequest) Validate() error {
	return dara.Validate(s)
}
