// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAppRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppKey(v string) *ModifyAppRequest
	GetAppKey() *string
	SetBundleId(v string) *ModifyAppRequest
	GetBundleId() *string
	SetEncodedIcon(v string) *ModifyAppRequest
	GetEncodedIcon() *string
	SetIndustryId(v int32) *ModifyAppRequest
	GetIndustryId() *int32
	SetName(v string) *ModifyAppRequest
	GetName() *string
	SetPackageName(v string) *ModifyAppRequest
	GetPackageName() *string
}

type ModifyAppRequest struct {
	// The AppKey of the application, which uniquely identifies the application in API requests.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	AppKey *string `json:"AppKey,omitempty" xml:"AppKey,omitempty"`
	// The bundle ID of the iOS application.
	//
	// example:
	//
	// com.test.ios
	BundleId *string `json:"BundleId,omitempty" xml:"BundleId,omitempty"`
	// The Base64-encoded string of the image.
	//
	// example:
	//
	// Base64-encoded string of the image
	EncodedIcon *string `json:"EncodedIcon,omitempty" xml:"EncodedIcon,omitempty"`
	// The ID of the industry. Valid values:
	//
	//
	//
	//      	- 0: social
	//
	//      	- 1: photography and videography
	//
	//      	- 2: productivity
	//
	//      	- 3: lifestyle
	//
	//      	- 4: food and drink
	//
	//      	- 5: utilities
	//
	//      	- 6: entertainment
	//
	//      	- 7: games
	//
	//      	- 8: kids
	//
	//      	- 9: education
	//
	//      	- 10: newspapers and magazines
	//
	//      	- 11: health and fitness
	//
	//      	- 12: travel
	//
	//      	- 13: music
	//
	//      	- 14: sports
	//
	//      	- 15: business
	//
	//      	- 16: news
	//
	//      	- 17: finance
	//
	//      	- 18: reference
	//
	//      	- 19: navigation
	//
	//      	- 20: medical
	//
	//      	- 21: books
	//
	//      	- 22: weather
	//
	//      	- 23: smart IoT
	//
	// example:
	//
	// 1
	IndustryId *int32 `json:"IndustryId,omitempty" xml:"IndustryId,omitempty"`
	// The name of the application.
	//
	// example:
	//
	// My application
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The package name of the Android application.
	//
	// example:
	//
	// com.test.android
	PackageName *string `json:"PackageName,omitempty" xml:"PackageName,omitempty"`
}

func (s ModifyAppRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAppRequest) GoString() string {
	return s.String()
}

func (s *ModifyAppRequest) GetAppKey() *string {
	return s.AppKey
}

func (s *ModifyAppRequest) GetBundleId() *string {
	return s.BundleId
}

func (s *ModifyAppRequest) GetEncodedIcon() *string {
	return s.EncodedIcon
}

func (s *ModifyAppRequest) GetIndustryId() *int32 {
	return s.IndustryId
}

func (s *ModifyAppRequest) GetName() *string {
	return s.Name
}

func (s *ModifyAppRequest) GetPackageName() *string {
	return s.PackageName
}

func (s *ModifyAppRequest) SetAppKey(v string) *ModifyAppRequest {
	s.AppKey = &v
	return s
}

func (s *ModifyAppRequest) SetBundleId(v string) *ModifyAppRequest {
	s.BundleId = &v
	return s
}

func (s *ModifyAppRequest) SetEncodedIcon(v string) *ModifyAppRequest {
	s.EncodedIcon = &v
	return s
}

func (s *ModifyAppRequest) SetIndustryId(v int32) *ModifyAppRequest {
	s.IndustryId = &v
	return s
}

func (s *ModifyAppRequest) SetName(v string) *ModifyAppRequest {
	s.Name = &v
	return s
}

func (s *ModifyAppRequest) SetPackageName(v string) *ModifyAppRequest {
	s.PackageName = &v
	return s
}

func (s *ModifyAppRequest) Validate() error {
	return dara.Validate(s)
}
