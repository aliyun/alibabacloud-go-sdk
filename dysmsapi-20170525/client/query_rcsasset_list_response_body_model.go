// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSAssetListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryRCSAssetListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryRCSAssetListResponseBody
	GetCode() *string
	SetData(v *QueryRCSAssetListResponseBodyData) *QueryRCSAssetListResponseBody
	GetData() *QueryRCSAssetListResponseBodyData
	SetMessage(v string) *QueryRCSAssetListResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryRCSAssetListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryRCSAssetListResponseBody
	GetSuccess() *bool
}

type QueryRCSAssetListResponseBody struct {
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
	// The paginated response data.
	Data *QueryRCSAssetListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s QueryRCSAssetListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetListResponseBody) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryRCSAssetListResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryRCSAssetListResponseBody) GetData() *QueryRCSAssetListResponseBodyData {
	return s.Data
}

func (s *QueryRCSAssetListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryRCSAssetListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryRCSAssetListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryRCSAssetListResponseBody) SetAccessDeniedDetail(v string) *QueryRCSAssetListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryRCSAssetListResponseBody) SetCode(v string) *QueryRCSAssetListResponseBody {
	s.Code = &v
	return s
}

func (s *QueryRCSAssetListResponseBody) SetData(v *QueryRCSAssetListResponseBodyData) *QueryRCSAssetListResponseBody {
	s.Data = v
	return s
}

func (s *QueryRCSAssetListResponseBody) SetMessage(v string) *QueryRCSAssetListResponseBody {
	s.Message = &v
	return s
}

func (s *QueryRCSAssetListResponseBody) SetRequestId(v string) *QueryRCSAssetListResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryRCSAssetListResponseBody) SetSuccess(v bool) *QueryRCSAssetListResponseBody {
	s.Success = &v
	return s
}

func (s *QueryRCSAssetListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryRCSAssetListResponseBodyData struct {
	// The list of assets.
	List []*QueryRCSAssetListResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNo *int64 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of assets.
	//
	// example:
	//
	// 100
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s QueryRCSAssetListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetListResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetListResponseBodyData) GetList() []*QueryRCSAssetListResponseBodyDataList {
	return s.List
}

func (s *QueryRCSAssetListResponseBodyData) GetPageNo() *int64 {
	return s.PageNo
}

func (s *QueryRCSAssetListResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryRCSAssetListResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *QueryRCSAssetListResponseBodyData) SetList(v []*QueryRCSAssetListResponseBodyDataList) *QueryRCSAssetListResponseBodyData {
	s.List = v
	return s
}

func (s *QueryRCSAssetListResponseBodyData) SetPageNo(v int64) *QueryRCSAssetListResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyData) SetPageSize(v int64) *QueryRCSAssetListResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyData) SetTotal(v int64) *QueryRCSAssetListResponseBodyData {
	s.Total = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyData) Validate() error {
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryRCSAssetListResponseBodyDataList struct {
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
	// - **1**: image.
	//
	// - **2**: audio.
	//
	// - **3**: video.
	//
	// example:
	//
	// 1
	AssetFileType *int64 `json:"AssetFileType,omitempty" xml:"AssetFileType,omitempty"`
	// The downloadable OSS URL of the asset file, which contains a signature and an expiration time.
	//
	// example:
	//
	// https://oss.example.com/asset.jpg
	AssetFileUrl *string `json:"AssetFileUrl,omitempty" xml:"AssetFileUrl,omitempty"`
	// The list of review statuses aggregated by carrier and product type.
	AuditStatusList []*QueryRCSAssetListResponseBodyDataListAuditStatusList `json:"AuditStatusList,omitempty" xml:"AuditStatusList,omitempty" type:"Repeated"`
	// The expiration status. Valid values:
	//
	// - **0**: not expired.
	//
	// - **1**: expired.
	//
	// example:
	//
	// 0
	ExpireStatus *int64 `json:"ExpireStatus,omitempty" xml:"ExpireStatus,omitempty"`
	// The number of days since the asset was last used.
	//
	// example:
	//
	// 30
	LastUsedDays *string `json:"LastUsedDays,omitempty" xml:"LastUsedDays,omitempty"`
	// The signature name.
	//
	// example:
	//
	// Chinese_Signature
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The downloadable OSS URL of the thumbnail file, which contains a signature and an expiration time.
	//
	// example:
	//
	// https://oss.example.com/thumb.jpg
	ThumbnailFileUrl *string `json:"ThumbnailFileUrl,omitempty" xml:"ThumbnailFileUrl,omitempty"`
}

func (s QueryRCSAssetListResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetListResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetListResponseBodyDataList) GetAssetCode() *string {
	return s.AssetCode
}

func (s *QueryRCSAssetListResponseBodyDataList) GetAssetFileSize() *int64 {
	return s.AssetFileSize
}

func (s *QueryRCSAssetListResponseBodyDataList) GetAssetFileType() *int64 {
	return s.AssetFileType
}

func (s *QueryRCSAssetListResponseBodyDataList) GetAssetFileUrl() *string {
	return s.AssetFileUrl
}

func (s *QueryRCSAssetListResponseBodyDataList) GetAuditStatusList() []*QueryRCSAssetListResponseBodyDataListAuditStatusList {
	return s.AuditStatusList
}

func (s *QueryRCSAssetListResponseBodyDataList) GetExpireStatus() *int64 {
	return s.ExpireStatus
}

func (s *QueryRCSAssetListResponseBodyDataList) GetLastUsedDays() *string {
	return s.LastUsedDays
}

func (s *QueryRCSAssetListResponseBodyDataList) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSAssetListResponseBodyDataList) GetThumbnailFileUrl() *string {
	return s.ThumbnailFileUrl
}

