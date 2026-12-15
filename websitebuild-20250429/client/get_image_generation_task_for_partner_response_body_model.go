// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageGenerationTaskForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *GetImageGenerationTaskForPartnerResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *GetImageGenerationTaskForPartnerResponseBody
	GetErrorArgs() []interface{}
	SetErrorCode(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetErrorMsg() *string
	SetModule(v *GetImageGenerationTaskForPartnerResponseBodyModule) *GetImageGenerationTaskForPartnerResponseBody
	GetModule() *GetImageGenerationTaskForPartnerResponseBodyModule
	SetRequestId(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *GetImageGenerationTaskForPartnerResponseBody
	GetRootErrorMsg() *string
	SetSuccess(v bool) *GetImageGenerationTaskForPartnerResponseBody
	GetSuccess() *bool
	SetSynchro(v bool) *GetImageGenerationTaskForPartnerResponseBody
	GetSynchro() *bool
}

type GetImageGenerationTaskForPartnerResponseBody struct {
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	AllowRetry         *bool   `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// example:
	//
	// msea-app-builder
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// example:
	//
	// ERROR-oo1
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string       `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	ErrorArgs      []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// example:
	//
	// PartnerImage.TaskNotFound
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// 生图任务不存在
	ErrorMsg *string                                             `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	Module   *GetImageGenerationTaskForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// example:
	//
	// 系统异常
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	Success      *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
	Synchro      *bool   `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s GetImageGenerationTaskForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetImageGenerationTaskForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetModule() *GetImageGenerationTaskForPartnerResponseBodyModule {
	return s.Module
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetImageGenerationTaskForPartnerResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetAccessDeniedDetail(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetAllowRetry(v bool) *GetImageGenerationTaskForPartnerResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetAppName(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.AppName = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetDynamicCode(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetDynamicMessage(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetErrorArgs(v []interface{}) *GetImageGenerationTaskForPartnerResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetErrorCode(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetErrorMsg(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetModule(v *GetImageGenerationTaskForPartnerResponseBodyModule) *GetImageGenerationTaskForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetRequestId(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetRootErrorCode(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetRootErrorMsg(v string) *GetImageGenerationTaskForPartnerResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetSuccess(v bool) *GetImageGenerationTaskForPartnerResponseBody {
	s.Success = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) SetSynchro(v bool) *GetImageGenerationTaskForPartnerResponseBody {
	s.Synchro = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetImageGenerationTaskForPartnerResponseBodyModule struct {
	// example:
	//
	// 1
	FailedCount *int32 `json:"FailedCount,omitempty" xml:"FailedCount,omitempty"`
	// example:
	//
	// 3
	GeneratedCount *int32 `json:"GeneratedCount,omitempty" xml:"GeneratedCount,omitempty"`
	// example:
	//
	// 0
	PendingCount *int32                                                       `json:"PendingCount,omitempty" xml:"PendingCount,omitempty"`
	Results      []*GetImageGenerationTaskForPartnerResponseBodyModuleResults `json:"Results,omitempty" xml:"Results,omitempty" type:"Repeated"`
	// example:
	//
	// PARTIALLY_SUCCEEDED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// 2
	SuccessCount *int32 `json:"SuccessCount,omitempty" xml:"SuccessCount,omitempty"`
	// example:
	//
	// 95495b96-6b2c-4ab6-a0a9-0f318d8c7dd7
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// example:
	//
	// 3
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetImageGenerationTaskForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s GetImageGenerationTaskForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetGeneratedCount() *int32 {
	return s.GeneratedCount
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetPendingCount() *int32 {
	return s.PendingCount
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetResults() []*GetImageGenerationTaskForPartnerResponseBodyModuleResults {
	return s.Results
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetStatus() *string {
	return s.Status
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetTaskId() *string {
	return s.TaskId
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetFailedCount(v int32) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.FailedCount = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetGeneratedCount(v int32) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.GeneratedCount = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetPendingCount(v int32) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.PendingCount = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetResults(v []*GetImageGenerationTaskForPartnerResponseBodyModuleResults) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.Results = v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetStatus(v string) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.Status = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetSuccessCount(v int32) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.SuccessCount = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetTaskId(v string) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.TaskId = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) SetTotalCount(v int32) *GetImageGenerationTaskForPartnerResponseBodyModule {
	s.TotalCount = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModule) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetImageGenerationTaskForPartnerResponseBodyModuleResults struct {
	// example:
	//
	// https://image.example.com/partner/95495b96-6b2c-4ab6-a0a9-0f318d8c7dd7.png
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// example:
	//
	// 2
	Index *int32 `json:"Index,omitempty" xml:"Index,omitempty"`
}

func (s GetImageGenerationTaskForPartnerResponseBodyModuleResults) String() string {
	return dara.Prettify(s)
}

func (s GetImageGenerationTaskForPartnerResponseBodyModuleResults) GoString() string {
	return s.String()
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModuleResults) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModuleResults) GetIndex() *int32 {
	return s.Index
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModuleResults) SetImageUrl(v string) *GetImageGenerationTaskForPartnerResponseBodyModuleResults {
	s.ImageUrl = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModuleResults) SetIndex(v int32) *GetImageGenerationTaskForPartnerResponseBodyModuleResults {
	s.Index = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponseBodyModuleResults) Validate() error {
	return dara.Validate(s)
}
