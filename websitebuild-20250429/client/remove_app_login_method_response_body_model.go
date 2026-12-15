// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveAppLoginMethodResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *RemoveAppLoginMethodResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *RemoveAppLoginMethodResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *RemoveAppLoginMethodResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *RemoveAppLoginMethodResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *RemoveAppLoginMethodResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *RemoveAppLoginMethodResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *RemoveAppLoginMethodResponseBodyModule) *RemoveAppLoginMethodResponseBody
	GetModule() *RemoveAppLoginMethodResponseBodyModule
	SetRequestId(v string) *RemoveAppLoginMethodResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *RemoveAppLoginMethodResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *RemoveAppLoginMethodResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *RemoveAppLoginMethodResponseBody
	GetSynchro() *bool
}

type RemoveAppLoginMethodResponseBody struct {
	// The details of the access denial returned by the gateway, typically a JSON string. This parameter is used only when authentication fails and the gateway provides details.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Indicates whether retries are allowed for error responses. If true is returned, you can determine whether to retry based on the error message.
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The application name returned in the response, which is used to locate the service that generated the response.
	//
	// example:
	//
	// msea-app-builder
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code returned in the response, which is used to supplement error diagnostics.
	//
	// example:
	//
	// INVALID_ARGUMENT
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message returned in the response, which is used to supplement the error context.
	//
	// example:
	//
	// The BizId parameter is invalid
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The list of parameters for the error message. This parameter is returned only when the error response contains parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The logon method removal result, which includes the ID of the operated logon method and the removal status.
	Module *RemoveAppLoginMethodResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the API request, which is used to correlate request logs and troubleshoot issues.
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The root cause error code returned in the response for troubleshooting.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The root cause error message returned in the response for troubleshooting.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The synchronous execution flag in the common response. For the business processing result, see Module.
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s RemoveAppLoginMethodResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveAppLoginMethodResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveAppLoginMethodResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *RemoveAppLoginMethodResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *RemoveAppLoginMethodResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *RemoveAppLoginMethodResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *RemoveAppLoginMethodResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *RemoveAppLoginMethodResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *RemoveAppLoginMethodResponseBody) GetModule() *RemoveAppLoginMethodResponseBodyModule {
	return s.Module
}

func (s *RemoveAppLoginMethodResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveAppLoginMethodResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *RemoveAppLoginMethodResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *RemoveAppLoginMethodResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *RemoveAppLoginMethodResponseBody) SetAccessDeniedDetail(v string) *RemoveAppLoginMethodResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetAllowRetry(v bool) *RemoveAppLoginMethodResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetAppName(v string) *RemoveAppLoginMethodResponseBody {
	s.AppName = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetDynamicCode(v string) *RemoveAppLoginMethodResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetDynamicMessage(v string) *RemoveAppLoginMethodResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetErrorArgs(v []interface{}) *RemoveAppLoginMethodResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetModule(v *RemoveAppLoginMethodResponseBodyModule) *RemoveAppLoginMethodResponseBody {
	s.Module = v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetRequestId(v string) *RemoveAppLoginMethodResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetRootErrorCode(v string) *RemoveAppLoginMethodResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetRootErrorMsg(v string) *RemoveAppLoginMethodResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) SetSynchro(v bool) *RemoveAppLoginMethodResponseBody {
	s.Synchro = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RemoveAppLoginMethodResponseBodyModule struct {
	// The ID of the logon method in lowercase UUID format. You can obtain the ID from the registration result or the list.
	//
	// example:
	//
	// 45d2f3e5-e67c-4fa9-81b4-b475cb9e843e
	LoginMethodId *string `json:"LoginMethodId,omitempty" xml:"LoginMethodId,omitempty"`
	// Indicates whether a valid record was removed. A value of true indicates that a valid record was removed. A value of false indicates that the instance does not have the valid record. If you retry the same request, the original receipt is returned.
	Removed *bool `json:"Removed,omitempty" xml:"Removed,omitempty"`
}

func (s RemoveAppLoginMethodResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s RemoveAppLoginMethodResponseBodyModule) GoString() string {
	return s.String()
}

func (s *RemoveAppLoginMethodResponseBodyModule) GetLoginMethodId() *string {
	return s.LoginMethodId
}

func (s *RemoveAppLoginMethodResponseBodyModule) GetRemoved() *bool {
	return s.Removed
}

func (s *RemoveAppLoginMethodResponseBodyModule) SetLoginMethodId(v string) *RemoveAppLoginMethodResponseBodyModule {
	s.LoginMethodId = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBodyModule) SetRemoved(v bool) *RemoveAppLoginMethodResponseBodyModule {
	s.Removed = &v
	return s
}

func (s *RemoveAppLoginMethodResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
