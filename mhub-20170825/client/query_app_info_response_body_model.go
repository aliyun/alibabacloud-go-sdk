// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAppInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAppInfo(v *QueryAppInfoResponseBodyAppInfo) *QueryAppInfoResponseBody
	GetAppInfo() *QueryAppInfoResponseBodyAppInfo
	SetRequestId(v string) *QueryAppInfoResponseBody
	GetRequestId() *string
}

type QueryAppInfoResponseBody struct {
	// The basic information about the application.
	AppInfo *QueryAppInfoResponseBodyAppInfo `json:"AppInfo,omitempty" xml:"AppInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 126D4DDD-05A5-49B1-B18C-39C4A929BFB2
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s QueryAppInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryAppInfoResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAppInfoResponseBody) GetAppInfo() *QueryAppInfoResponseBodyAppInfo {
	return s.AppInfo
}

func (s *QueryAppInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryAppInfoResponseBody) SetAppInfo(v *QueryAppInfoResponseBodyAppInfo) *QueryAppInfoResponseBody {
	s.AppInfo = v
	return s
}

func (s *QueryAppInfoResponseBody) SetRequestId(v string) *QueryAppInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryAppInfoResponseBody) Validate() error {
	if s.AppInfo != nil {
		if err := s.AppInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAppInfoResponseBodyAppInfo struct {
	// The AppKey that uniquely identifies the application.
	//
	// example:
	//
	// 123456
	AppKey *string `json:"AppKey,omitempty" xml:"AppKey,omitempty"`
	// The name of the application.
	//
	// example:
	//
	// My application
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The bundle ID of the iOS application.
	//
	// example:
	//
	// com.test.ios
	BundleId *string `json:"BundleId,omitempty" xml:"BundleId,omitempty"`
	// Indicates whether the developer push certificate in the push configuration is available.
	//
	// example:
	//
	// false
	CertDevelopAvail *bool `json:"CertDevelopAvail,omitempty" xml:"CertDevelopAvail,omitempty"`
	// The expiration time of the push developer certificate, in UTC format.
	//
	// example:
	//
	// 2020-12-16T06:25:52Z
	CertDevelopExpiration *string `json:"CertDevelopExpiration,omitempty" xml:"CertDevelopExpiration,omitempty"`
	// Indicates whether the production push certificate in the push configuration is available.
	//
	// example:
	//
	// false
	CertProductAvail *bool `json:"CertProductAvail,omitempty" xml:"CertProductAvail,omitempty"`
	// The expiration time of the push production certificate, in UTC format.
	//
	// example:
	//
	// 2020-12-16T06:25:52Z
	CertProductExpiration *string `json:"CertProductExpiration,omitempty" xml:"CertProductExpiration,omitempty"`
	// The time when the application was created, in UTC format.
	//
	// example:
	//
	// 2020-12-16T06:25:52Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// example:
	//
	// cn
	DataRegion *string `json:"DataRegion,omitempty" xml:"DataRegion,omitempty"`
	// The Base64-encoded string of the icon image.
	//
	// example:
	//
	// Base64-encoded string of the icon image
	EncodedIcon *string `json:"EncodedIcon,omitempty" xml:"EncodedIcon,omitempty"`
	// The industry ID. Valid values:
	//
	// - 0: Social.
	//
	// - 1: Photo and Video.
	//
	// - 2: Productivity.
	//
	// - 3: Lifestyle.
	//
	// - 4: Food and Drink.
	//
	// - 5: Utilities.
	//
	// - 6: Entertainment.
	//
	// - 7: Games.
	//
	// - 8: Kids.
	//
	// - 9: Education.
	//
	// - 10: Newspapers and Magazines.
	//
	// - 11: Health and Fitness.
	//
	// - 12: Travel.
	//
	// - 13: Music.
	//
	// - 14: Sports.
	//
	// - 15: Business.
	//
	// - 16: News.
	//
	// - 17: Finance.
	//
	// - 18: Reference.
	//
	// - 19: Navigation.
	//
	// - 20: Medical.
	//
	// - 21: Books.
	//
	// - 22: Weather.
	//
	// - 23: Smart IoT.
	//
	// example:
	//
	// 1
	IndustryId *int32 `json:"IndustryId,omitempty" xml:"IndustryId,omitempty"`
	// The package name of the Android application.
	//
	// example:
	//
	// com.test.android
	PackageName *string `json:"PackageName,omitempty" xml:"PackageName,omitempty"`
	// The ID of the workspace to which the application belongs.
	//
	// example:
	//
	// 1234
	ProductId *int64 `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// Indicates whether the application is in a read-only state.
	//
	// > This field is used in specific scenarios and can be ignored if not needed.
	//
	// example:
	//
	// false
	Readonly *bool `json:"Readonly,omitempty" xml:"Readonly,omitempty"`
	// The status of the application. Valid values:
	//
	// - 0: Normal.
	//
	// - -1: Soft deleted.
	//
	// - -2: Permanently deleted.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The type of the application. Valid values:
	//
	// - 1: iOS.
	//
	// - 2: Android.
	//
	// - 8: Mobi web.
	//
	// - 9: Mobi mobile.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s QueryAppInfoResponseBodyAppInfo) String() string {
	return dara.Prettify(s)
}

