// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyAppInstanceLoginForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *VerifyAppInstanceLoginForPartnerResponseBody
	GetAccessDeniedDetail() *string
	SetAllowRetry(v bool) *VerifyAppInstanceLoginForPartnerResponseBody
	GetAllowRetry() *bool
	SetAppName(v string) *VerifyAppInstanceLoginForPartnerResponseBody
	GetAppName() *string
	SetDynamicCode(v string) *VerifyAppInstanceLoginForPartnerResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *VerifyAppInstanceLoginForPartnerResponseBody
	GetDynamicMessage() *string
	SetErrorArgs(v []interface{}) *VerifyAppInstanceLoginForPartnerResponseBody
	GetErrorArgs() []interface{}
	SetModule(v *VerifyAppInstanceLoginForPartnerResponseBodyModule) *VerifyAppInstanceLoginForPartnerResponseBody
	GetModule() *VerifyAppInstanceLoginForPartnerResponseBodyModule
	SetRequestId(v string) *VerifyAppInstanceLoginForPartnerResponseBody
	GetRequestId() *string
	SetRootErrorCode(v string) *VerifyAppInstanceLoginForPartnerResponseBody
	GetRootErrorCode() *string
	SetRootErrorMsg(v string) *VerifyAppInstanceLoginForPartnerResponseBody
	GetRootErrorMsg() *string
	SetSynchro(v bool) *VerifyAppInstanceLoginForPartnerResponseBody
	GetSynchro() *bool
}

type VerifyAppInstanceLoginForPartnerResponseBody struct {
	// The access denial details returned by the gateway, typically a JSON string. This parameter is used only when authentication fails and the gateway provides details.
	//
	// example:
	//
	// {}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// Specifies whether retries are allowed for error responses. If true is returned, you can determine whether to retry based on the error message.
	AllowRetry *bool `json:"AllowRetry,omitempty" xml:"AllowRetry,omitempty"`
	// The application name carried in the response, which is used to locate the service that generated the response.
	//
	// example:
	//
	// msea-app-builder
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The dynamic error code carried in the response, which is used to supplement error diagnostics.
	//
	// example:
	//
	// INVALID_ARGUMENT
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// The dynamic error message carried in the response, which is used to supplement the error context.
	//
	// example:
	//
	// The BizId parameter is invalid
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// The list of parameters for the error message. This parameter is returned only when the error response carries parameters.
	ErrorArgs []interface{} `json:"ErrorArgs,omitempty" xml:"ErrorArgs,omitempty" type:"Repeated"`
	// The logon step result. Flow is returned when a code is sent or resent. Session information is returned when the code is verified.
	Module *VerifyAppInstanceLoginForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the API request, which is used to associate request logs and troubleshoot issues.
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The root cause error code carried in the response for issue troubleshooting.
	//
	// example:
	//
	// SYSTEM.ERROR
	RootErrorCode *string `json:"RootErrorCode,omitempty" xml:"RootErrorCode,omitempty"`
	// The root cause error description carried in the response for issue troubleshooting.
	//
	// example:
	//
	// System exception
	RootErrorMsg *string `json:"RootErrorMsg,omitempty" xml:"RootErrorMsg,omitempty"`
	// The synchronous execution flag in the common response. For the business processing result, see Module.
	Synchro *bool `json:"Synchro,omitempty" xml:"Synchro,omitempty"`
}

func (s VerifyAppInstanceLoginForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s VerifyAppInstanceLoginForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetAllowRetry() *bool {
	return s.AllowRetry
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetAppName() *string {
	return s.AppName
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetErrorArgs() []interface{} {
	return s.ErrorArgs
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetModule() *VerifyAppInstanceLoginForPartnerResponseBodyModule {
	return s.Module
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetRootErrorCode() *string {
	return s.RootErrorCode
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetRootErrorMsg() *string {
	return s.RootErrorMsg
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) GetSynchro() *bool {
	return s.Synchro
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetAccessDeniedDetail(v string) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetAllowRetry(v bool) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.AllowRetry = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetAppName(v string) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.AppName = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetDynamicCode(v string) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetDynamicMessage(v string) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetErrorArgs(v []interface{}) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.ErrorArgs = v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetModule(v *VerifyAppInstanceLoginForPartnerResponseBodyModule) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetRequestId(v string) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetRootErrorCode(v string) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.RootErrorCode = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetRootErrorMsg(v string) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.RootErrorMsg = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) SetSynchro(v bool) *VerifyAppInstanceLoginForPartnerResponseBody {
	s.Synchro = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type VerifyAppInstanceLoginForPartnerResponseBodyModule struct {
	// The member authorization revision number at the time of issuance. This parameter is returned only upon successful verification.
	//
	// example:
	//
	// 1
	AuthRevision *int64 `json:"AuthRevision,omitempty" xml:"AuthRevision,omitempty"`
	// The expiration time in ISO 8601 UTC format. The latest expiration time is the time when the instance expires. This parameter is returned only upon successful verification.
	//
	// example:
	//
	// 2026-12-06T16:40:00Z
	ExpiresAt *string `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// The logon flow returned when the status is CONTINUE in v2.
	Flow *AppLoginFlow `json:"Flow,omitempty" xml:"Flow,omitempty"`
	// The scope. The current value is CHAT_WORKBENCH. This parameter is returned only upon successful verification.
	//
	// example:
	//
	// CHAT_WORKBENCH
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The session reference for the current site returned upon successful verification. Keep this reference secure.
	//
	// example:
	//
	// ws2.bm90LWEtcmVhbC1zZXNzaW9uLXRva2VuLWV4YW1wbGU
	SessionRef *string `json:"SessionRef,omitempty" xml:"SessionRef,omitempty"`
	// The status. CONTINUE is returned when a code is sent or resent. AUTHENTICATED is returned when the code is successfully verified.
	//
	// example:
	//
	// AUTHENTICATED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s VerifyAppInstanceLoginForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s VerifyAppInstanceLoginForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) GetAuthRevision() *int64 {
	return s.AuthRevision
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) GetFlow() *AppLoginFlow {
	return s.Flow
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) GetScope() *string {
	return s.Scope
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) GetSessionRef() *string {
	return s.SessionRef
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) GetStatus() *string {
	return s.Status
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) SetAuthRevision(v int64) *VerifyAppInstanceLoginForPartnerResponseBodyModule {
	s.AuthRevision = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) SetExpiresAt(v string) *VerifyAppInstanceLoginForPartnerResponseBodyModule {
	s.ExpiresAt = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) SetFlow(v *AppLoginFlow) *VerifyAppInstanceLoginForPartnerResponseBodyModule {
	s.Flow = v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) SetScope(v string) *VerifyAppInstanceLoginForPartnerResponseBodyModule {
	s.Scope = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) SetSessionRef(v string) *VerifyAppInstanceLoginForPartnerResponseBodyModule {
	s.SessionRef = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) SetStatus(v string) *VerifyAppInstanceLoginForPartnerResponseBodyModule {
	s.Status = &v
	return s
}

func (s *VerifyAppInstanceLoginForPartnerResponseBodyModule) Validate() error {
	if s.Flow != nil {
		if err := s.Flow.Validate(); err != nil {
			return err
		}
	}
	return nil
}
