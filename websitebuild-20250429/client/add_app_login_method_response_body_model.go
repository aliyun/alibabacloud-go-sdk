// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddAppLoginMethodResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *AddAppLoginMethodResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *AddAppLoginMethodResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *AddAppLoginMethodResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *AddAppLoginMethodResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *AddAppLoginMethodResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *AddAppLoginMethodResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *AddAppLoginMethodResponseBodyModule) *AddAppLoginMethodResponseBody
	GetModule() *AddAppLoginMethodResponseBodyModule
	SetRequestId(v string) *AddAppLoginMethodResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *AddAppLoginMethodResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *AddAppLoginMethodResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *AddAppLoginMethodResponseBody
	GetSynchro() *bool
}

type AddAppLoginMethodResponseBody struct {
	// The access denial details returned by the gateway, which is typically a JSON string. This is used only when authentication fails and the gateway provides details.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Specifies whether retries are allowed for error responses. If true is returned, you can determine whether to retry based on the error message.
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
	// The list of parameters for the error message. This is returned only when the error response contains parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The registered login method, which includes the login method ID, type, masked login identifier, and registration time.
	Module *AddAppLoginMethodResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the API request, which is used to associate request logs and troubleshoot issues.
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The root cause error code returned in the response for issue troubleshooting.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The root cause error description returned in the response for issue troubleshooting.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The synchronous execution flag in the common response. For the business processing result, see Module.
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s AddAppLoginMethodResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddAppLoginMethodResponseBody) GoString() string {
	return s.String()
}

func (s *AddAppLoginMethodResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *AddAppLoginMethodResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *AddAppLoginMethodResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *AddAppLoginMethodResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *AddAppLoginMethodResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *AddAppLoginMethodResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *AddAppLoginMethodResponseBody) GetModule() *AddAppLoginMethodResponseBodyModule {
	return s.Module
}

func (s *AddAppLoginMethodResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddAppLoginMethodResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *AddAppLoginMethodResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *AddAppLoginMethodResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *AddAppLoginMethodResponseBody) SetAccessDeniedDetail(v string) *AddAppLoginMethodResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetAllowRetry(v bool) *AddAppLoginMethodResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetAppName(v string) *AddAppLoginMethodResponseBody {
	s.AppName = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetDynamicCode(v string) *AddAppLoginMethodResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetDynamicMessage(v string) *AddAppLoginMethodResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetErrorArgs(v []interface{}) *AddAppLoginMethodResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetModule(v *AddAppLoginMethodResponseBodyModule) *AddAppLoginMethodResponseBody {
	s.Module = v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetRequestId(v string) *AddAppLoginMethodResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetRootErrorCode(v string) *AddAppLoginMethodResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetRootErrorMsg(v string) *AddAppLoginMethodResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) SetSynchro(v bool) *AddAppLoginMethodResponseBody {
	s.Synchro = &v
	return s
}

func (s *AddAppLoginMethodResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddAppLoginMethodResponseBodyModule struct {
	// The time when the login method was added, in ISO 8601 format.
	//
	// example:
	//
	// 2026-12-06T08:40:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The application login method ID.
	//
	// example:
	//
	// 45d2f3e5-e67c-4fa9-81b4-b475cb9e843e
	LoginMethodId *string `json:"LoginMethodId,omitempty" xml:"LoginMethodId,omitempty"`
	// The masked login identifier. For mobile phone numbers, only the first three and last four digits are displayed.
	//
	// example:
	//
	// 138****0000
	MaskedIdentifier *string `json:"MaskedIdentifier,omitempty" xml:"MaskedIdentifier,omitempty"`
	// The login method type. The initial version supports PHONE_OTP.
	//
	// example:
	//
	// PHONE_OTP
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AddAppLoginMethodResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s AddAppLoginMethodResponseBodyModule) GoString() string {
	return s.String()
}

func (s *AddAppLoginMethodResponseBodyModule) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *AddAppLoginMethodResponseBodyModule) GetLoginMethodId() *string {
	return s.LoginMethodId
}

func (s *AddAppLoginMethodResponseBodyModule) GetMaskedIdentifier() *string {
	return s.MaskedIdentifier
}

func (s *AddAppLoginMethodResponseBodyModule) GetType() *string {
	return s.Type
}

func (s *AddAppLoginMethodResponseBodyModule) SetCreatedAt(v string) *AddAppLoginMethodResponseBodyModule {
	s.CreatedAt = &v
	return s
}

func (s *AddAppLoginMethodResponseBodyModule) SetLoginMethodId(v string) *AddAppLoginMethodResponseBodyModule {
	s.LoginMethodId = &v
	return s
}

func (s *AddAppLoginMethodResponseBodyModule) SetMaskedIdentifier(v string) *AddAppLoginMethodResponseBodyModule {
	s.MaskedIdentifier = &v
	return s
}

func (s *AddAppLoginMethodResponseBodyModule) SetType(v string) *AddAppLoginMethodResponseBodyModule {
	s.Type = &v
	return s
}

func (s *AddAppLoginMethodResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