func (s QueryAppInfoResponseBodyAppInfo) GoString() string {
	return s.String()
}

func (s *QueryAppInfoResponseBodyAppInfo) GetAppKey() *string {
	return s.AppKey
}

func (s *QueryAppInfoResponseBodyAppInfo) GetAppName() *string {
	return s.AppName
}

func (s *QueryAppInfoResponseBodyAppInfo) GetBundleId() *string {
	return s.BundleId
}

func (s *QueryAppInfoResponseBodyAppInfo) GetCertDevelopAvail() *bool {
	return s.CertDevelopAvail
}

func (s *QueryAppInfoResponseBodyAppInfo) GetCertDevelopExpiration() *string {
	return s.CertDevelopExpiration
}

func (s *QueryAppInfoResponseBodyAppInfo) GetCertProductAvail() *bool {
	return s.CertProductAvail
}

func (s *QueryAppInfoResponseBodyAppInfo) GetCertProductExpiration() *string {
	return s.CertProductExpiration
}

func (s *QueryAppInfoResponseBodyAppInfo) GetCreateTime() *string {
	return s.CreateTime
}

func (s *QueryAppInfoResponseBodyAppInfo) GetDataRegion() *string {
	return s.DataRegion
}

func (s *QueryAppInfoResponseBodyAppInfo) GetEncodedIcon() *string {
	return s.EncodedIcon
}

func (s *QueryAppInfoResponseBodyAppInfo) GetIndustryId() *int32 {
	return s.IndustryId
}

func (s *QueryAppInfoResponseBodyAppInfo) GetPackageName() *string {
	return s.PackageName
}

func (s *QueryAppInfoResponseBodyAppInfo) GetProductId() *int64 {
	return s.ProductId
}

func (s *QueryAppInfoResponseBodyAppInfo) GetReadonly() *bool {
	return s.Readonly
}

func (s *QueryAppInfoResponseBodyAppInfo) GetStatus() *int32 {
	return s.Status
}

func (s *QueryAppInfoResponseBodyAppInfo) GetType() *int32 {
	return s.Type
}

func (s *QueryAppInfoResponseBodyAppInfo) SetAppKey(v string) *QueryAppInfoResponseBodyAppInfo {
	s.AppKey = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetAppName(v string) *QueryAppInfoResponseBodyAppInfo {
	s.AppName = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetBundleId(v string) *QueryAppInfoResponseBodyAppInfo {
	s.BundleId = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetCertDevelopAvail(v bool) *QueryAppInfoResponseBodyAppInfo {
	s.CertDevelopAvail = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetCertDevelopExpiration(v string) *QueryAppInfoResponseBodyAppInfo {
	s.CertDevelopExpiration = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetCertProductAvail(v bool) *QueryAppInfoResponseBodyAppInfo {
	s.CertProductAvail = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetCertProductExpiration(v string) *QueryAppInfoResponseBodyAppInfo {
	s.CertProductExpiration = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetCreateTime(v string) *QueryAppInfoResponseBodyAppInfo {
	s.CreateTime = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetDataRegion(v string) *QueryAppInfoResponseBodyAppInfo {
	s.DataRegion = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetEncodedIcon(v string) *QueryAppInfoResponseBodyAppInfo {
	s.EncodedIcon = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetIndustryId(v int32) *QueryAppInfoResponseBodyAppInfo {
	s.IndustryId = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetPackageName(v string) *QueryAppInfoResponseBodyAppInfo {
	s.PackageName = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetProductId(v int64) *QueryAppInfoResponseBodyAppInfo {
	s.ProductId = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetReadonly(v bool) *QueryAppInfoResponseBodyAppInfo {
	s.Readonly = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetStatus(v int32) *QueryAppInfoResponseBodyAppInfo {
	s.Status = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) SetType(v int32) *QueryAppInfoResponseBodyAppInfo {
	s.Type = &v
	return s
}

func (s *QueryAppInfoResponseBodyAppInfo) Validate() error {
	return dara.Validate(s)
}
