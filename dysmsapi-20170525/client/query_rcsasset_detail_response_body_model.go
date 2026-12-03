// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSAssetDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryRCSAssetDetailResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryRCSAssetDetailResponseBody
	GetCode() *string
	SetData(v *QueryRCSAssetDetailResponseBodyData) *QueryRCSAssetDetailResponseBody
	GetData() *QueryRCSAssetDetailResponseBodyData
	SetMessage(v string) *QueryRCSAssetDetailResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryRCSAssetDetailResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryRCSAssetDetailResponseBody
	GetSuccess() *bool
}

type QueryRCSAssetDetailResponseBody struct {
	// The detailed information returned when access is denied.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code. OK indicates that the request was successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *QueryRCSAssetDetailResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A90E4451-FED7-49D2-87C8-00700A8C4D0D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// - **true**: The call was successful.
	//
	// - **false**: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryRCSAssetDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetDetailResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetDetailResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryRCSAssetDetailResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryRCSAssetDetailResponseBody) GetData() *QueryRCSAssetDetailResponseBodyData {
	return s.Data
}

func (s *QueryRCSAssetDetailResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryRCSAssetDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryRCSAssetDetailResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryRCSAssetDetailResponseBody) SetAccessDeniedDetail(v string) *QueryRCSAssetDetailResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBody) SetCode(v string) *QueryRCSAssetDetailResponseBody {
	s.Code = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBody) SetData(v *QueryRCSAssetDetailResponseBodyData) *QueryRCSAssetDetailResponseBody {
	s.Data = v
	return s
}

