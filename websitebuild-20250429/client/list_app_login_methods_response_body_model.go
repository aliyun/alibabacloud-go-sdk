// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAppLoginMethodsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *ListAppLoginMethodsResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *ListAppLoginMethodsResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *ListAppLoginMethodsResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *ListAppLoginMethodsResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *ListAppLoginMethodsResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *ListAppLoginMethodsResponseBody
	GetErrorArgs() []interface{}
	SetMaxResults(v int32) *ListAppLoginMethodsResponseBody
	GetMaxResults() *int32
	SetModule(v *ListAppLoginMethodsResponseBodyModule) *ListAppLoginMethodsResponseBody
	GetModule() *ListAppLoginMethodsResponseBodyModule
	SetNextToken(v string) *ListAppLoginMethodsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAppLoginMethodsResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *ListAppLoginMethodsResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *ListAppLoginMethodsResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *ListAppLoginMethodsResponseBody
	GetSynchro() *bool
}

type ListAppLoginMethodsResponseBody struct {
	// The access denial details returned by the gateway, typically a JSON string. This field is used only when authentication fails and the gateway provides details.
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
	// Invalid BizId parameter
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The list of parameters for the error message. This field is returned only when the error response contains parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The reserved pagination field. The current implementation does not return results by page, so this field is typically not returned.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The list of currently valid logon methods and allowed registration types for the instance.
	Module *ListAppLoginMethodsResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The reserved pagination cursor field. The current implementation does not have subsequent pages, so this field is typically not returned.
	//
	// example:
	//
	// page-cursor-example-001
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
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
	// System error
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The synchronous execution flag in the common response. For the business processing result, see Module.
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s ListAppLoginMethodsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAppLoginMethodsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAppLoginMethodsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *ListAppLoginMethodsResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *ListAppLoginMethodsResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *ListAppLoginMethodsResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *ListAppLoginMethodsResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *ListAppLoginMethodsResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *ListAppLoginMethodsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAppLoginMethodsResponseBody) GetModule() *ListAppLoginMethodsResponseBodyModule {
	return s.Module
}

func (s *ListAppLoginMethodsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAppLoginMethodsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAppLoginMethodsResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *ListAppLoginMethodsResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *ListAppLoginMethodsResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *ListAppLoginMethodsResponseBody) SetAccessDeniedDetail(v string) *ListAppLoginMethodsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetAllowRetry(v bool) *ListAppLoginMethodsResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetAppName(v string) *ListAppLoginMethodsResponseBody {
	s.AppName = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetDynamicCode(v string) *ListAppLoginMethodsResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetDynamicMessage(v string) *ListAppLoginMethodsResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetErrorArgs(v []interface{}) *ListAppLoginMethodsResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetMaxResults(v int32) *ListAppLoginMethodsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetModule(v *ListAppLoginMethodsResponseBodyModule) *ListAppLoginMethodsResponseBody {
	s.Module = v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetNextToken(v string) *ListAppLoginMethodsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetRequestId(v string) *ListAppLoginMethodsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetRootErrorCode(v string) *ListAppLoginMethodsResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetRootErrorMsg(v string) *ListAppLoginMethodsResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) SetSynchro(v bool) *ListAppLoginMethodsResponseBody {
	s.Synchro = &v
	return s
}

func (s *ListAppLoginMethodsResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAppLoginMethodsResponseBodyModule struct {
	// The list of valid logon methods. An empty array is returned if no methods are currently available.
	LoginMethods []*ListAppLoginMethodsResponseBodyModuleLoginMethods `json:"LoginMethods,omitempty" xml:"LoginMethods,omitempty" type:"Repeated"`
	// The registration types allowed for the instance. The formal logon mode supports PHONE_OTP.
	SupportedTypes []*string `json:"SupportedTypes,omitempty" xml:"SupportedTypes,omitempty" type:"Repeated"`
}

func (s ListAppLoginMethodsResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s ListAppLoginMethodsResponseBodyModule) GoString() string {
	return s.String()
}

func (s *ListAppLoginMethodsResponseBodyModule) GetLoginMethods() []*ListAppLoginMethodsResponseBodyModuleLoginMethods {
	return s.LoginMethods
}

func (s *ListAppLoginMethodsResponseBodyModule) GetSupportedTypes() []*string {
	return s.SupportedTypes
}

func (s *ListAppLoginMethodsResponseBodyModule) SetLoginMethods(v []*ListAppLoginMethodsResponseBodyModuleLoginMethods) *ListAppLoginMethodsResponseBodyModule {
	s.LoginMethods = v
	return s
}

func (s *ListAppLoginMethodsResponseBodyModule) SetSupportedTypes(v []*string) *ListAppLoginMethodsResponseBodyModule {
	s.SupportedTypes = v
	return s
}

func (s *ListAppLoginMethodsResponseBodyModule) Validate() error {
	if s.LoginMethods != nil {
		for _, item := range s.LoginMethods {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAppLoginMethodsResponseBodyModuleLoginMethods struct {
	// The time when the logon method was added, in ISO 8601 format.
	//
	// example:
	//
	// 2026-12-06T08:40:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The application logon method ID, which can be passed to RemoveAppLoginMethod.
	//
	// example:
	//
	// 45d2f3e5-e67c-4fa9-81b4-b475cb9e843e
	LoginMethodId *string `json:"LoginMethodId,omitempty" xml:"LoginMethodId,omitempty"`
	// The masked logon identifier. For phone numbers, only the first three and last four digits are displayed.
	//
	// example:
	//
	// 138****0000
	MaskedIdentifier *string `json:"MaskedIdentifier,omitempty" xml:"MaskedIdentifier,omitempty"`
	// The logon method type. The initial version supports PHONE_OTP.
	//
	// example:
	//
	// PHONE_OTP
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAppLoginMethodsResponseBodyModuleLoginMethods) String() string {
	return dara.Prettify(s)
}

func (s ListAppLoginMethodsResponseBodyModuleLoginMethods) GoString() string {
	return s.String()
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) GetLoginMethodId() *string {
	return s.LoginMethodId
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) GetMaskedIdentifier() *string {
	return s.MaskedIdentifier
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) GetType() *string {
	return s.Type
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) SetCreatedAt(v string) *ListAppLoginMethodsResponseBodyModuleLoginMethods {
	s.CreatedAt = &v
	return s
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) SetLoginMethodId(v string) *ListAppLoginMethodsResponseBodyModuleLoginMethods {
	s.LoginMethodId = &v
	return s
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) SetMaskedIdentifier(v string) *ListAppLoginMethodsResponseBodyModuleLoginMethods {
	s.MaskedIdentifier = &v
	return s
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) SetType(v string) *ListAppLoginMethodsResponseBodyModuleLoginMethods {
	s.Type = &v
	return s
}

func (s *ListAppLoginMethodsResponseBodyModuleLoginMethods) Validate() error {
	return dara.Validate(s)
}
