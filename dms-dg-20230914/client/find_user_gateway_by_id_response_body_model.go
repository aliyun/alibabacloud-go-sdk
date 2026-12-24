// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindUserGatewayByIdResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *FindUserGatewayByIdResponseBodyAccessDeniedDetail) *FindUserGatewayByIdResponseBody
	GetAccessDeniedDetail() *FindUserGatewayByIdResponseBodyAccessDeniedDetail
	SetCode(v string) *FindUserGatewayByIdResponseBody
	GetCode() *string
	SetErrorMsg(v string) *FindUserGatewayByIdResponseBody
	GetErrorMsg() *string
	SetGateway(v *FindUserGatewayByIdResponseBodyGateway) *FindUserGatewayByIdResponseBody
	GetGateway() *FindUserGatewayByIdResponseBodyGateway
	SetRequestId(v string) *FindUserGatewayByIdResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *FindUserGatewayByIdResponseBody
	GetSuccess() *bool
}

type FindUserGatewayByIdResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *FindUserGatewayByIdResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The gateway details.
	Gateway *FindUserGatewayByIdResponseBodyGateway `json:"Gateway,omitempty" xml:"Gateway,omitempty" type:"Struct"`
	// The request ID, which is used to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 41FC4DFE-EA8A-5A56-A16C-F607C3409C79
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s FindUserGatewayByIdResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FindUserGatewayByIdResponseBody) GoString() string {
	return s.String()
}

func (s *FindUserGatewayByIdResponseBody) GetAccessDeniedDetail() *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *FindUserGatewayByIdResponseBody) GetCode() *string {
	return s.Code
}

func (s *FindUserGatewayByIdResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *FindUserGatewayByIdResponseBody) GetGateway() *FindUserGatewayByIdResponseBodyGateway {
	return s.Gateway
}

func (s *FindUserGatewayByIdResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FindUserGatewayByIdResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *FindUserGatewayByIdResponseBody) SetAccessDeniedDetail(v *FindUserGatewayByIdResponseBodyAccessDeniedDetail) *FindUserGatewayByIdResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *FindUserGatewayByIdResponseBody) SetCode(v string) *FindUserGatewayByIdResponseBody {
	s.Code = &v
	return s
}

func (s *FindUserGatewayByIdResponseBody) SetErrorMsg(v string) *FindUserGatewayByIdResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *FindUserGatewayByIdResponseBody) SetGateway(v *FindUserGatewayByIdResponseBodyGateway) *FindUserGatewayByIdResponseBody {
	s.Gateway = v
	return s
}

func (s *FindUserGatewayByIdResponseBody) SetRequestId(v string) *FindUserGatewayByIdResponseBody {
	s.RequestId = &v
	return s
}

func (s *FindUserGatewayByIdResponseBody) SetSuccess(v bool) *FindUserGatewayByIdResponseBody {
	s.Success = &v
	return s
}

func (s *FindUserGatewayByIdResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	if s.Gateway != nil {
		if err := s.Gateway.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FindUserGatewayByIdResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:FindUserGatewayById
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The owner ID of the authentication principal.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authentication principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded complete diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaEo6p0VFOTM5RkEwLTRBRUItNTA5NS04Q0JGLTJFRjUxNDJDRjkwQg==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The cause of the authentication failure.
	//
	// example:
	//
	// ExplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The type of the policy that caused the authentication failure.
	//
	// example:
	//
	// COST_OPTIMIZED
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s FindUserGatewayByIdResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s FindUserGatewayByIdResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) SetAuthAction(v string) *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) SetPolicyType(v string) *FindUserGatewayByIdResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}

type FindUserGatewayByIdResponseBodyGateway struct {
	// The creator of the gateway.
	//
	// example:
	//
	// test_user
	CreatorId *string `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// The DG version.
	//
	// example:
	//
	// 3.0
	DgVersion *string `json:"DgVersion,omitempty" xml:"DgVersion,omitempty"`
	// The error message.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ExceptionMsg *string `json:"ExceptionMsg,omitempty" xml:"ExceptionMsg,omitempty"`
	// The gateway description.
	//
	// example:
	//
	// test
	GatewayDesc *string `json:"GatewayDesc,omitempty" xml:"GatewayDesc,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// dg-pv33g51gw69h****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The gateway name.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	GatewayName *string `json:"GatewayName,omitempty" xml:"GatewayName,omitempty"`
	// The number of abnormal gateway nodes.
	//
	// example:
	//
	// 3
	NumOfExceptionInstance *int32 `json:"NumOfExceptionInstance,omitempty" xml:"NumOfExceptionInstance,omitempty"`
	// The number of running gateway nodes.
	//
	// example:
	//
	// 3
	NumOfRunningInstance *int32 `json:"NumOfRunningInstance,omitempty" xml:"NumOfRunningInstance,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The status.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The user ID.
	//
	// example:
	//
	// 100****
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s FindUserGatewayByIdResponseBodyGateway) String() string {
	return dara.Prettify(s)
}

func (s FindUserGatewayByIdResponseBodyGateway) GoString() string {
	return s.String()
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetCreatorId() *string {
	return s.CreatorId
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetDgVersion() *string {
	return s.DgVersion
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetExceptionMsg() *string {
	return s.ExceptionMsg
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetGatewayDesc() *string {
	return s.GatewayDesc
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetGatewayId() *string {
	return s.GatewayId
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetGatewayName() *string {
	return s.GatewayName
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetNumOfExceptionInstance() *int32 {
	return s.NumOfExceptionInstance
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetNumOfRunningInstance() *int32 {
	return s.NumOfRunningInstance
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetRegionId() *string {
	return s.RegionId
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetStatus() *string {
	return s.Status
}

func (s *FindUserGatewayByIdResponseBodyGateway) GetUserId() *string {
	return s.UserId
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetCreatorId(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.CreatorId = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetDgVersion(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.DgVersion = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetExceptionMsg(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.ExceptionMsg = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetGatewayDesc(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.GatewayDesc = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetGatewayId(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.GatewayId = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetGatewayName(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.GatewayName = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetNumOfExceptionInstance(v int32) *FindUserGatewayByIdResponseBodyGateway {
	s.NumOfExceptionInstance = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetNumOfRunningInstance(v int32) *FindUserGatewayByIdResponseBodyGateway {
	s.NumOfRunningInstance = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetRegionId(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.RegionId = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetStatus(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.Status = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) SetUserId(v string) *FindUserGatewayByIdResponseBodyGateway {
	s.UserId = &v
	return s
}

func (s *FindUserGatewayByIdResponseBodyGateway) Validate() error {
	return dara.Validate(s)
}