func (s *QueryRCSAssetListResponseBodyDataList) SetAssetCode(v string) *QueryRCSAssetListResponseBodyDataList {
	s.AssetCode = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetAssetFileSize(v int64) *QueryRCSAssetListResponseBodyDataList {
	s.AssetFileSize = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetAssetFileType(v int64) *QueryRCSAssetListResponseBodyDataList {
	s.AssetFileType = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetAssetFileUrl(v string) *QueryRCSAssetListResponseBodyDataList {
	s.AssetFileUrl = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetAuditStatusList(v []*QueryRCSAssetListResponseBodyDataListAuditStatusList) *QueryRCSAssetListResponseBodyDataList {
	s.AuditStatusList = v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetExpireStatus(v int64) *QueryRCSAssetListResponseBodyDataList {
	s.ExpireStatus = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetLastUsedDays(v string) *QueryRCSAssetListResponseBodyDataList {
	s.LastUsedDays = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetSignName(v string) *QueryRCSAssetListResponseBodyDataList {
	s.SignName = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) SetThumbnailFileUrl(v string) *QueryRCSAssetListResponseBodyDataList {
	s.ThumbnailFileUrl = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataList) Validate() error {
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

type QueryRCSAssetListResponseBodyDataListAuditStatusList struct {
	// The review failure information. This parameter has a value only when auditStatus is 2.
	AuditFailInfo *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo `json:"AuditFailInfo,omitempty" xml:"AuditFailInfo,omitempty" type:"Struct"`
	// The aggregated review status. Valid values:
	//
	// - **0**: under review.
	//
	// - **1**: approved.
	//
	// - **2**: rejected.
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

func (s QueryRCSAssetListResponseBodyDataListAuditStatusList) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetListResponseBodyDataListAuditStatusList) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) GetAuditFailInfo() *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo {
	return s.AuditFailInfo
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) GetAuditStatus() *int64 {
	return s.AuditStatus
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) GetBizProductType() *int64 {
	return s.BizProductType
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) GetCarrier() *int64 {
	return s.Carrier
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) SetAuditFailInfo(v *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) *QueryRCSAssetListResponseBodyDataListAuditStatusList {
	s.AuditFailInfo = v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) SetAuditStatus(v int64) *QueryRCSAssetListResponseBodyDataListAuditStatusList {
	s.AuditStatus = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) SetBizProductType(v int64) *QueryRCSAssetListResponseBodyDataListAuditStatusList {
	s.BizProductType = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) SetCarrier(v int64) *QueryRCSAssetListResponseBodyDataListAuditStatusList {
	s.Carrier = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusList) Validate() error {
	if s.AuditFailInfo != nil {
		if err := s.AuditFailInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo struct {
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

func (s QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) GetAssetFileAuditFailReason() *string {
	return s.AssetFileAuditFailReason
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) GetThumbnailFileAuditFailReason() *string {
	return s.ThumbnailFileAuditFailReason
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) SetAssetFileAuditFailReason(v string) *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo {
	s.AssetFileAuditFailReason = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) SetThumbnailFileAuditFailReason(v string) *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo {
	s.ThumbnailFileAuditFailReason = &v
	return s
}

func (s *QueryRCSAssetListResponseBodyDataListAuditStatusListAuditFailInfo) Validate() error {
	return dara.Validate(s)
}
