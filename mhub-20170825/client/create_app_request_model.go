// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAppRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBundleId(v string) *CreateAppRequest
	GetBundleId() *string
	SetComplianceConfirmed(v bool) *CreateAppRequest
	GetComplianceConfirmed() *bool
	SetDataRegion(v string) *CreateAppRequest
	GetDataRegion() *string
	SetEncodedIcon(v string) *CreateAppRequest
	GetEncodedIcon() *string
	SetIndustryId(v string) *CreateAppRequest
	GetIndustryId() *string
	SetName(v string) *CreateAppRequest
	GetName() *string
	SetPackageName(v string) *CreateAppRequest
	GetPackageName() *string
	SetProductId(v string) *CreateAppRequest
	GetProductId() *string
	SetType(v int32) *CreateAppRequest
	GetType() *int32
}

type CreateAppRequest struct {
	// The bundle ID of the iOS application. This parameter is required when you create an iOS application.
	//
	// example:
	//
	// com.test.ios
	BundleId            *string `json:"BundleId,omitempty" xml:"BundleId,omitempty"`
	ComplianceConfirmed *bool   `json:"ComplianceConfirmed,omitempty" xml:"ComplianceConfirmed,omitempty"`
	// example:
	//
	// cn
	DataRegion *string `json:"DataRegion,omitempty" xml:"DataRegion,omitempty"`
	// The Base64-encoded string of the image.
	//
	// example:
	//
	// Base64-encoded image string
	EncodedIcon *string `json:"EncodedIcon,omitempty" xml:"EncodedIcon,omitempty"`
	// The ID of the industry to which the application belongs. Valid values:
	//
	// - 0: Social
	//
	// - 1: Photo and video
	//
	// - 2: Productivity
	//
	// - 3: Lifestyle
	//
	// - 4: Food and drink
	//
	// - 5: Utilities
	//
	// - 6: Entertainment
	//
	// - 7: Games
	//
	// - 8: Kids
	//
	// - 9: Education
	//
	// - 10: Newspapers and magazines
	//
	// - 11: Health and fitness
	//
	// - 12: Travel
	//
	// - 13: Music
	//
	// - 14: Sports
	//
	// - 15: Business
	//
	// - 16: News
	//
	// - 17: Finance
	//
	// - 18: Reference
	//
	// - 19: Navigation
	//
	// - 20: Medical
	//
	// - 21: Books
	//
	// - 22: Weather
	//
	// - 23: Smart IoT
	//
	// example:
	//
	// 1
	IndustryId *string `json:"IndustryId,omitempty" xml:"IndustryId,omitempty"`
	// The name of the application. The name can be up to 26 characters in length and cannot contain special characters other than underscores.
	//
	// This parameter is required.
	//
	// example:
	//
	// My application
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The package name of the Android application. This parameter is required when you create an Android application.
	//
	// example:
	//
	// com.test.android
	PackageName *string `json:"PackageName,omitempty" xml:"PackageName,omitempty"`
	// The ID of the workspace where the application is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The type of the application. Valid values:
	//
	// - 1: iOS
	//
	// - 2: Android
	//
	// - 8: Mobi web
	//
	// - 9: Mobi mobile
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateAppRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAppRequest) GoString() string {
	return s.String()
}

func (s *CreateAppRequest) GetBundleId() *string {
	return s.BundleId
}

func (s *CreateAppRequest) GetComplianceConfirmed() *bool {
	return s.ComplianceConfirmed
}

func (s *CreateAppRequest) GetDataRegion() *string {
	return s.DataRegion
}

func (s *CreateAppRequest) GetEncodedIcon() *string {
	return s.EncodedIcon
}

func (s *CreateAppRequest) GetIndustryId() *string {
	return s.IndustryId
}

func (s *CreateAppRequest) GetName() *string {
	return s.Name
}

func (s *CreateAppRequest) GetPackageName() *string {
	return s.PackageName
}

func (s *CreateAppRequest) GetProductId() *string {
	return s.ProductId
}

func (s *CreateAppRequest) GetType() *int32 {
	return s.Type
}

func (s *CreateAppRequest) SetBundleId(v string) *CreateAppRequest {
	s.BundleId = &v
	return s
}

func (s *CreateAppRequest) SetComplianceConfirmed(v bool) *CreateAppRequest {
	s.ComplianceConfirmed = &v
	return s
}

func (s *CreateAppRequest) SetDataRegion(v string) *CreateAppRequest {
	s.DataRegion = &v
	return s
}

func (s *CreateAppRequest) SetEncodedIcon(v string) *CreateAppRequest {
	s.EncodedIcon = &v
	return s
}

func (s *CreateAppRequest) SetIndustryId(v string) *CreateAppRequest {
	s.IndustryId = &v
	return s
}

func (s *CreateAppRequest) SetName(v string) *CreateAppRequest {
	s.Name = &v
	return s
}

func (s *CreateAppRequest) SetPackageName(v string) *CreateAppRequest {
	s.PackageName = &v
	return s
}

func (s *CreateAppRequest) SetProductId(v string) *CreateAppRequest {
	s.ProductId = &v
	return s
}

func (s *CreateAppRequest) SetType(v int32) *CreateAppRequest {
	s.Type = &v
	return s
}

func (s *CreateAppRequest) Validate() error {
	return dara.Validate(s)
}