func (s *QueryRCSAssetDetailResponseBody) SetMessage(v string) *QueryRCSAssetDetailResponseBody {
	s.Message = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBody) SetRequestId(v string) *QueryRCSAssetDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBody) SetSuccess(v bool) *QueryRCSAssetDetailResponseBody {
	s.Success = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryRCSAssetDetailResponseBodyData struct {
	// The asset code.
	//
	// example:
	//
	// ASSET_1721932656000a1b2c3
	AssetCode *string `json:"AssetCode,omitempty" xml:"AssetCode,omitempty"`
	// The asset file size, in kB.
	//
	// example:
	//
	// 1024
	AssetFileSize *int64 `json:"AssetFileSize,omitempty" xml:"AssetFileSize,omitempty"`
	// The asset file type. Valid values:
	//
	// - **1**: Image.
	//
	// - **2**: Audio.
	//
	// - **3**: Video.
	//
	// example:
	//
	// 1
	AssetFileType *int64 `json:"AssetFileType,omitempty" xml:"AssetFileType,omitempty"`
	// The downloadable OSS URL of the asset file, which includes a signature and an expiration time.
	//
	// example:
	//
	// https://oss.example.com/asset.jpg
	AssetFileUrl *string `json:"AssetFileUrl,omitempty" xml:"AssetFileUrl,omitempty"`
	// The list of review statuses aggregated by carrier and product type.
	AuditStatusList []*QueryRCSAssetDetailResponseBodyDataAuditStatusList `json:"AuditStatusList,omitempty" xml:"AuditStatusList,omitempty" type:"Repeated"`
	// The expiration status. Valid values:
	//
	// - **0**: Not expired.
	//
	// - **1**: Expired.
	//
	// example:
	//
	// 0
	ExpireStatus *int64 `json:"ExpireStatus,omitempty" xml:"ExpireStatus,omitempty"`
	// The downloadable OSS URL of the thumbnail file, which includes a signature and an expiration time.
	//
	// example:
	//
	// https://oss.example.com/thumb.jpg
	ThumbnailFileUrl *string `json:"ThumbnailFileUrl,omitempty" xml:"ThumbnailFileUrl,omitempty"`
}

func (s QueryRCSAssetDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetDetailResponseBodyData) GetAssetCode() *string {
	return s.AssetCode
}

func (s *QueryRCSAssetDetailResponseBodyData) GetAssetFileSize() *int64 {
	return s.AssetFileSize
}

func (s *QueryRCSAssetDetailResponseBodyData) GetAssetFileType() *int64 {
	return s.AssetFileType
}

func (s *QueryRCSAssetDetailResponseBodyData) GetAssetFileUrl() *string {
	return s.AssetFileUrl
}

func (s *QueryRCSAssetDetailResponseBodyData) GetAuditStatusList() []*QueryRCSAssetDetailResponseBodyDataAuditStatusList {
	return s.AuditStatusList
}

func (s *QueryRCSAssetDetailResponseBodyData) GetExpireStatus() *int64 {
	return s.ExpireStatus
}

func (s *QueryRCSAssetDetailResponseBodyData) GetThumbnailFileUrl() *string {
	return s.ThumbnailFileUrl
}

func (s *QueryRCSAssetDetailResponseBodyData) SetAssetCode(v string) *QueryRCSAssetDetailResponseBodyData {
	s.AssetCode = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyData) SetAssetFileSize(v int64) *QueryRCSAssetDetailResponseBodyData {
	s.AssetFileSize = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyData) SetAssetFileType(v int64) *QueryRCSAssetDetailResponseBodyData {
	s.AssetFileType = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyData) SetAssetFileUrl(v string) *QueryRCSAssetDetailResponseBodyData {
	s.AssetFileUrl = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyData) SetAuditStatusList(v []*QueryRCSAssetDetailResponseBodyDataAuditStatusList) *QueryRCSAssetDetailResponseBodyData {
	s.AuditStatusList = v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyData) SetExpireStatus(v int64) *QueryRCSAssetDetailResponseBodyData {
	s.ExpireStatus = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyData) SetThumbnailFileUrl(v string) *QueryRCSAssetDetailResponseBodyData {
	s.ThumbnailFileUrl = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyData) Validate() error {
	if s.AuditStatusList != nil {
		for _, item := range s.AuditStatusList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryRCSAssetDetailResponseBodyDataAuditStatusList struct {
	// The review failure information. This parameter has a value only when auditStatus is 2.
	AuditFailInfo *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo `json:"AuditFailInfo,omitempty" xml:"AuditFailInfo,omitempty" type:"Struct"`
	// The aggregated review status. Valid values:
	//
	// - **0**: Under review.
	//
	// - **1**: Approved.
	//
	// - **2**: Rejected.
	//
	// example:
	//
	// 1
	AuditStatus *int64 `json:"AuditStatus,omitempty" xml:"AuditStatus,omitempty"`
	// The product type. Valid values:
	//
	// - **10**: 5G notification.
	//
	// - **11**: 5G marketing.
	//
	// example:
	//
	// 10
	BizProductType *int64 `json:"BizProductType,omitempty" xml:"BizProductType,omitempty"`
	// The carrier. Valid values:
	//
	// - **1**: China Mobile.
	//
	// - **2**: China Unicom.
	//
	// - **3**: China Telecom.
	//
	// example:
	//
	// 1
	Carrier *int64 `json:"Carrier,omitempty" xml:"Carrier,omitempty"`
}

func (s QueryRCSAssetDetailResponseBodyDataAuditStatusList) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetDetailResponseBodyDataAuditStatusList) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) GetAuditFailInfo() *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo {
	return s.AuditFailInfo
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) GetAuditStatus() *int64 {
	return s.AuditStatus
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) GetBizProductType() *int64 {
	return s.BizProductType
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) GetCarrier() *int64 {
	return s.Carrier
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) SetAuditFailInfo(v *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) *QueryRCSAssetDetailResponseBodyDataAuditStatusList {
	s.AuditFailInfo = v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) SetAuditStatus(v int64) *QueryRCSAssetDetailResponseBodyDataAuditStatusList {
	s.AuditStatus = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) SetBizProductType(v int64) *QueryRCSAssetDetailResponseBodyDataAuditStatusList {
	s.BizProductType = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) SetCarrier(v int64) *QueryRCSAssetDetailResponseBodyDataAuditStatusList {
	s.Carrier = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusList) Validate() error {
	if s.AuditFailInfo != nil {
		if err := s.AuditFailInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo struct {
	// The review failure reason for the asset file.
	//
	// example:
	//
	// Image resolution is too low
	AssetFileAuditFailReason *string `json:"AssetFileAuditFailReason,omitempty" xml:"AssetFileAuditFailReason,omitempty"`
	// The review failure reason for the thumbnail file.
	//
	// example:
	//
	// Thumbnail format is not supported
	ThumbnailFileAuditFailReason *string `json:"ThumbnailFileAuditFailReason,omitempty" xml:"ThumbnailFileAuditFailReason,omitempty"`
}

func (s QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) GetAssetFileAuditFailReason() *string {
	return s.AssetFileAuditFailReason
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) GetThumbnailFileAuditFailReason() *string {
	return s.ThumbnailFileAuditFailReason
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) SetAssetFileAuditFailReason(v string) *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo {
	s.AssetFileAuditFailReason = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) SetThumbnailFileAuditFailReason(v string) *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo {
	s.ThumbnailFileAuditFailReason = &v
	return s
}

func (s *QueryRCSAssetDetailResponseBodyDataAuditStatusListAuditFailInfo) Validate() error {
	return dara.Validate(s)
}
