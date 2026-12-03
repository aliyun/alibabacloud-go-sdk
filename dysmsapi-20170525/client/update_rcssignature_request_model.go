// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateRCSSignatureRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v int64) *UpdateRCSSignatureRequest
	GetCategory() *int64
	SetDescription(v string) *UpdateRCSSignatureRequest
	GetDescription() *string
	SetLatitude(v string) *UpdateRCSSignatureRequest
	GetLatitude() *string
	SetLogo(v string) *UpdateRCSSignatureRequest
	GetLogo() *string
	SetLongitude(v string) *UpdateRCSSignatureRequest
	GetLongitude() *string
	SetOfficeAddress(v string) *UpdateRCSSignatureRequest
	GetOfficeAddress() *string
	SetServiceEmail(v string) *UpdateRCSSignatureRequest
	GetServiceEmail() *string
	SetServicePhone(v string) *UpdateRCSSignatureRequest
	GetServicePhone() *string
	SetServiceTerms(v string) *UpdateRCSSignatureRequest
	GetServiceTerms() *string
	SetServiceWebsite(v string) *UpdateRCSSignatureRequest
	GetServiceWebsite() *string
	SetSignName(v string) *UpdateRCSSignatureRequest
	GetSignName() *string
}

type UpdateRCSSignatureRequest struct {
	// The industry type code. Valid values:
	//
	// - 01: Agriculture, forestry, animal husbandry, and fishery.
	//
	// - 02: Mining.
	//
	// - 03: Manufacturing.
	//
	// - 04: Production and supply of electricity, gas, and water.
	//
	// - 05: Construction.
	//
	// - 06: Transportation, storage, and postal services.
	//
	// - 07: Information transmission, software, and information technology services.
	//
	// - 08: Wholesale and retail.
	//
	// - 09: Accommodation and catering.
	//
	// - 10: Finance.
	//
	// - 11: Real estate.
	//
	// - 12: Leasing and business services.
	//
	// - 13: Scientific research and technology services.
	//
	// - 14: Water conservancy, environment, and public facilities management.
	//
	// - 15: Residential services, repairs, and other services.
	//
	// - 16: Education.
	//
	// - 17: Health, social security, and social welfare.
	//
	// - 18: Culture, sports, and entertainment.
	//
	// - 19: Public administration and social organizations.
	//
	// - 20: International organizations.
	//
	// - 21: National defense.
	//
	// This parameter is required.
	//
	// example:
	//
	// 01
	Category *int64 `json:"Category,omitempty" xml:"Category,omitempty"`
	// The description. English double quotation marks, backslashes, and emoji characters are not allowed.
	//
	// This parameter is required.
	//
	// example:
	//
	// Aliyun official Chatbot
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The latitude of the address location. The value must be in numeric format with up to three decimal places.
	//
	// example:
	//
	// 30.000
	Latitude *string `json:"Latitude,omitempty" xml:"Latitude,omitempty"`
	// The fileKey of the logo image.
	//
	// - Call the [GetOSSInfoForUploadFile](~~GetOSSInfoForUploadFile~~) operation to retrieve OSS configuration information. Set the BusinessType parameter to fcMediasms, upload the image to OSS, and then obtain the fileKey. For more information, see [Upload files through OSS](https://www.alibabacloud.com/help/en/sms/upload-files-through-oss).
	//
	// - The logo image must not exceed 50 KB in size and must be 400 × 400 pixels.
	//
	// This parameter is required.
	Logo *string `json:"Logo,omitempty" xml:"Logo,omitempty"`
	// The longitude of the address location. The value must be in numeric format with up to three decimal places.
	//
	// example:
	//
	// 120.000
	Longitude *string `json:"Longitude,omitempty" xml:"Longitude,omitempty"`
	// The office address. Chinese or English square brackets are not allowed.
	//
	// example:
	//
	// No.XX, XX Road, Xihu District, Hangzhou
	OfficeAddress *string `json:"OfficeAddress,omitempty" xml:"OfficeAddress,omitempty"`
	// The service email address. Chinese characters are not allowed.
	//
	// example:
	//
	// service@example.com
	ServiceEmail *string `json:"ServiceEmail,omitempty" xml:"ServiceEmail,omitempty"`
	// The service phone number. Chinese characters are not allowed.
	//
	// example:
	//
	// 400-800-****
	ServicePhone *string `json:"ServicePhone,omitempty" xml:"ServicePhone,omitempty"`
	// The URL of the terms of service. The value must start with http:// or https://.
	//
	// example:
	//
	// https://www.example.com/terms
	ServiceTerms *string `json:"ServiceTerms,omitempty" xml:"ServiceTerms,omitempty"`
	// The URL of the service website. The value must start with http:// or https://.
	//
	// example:
	//
	// https://www.example.com
	ServiceWebsite *string `json:"ServiceWebsite,omitempty" xml:"ServiceWebsite,omitempty"`
	// The signature name. The signature name cannot be modified. It is used only to locate the 5G signature to edit. The value must be an existing, active text SMS signature.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
}

func (s UpdateRCSSignatureRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateRCSSignatureRequest) GoString() string {
	return s.String()
}

func (s *UpdateRCSSignatureRequest) GetCategory() *int64 {
	return s.Category
}

func (s *UpdateRCSSignatureRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateRCSSignatureRequest) GetLatitude() *string {
	return s.Latitude
}

func (s *UpdateRCSSignatureRequest) GetLogo() *string {
	return s.Logo
}

func (s *UpdateRCSSignatureRequest) GetLongitude() *string {
	return s.Longitude
}

func (s *UpdateRCSSignatureRequest) GetOfficeAddress() *string {
	return s.OfficeAddress
}

func (s *UpdateRCSSignatureRequest) GetServiceEmail() *string {
	return s.ServiceEmail
}

func (s *UpdateRCSSignatureRequest) GetServicePhone() *string {
	return s.ServicePhone
}

func (s *UpdateRCSSignatureRequest) GetServiceTerms() *string {
	return s.ServiceTerms
}

func (s *UpdateRCSSignatureRequest) GetServiceWebsite() *string {
	return s.ServiceWebsite
}

func (s *UpdateRCSSignatureRequest) GetSignName() *string {
	return s.SignName
}

func (s *UpdateRCSSignatureRequest) SetCategory(v int64) *UpdateRCSSignatureRequest {
	s.Category = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetDescription(v string) *UpdateRCSSignatureRequest {
	s.Description = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetLatitude(v string) *UpdateRCSSignatureRequest {
	s.Latitude = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetLogo(v string) *UpdateRCSSignatureRequest {
	s.Logo = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetLongitude(v string) *UpdateRCSSignatureRequest {
	s.Longitude = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetOfficeAddress(v string) *UpdateRCSSignatureRequest {
	s.OfficeAddress = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetServiceEmail(v string) *UpdateRCSSignatureRequest {
	s.ServiceEmail = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetServicePhone(v string) *UpdateRCSSignatureRequest {
	s.ServicePhone = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetServiceTerms(v string) *UpdateRCSSignatureRequest {
	s.ServiceTerms = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetServiceWebsite(v string) *UpdateRCSSignatureRequest {
	s.ServiceWebsite = &v
	return s
}

func (s *UpdateRCSSignatureRequest) SetSignName(v string) *UpdateRCSSignatureRequest {
	s.SignName = &v
	return s
}

func (s *UpdateRCSSignatureRequest) Validate() error {
	return dara.Validate(s)
}
