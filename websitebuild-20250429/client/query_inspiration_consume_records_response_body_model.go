// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryInspirationConsumeRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryInspirationConsumeRecordsResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *QueryInspirationConsumeRecordsResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *QueryInspirationConsumeRecordsResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *QueryInspirationConsumeRecordsResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *QueryInspirationConsumeRecordsResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *QueryInspirationConsumeRecordsResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *QueryInspirationConsumeRecordsResponseBodyModule) *QueryInspirationConsumeRecordsResponseBody
	GetModule() *QueryInspirationConsumeRecordsResponseBodyModule
	SetRequestId(v string) *QueryInspirationConsumeRecordsResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *QueryInspirationConsumeRecordsResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *QueryInspirationConsumeRecordsResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *QueryInspirationConsumeRecordsResponseBody
	GetSynchro() *bool
}

type QueryInspirationConsumeRecordsResponseBody struct {
	// The detailed reason why access is denied.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Specifies whether retries are allowed.
	//
	// example:
	//
	// False
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The name of the application to query.
	//
	// example:
	//
	// ish-intelligence-store-platform-admin-web
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code.
	//
	// example:
	//
	// ERROR-oo1
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic message. This field is not in use and can be ignored.
	//
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The returned error parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// Indicates whether the deletion was successful.
	Module *QueryInspirationConsumeRecordsResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The error code.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The exception message.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// Specifies whether the request is processed synchronously.
	//
	// example:
	//
	// True
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s QueryInspirationConsumeRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryInspirationConsumeRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetModule() *QueryInspirationConsumeRecordsResponseBodyModule {
	return s.Module
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *QueryInspirationConsumeRecordsResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetAccessDeniedDetail(v string) *QueryInspirationConsumeRecordsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetAllowRetry(v bool) *QueryInspirationConsumeRecordsResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetAppName(v string) *QueryInspirationConsumeRecordsResponseBody {
	s.AppName = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetDynamicCode(v string) *QueryInspirationConsumeRecordsResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetDynamicMessage(v string) *QueryInspirationConsumeRecordsResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetErrorArgs(v []interface{}) *QueryInspirationConsumeRecordsResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetModule(v *QueryInspirationConsumeRecordsResponseBodyModule) *QueryInspirationConsumeRecordsResponseBody {
	s.Module = v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetRequestId(v string) *QueryInspirationConsumeRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetRootErrorCode(v string) *QueryInspirationConsumeRecordsResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetRootErrorMsg(v string) *QueryInspirationConsumeRecordsResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) SetSynchro(v bool) *QueryInspirationConsumeRecordsResponseBody {
	s.Synchro = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryInspirationConsumeRecordsResponseBodyModule struct {
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPageNum *int32 `json:"CurrentPageNum,omitempty" xml:"CurrentPageNum,omitempty"`
	// The request result.
	Data []*QueryInspirationConsumeRecordsResponseBodyModuleData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The ID of the next feature.
	Next *QueryInspirationConsumeRecordsResponseBodyModuleNext `json:"Next,omitempty" xml:"Next,omitempty" type:"Struct"`
	// Indicates whether a next page exists.
	//
	// example:
	//
	// False
	NextPage *bool `json:"NextPage,omitempty" xml:"NextPage,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Indicates whether a previous page exists.
	//
	// example:
	//
	// False
	PrePage *bool `json:"PrePage,omitempty" xml:"PrePage,omitempty"`
	// In addition to the pagination limit, the server processes a maximum of the latest 1,000 records for the current query. If the number of results exceeds 1,000, **ResultLimit*	- is **true**. In this case, narrow the time range and search again. Otherwise, **ResultLimit*	- is **false**.
	ResultLimit *bool `json:"ResultLimit,omitempty" xml:"ResultLimit,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalItemNum *int32 `json:"TotalItemNum,omitempty" xml:"TotalItemNum,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 1
	TotalPageNum *int32 `json:"TotalPageNum,omitempty" xml:"TotalPageNum,omitempty"`
}

func (s QueryInspirationConsumeRecordsResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s QueryInspirationConsumeRecordsResponseBodyModule) GoString() string {
	return s.String()
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetCurrentPageNum() *int32 {
	return s.CurrentPageNum
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetData() []*QueryInspirationConsumeRecordsResponseBodyModuleData {
	return s.Data
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetNext() *QueryInspirationConsumeRecordsResponseBodyModuleNext {
	return s.Next
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetNextPage() *bool {
	return s.NextPage
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetPrePage() *bool {
	return s.PrePage
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetResultLimit() *bool {
	return s.ResultLimit
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetTotalItemNum() *int32 {
	return s.TotalItemNum
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) GetTotalPageNum() *int32 {
	return s.TotalPageNum
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetCurrentPageNum(v int32) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.CurrentPageNum = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetData(v []*QueryInspirationConsumeRecordsResponseBodyModuleData) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.Data = v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetNext(v *QueryInspirationConsumeRecordsResponseBodyModuleNext) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.Next = v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetNextPage(v bool) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.NextPage = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetPageSize(v int32) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.PageSize = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetPrePage(v bool) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.PrePage = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetResultLimit(v bool) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.ResultLimit = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetTotalItemNum(v int32) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.TotalItemNum = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) SetTotalPageNum(v int32) *QueryInspirationConsumeRecordsResponseBodyModule {
	s.TotalPageNum = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModule) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Next != nil {
		if err := s.Next.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryInspirationConsumeRecordsResponseBodyModuleData struct {
	// The amount of consumed inspiration credits.
	//
	// example:
	//
	// 120
	Amount *int64 `json:"Amount,omitempty" xml:"Amount,omitempty"`
	// The exact amount of consumed inspiration credits. The value is a string that supports decimal display.
	//
	// example:
	//
	// 120
	AmountStr *string `json:"AmountStr,omitempty" xml:"AmountStr,omitempty"`
	// The attribution type. A value of SITE indicates a site, ACCOUNT indicates public consumption of the account, and UNRESOLVED indicates to be verified. This parameter may be empty for legacy records.
	//
	// example:
	//
	// SITE
	AttributionType *string `json:"AttributionType,omitempty" xml:"AttributionType,omitempty"`
	// The consumption time. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2026-06-01 12:00:00
	ConsumeTime *string `json:"ConsumeTime,omitempty" xml:"ConsumeTime,omitempty"`
	// The consumption type.
	//
	// example:
	//
	// 1 conversation turn
	ConsumeType *string `json:"ConsumeType,omitempty" xml:"ConsumeType,omitempty"`
	// The extended information in JSON string format.
	//
	// example:
	//
	// {\"MD5\":\"296f6c01e7fea2697ffe1cf41082b774\",\"driver\":\"vhd\",\"flag\":\"12845825\",\"imds_support\":\"v1\",\"io_optimized\":true,\"nvme_supported\":true,\"uefi_preferred\":false}
	MetaData *string `json:"MetaData,omitempty" xml:"MetaData,omitempty"`
	// The unique identifier of the consumption record.
	//
	// example:
	//
	// RECORD_1
	RecordKey *string `json:"RecordKey,omitempty" xml:"RecordKey,omitempty"`
	// The name of the consumption scenario, such as AI application development, AI creative image generation, AI video creation, and AI content creation.
	//
	// example:
	//
	// Home improvement
	SceneName *string `json:"SceneName,omitempty" xml:"SceneName,omitempty"`
	// The verified site instance ID. This parameter is returned only for site consumption.
	//
	// example:
	//
	// WS202612180000000001
	SiteId *string `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// The metering event ID under the same primary payment account. This parameter may be empty for legacy records.
	//
	// example:
	//
	// iv1:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
	SourceEventId *string `json:"SourceEventId,omitempty" xml:"SourceEventId,omitempty"`
}

func (s QueryInspirationConsumeRecordsResponseBodyModuleData) String() string {
	return dara.Prettify(s)
}

func (s QueryInspirationConsumeRecordsResponseBodyModuleData) GoString() string {
	return s.String()
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetAmount() *int64 {
	return s.Amount
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetAmountStr() *string {
	return s.AmountStr
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetAttributionType() *string {
	return s.AttributionType
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetConsumeTime() *string {
	return s.ConsumeTime
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetConsumeType() *string {
	return s.ConsumeType
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetMetaData() *string {
	return s.MetaData
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetRecordKey() *string {
	return s.RecordKey
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetSceneName() *string {
	return s.SceneName
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetSiteId() *string {
	return s.SiteId
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) GetSourceEventId() *string {
	return s.SourceEventId
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetAmount(v int64) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.Amount = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetAmountStr(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.AmountStr = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetAttributionType(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.AttributionType = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetConsumeTime(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.ConsumeTime = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetConsumeType(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.ConsumeType = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetMetaData(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.MetaData = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetRecordKey(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.RecordKey = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetSceneName(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.SceneName = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetSiteId(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.SiteId = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) SetSourceEventId(v string) *QueryInspirationConsumeRecordsResponseBodyModuleData {
	s.SourceEventId = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleData) Validate() error {
	return dara.Validate(s)
}

type QueryInspirationConsumeRecordsResponseBodyModuleNext struct {
	// The amount of consumed inspiration credits.
	//
	// example:
	//
	// 2
	Amount *int64 `json:"Amount,omitempty" xml:"Amount,omitempty"`
	// The exact amount of consumed inspiration credits. The value is a string that supports decimal display.
	//
	// example:
	//
	// 120
	AmountStr *string `json:"AmountStr,omitempty" xml:"AmountStr,omitempty"`
	// The consumption time. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2026-06-01 12:00:00
	ConsumeTime *string `json:"ConsumeTime,omitempty" xml:"ConsumeTime,omitempty"`
	// The consumption type.
	//
	// example:
	//
	// 1 conversation turn
	ConsumeType *string `json:"ConsumeType,omitempty" xml:"ConsumeType,omitempty"`
	// The extended information in JSON string format.
	//
	// example:
	//
	// {\"MD5\":\"1042e65a2b7cdd3059b6a873ee1a3260\",\"driver\":\"vhd\",\"flag\":\"12845825\",\"imds_support\":\"v1\",\"io_optimized\":true,\"nvme_supported\":true,\"uefi_preferred\":false}
	MetaData *string `json:"MetaData,omitempty" xml:"MetaData,omitempty"`
	// The name of the consumption scenario, such as AI application development, AI creative image generation, AI video creation, and AI content creation.
	//
	// example:
	//
	// Home improvement
	SceneName *string `json:"SceneName,omitempty" xml:"SceneName,omitempty"`
}

func (s QueryInspirationConsumeRecordsResponseBodyModuleNext) String() string {
	return dara.Prettify(s)
}

func (s QueryInspirationConsumeRecordsResponseBodyModuleNext) GoString() string {
	return s.String()
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) GetAmount() *int64 {
	return s.Amount
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) GetAmountStr() *string {
	return s.AmountStr
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) GetConsumeTime() *string {
	return s.ConsumeTime
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) GetConsumeType() *string {
	return s.ConsumeType
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) GetMetaData() *string {
	return s.MetaData
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) GetSceneName() *string {
	return s.SceneName
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) SetAmount(v int64) *QueryInspirationConsumeRecordsResponseBodyModuleNext {
	s.Amount = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) SetAmountStr(v string) *QueryInspirationConsumeRecordsResponseBodyModuleNext {
	s.AmountStr = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) SetConsumeTime(v string) *QueryInspirationConsumeRecordsResponseBodyModuleNext {
	s.ConsumeTime = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) SetConsumeType(v string) *QueryInspirationConsumeRecordsResponseBodyModuleNext {
	s.ConsumeType = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) SetMetaData(v string) *QueryInspirationConsumeRecordsResponseBodyModuleNext {
	s.MetaData = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) SetSceneName(v string) *QueryInspirationConsumeRecordsResponseBodyModuleNext {
	s.SceneName = &v
	return s
}

func (s *QueryInspirationConsumeRecordsResponseBodyModuleNext) Validate() error {
	return dara.Validate(s)
}
