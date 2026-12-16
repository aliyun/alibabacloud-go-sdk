// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitImageGenerationTaskForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *SubmitImageGenerationTaskForPartnerResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *SubmitImageGenerationTaskForPartnerResponseBody
	GetErrorArgs() []interface{}
	SetErrorCode(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetErrorMsg() *string
	SetModule(v *SubmitImageGenerationTaskForPartnerResponseBodyModule) *SubmitImageGenerationTaskForPartnerResponseBody
	GetModule() *SubmitImageGenerationTaskForPartnerResponseBodyModule
	SetRequestId(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *SubmitImageGenerationTaskForPartnerResponseBody
	GetRootErrorMsg() *string
	SetSuccess(v bool) *SubmitImageGenerationTaskForPartnerResponseBody
	GetSuccess() *bool
	SetSynchro(v bool) *SubmitImageGenerationTaskForPartnerResponseBody
	GetSynchro() *bool
}

type SubmitImageGenerationTaskForPartnerResponseBody struct {
	// The detailed cause of access denial. This parameter is returned only in scenarios such as RAM authentication failures.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Indicates whether the caller is allowed to retry the current request.
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The name of the application that generated the error code.
	//
	// example:
	//
	// msea-app-builder
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code returned by the platform to supplement the specific error.
	//
	// example:
	//
	// ERROR-oo1
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message used to replace parameter placeholders in the error message.
	//
	// example:
	//
	// SYSTEM_ERROR
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The list of error parameters returned to describe the parameters involved in the error.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The error code returned when the request fails. This parameter is empty when the request is successful.
	//
	// example:
	//
	// PartnerImage.InvalidRequest
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the request fails. This parameter is empty when the request is successful.
	//
	// example:
	//
	// Invalid image generation parameters. Metering requires a specified site and a maximum of 10 images per batch
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The business response data, which includes the ID, status, and total number of accepted images of the accepted task.
	Module *SubmitImageGenerationTaskForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the request, which is used to locate and troubleshoot call issues.
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The root cause error code used to troubleshoot downstream or internal service exceptions.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The root cause error message used to troubleshoot downstream or internal service exceptions.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// Indicates whether the submission request is successful. A success only indicates that the task is persistently accepted, not that the image generation is complete.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The synchronous processing identifier compatible with the legacy result structure. It does not indicate that the image generation task is synchronously completed.
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s SubmitImageGenerationTaskForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitImageGenerationTaskForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetModule() *SubmitImageGenerationTaskForPartnerResponseBodyModule {
	return s.Module
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetAccessDeniedDetail(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetAllowRetry(v bool) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetAppName(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.AppName = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetDynamicCode(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetDynamicMessage(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetErrorArgs(v []interface{}) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetErrorCode(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetErrorMsg(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetModule(v *SubmitImageGenerationTaskForPartnerResponseBodyModule) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetRequestId(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetRootErrorCode(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetRootErrorMsg(v string) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetSuccess(v bool) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) SetSynchro(v bool) *SubmitImageGenerationTaskForPartnerResponseBody {
	s.Synchro = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitImageGenerationTaskForPartnerResponseBodyModule struct {
	// The status is PENDING for initial acceptance. Idempotent replay returns the current execution status of the original task. For images and partial failures, refer to the snapshot from the query API.
	//
	// example:
	//
	// PENDING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The UUID of the persisted task. Idempotent replay uses the original ID for querying.
	//
	// example:
	//
	// 95495b96-6b2c-4ab6-a0a9-0f318d8c7dd7
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The original total number of accepted images, ranging from 1 to 10. This number does not decrease due to generation failures.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s SubmitImageGenerationTaskForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s SubmitImageGenerationTaskForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *SubmitImageGenerationTaskForPartnerResponseBodyModule) GetStatus() *string {
	return s.Status
}

func (s *SubmitImageGenerationTaskForPartnerResponseBodyModule) GetTaskId() *string {
	return s.TaskId
}

func (s *SubmitImageGenerationTaskForPartnerResponseBodyModule) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *SubmitImageGenerationTaskForPartnerResponseBodyModule) SetStatus(v string) *SubmitImageGenerationTaskForPartnerResponseBodyModule {
	s.Status = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBodyModule) SetTaskId(v string) *SubmitImageGenerationTaskForPartnerResponseBodyModule {
	s.TaskId = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBodyModule) SetTotalCount(v int32) *SubmitImageGenerationTaskForPartnerResponseBodyModule {
	s.TotalCount = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
