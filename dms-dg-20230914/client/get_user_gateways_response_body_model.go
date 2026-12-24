// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserGatewaysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *GetUserGatewaysResponseBodyAccessDeniedDetail) *GetUserGatewaysResponseBody
	GetAccessDeniedDetail() *GetUserGatewaysResponseBodyAccessDeniedDetail
	SetCode(v string) *GetUserGatewaysResponseBody
	GetCode() *string
	SetCount(v int32) *GetUserGatewaysResponseBody
	GetCount() *int32
	SetErrorMsg(v string) *GetUserGatewaysResponseBody
	GetErrorMsg() *string
	SetGatewayList(v *GetUserGatewaysResponseBodyGatewayList) *GetUserGatewaysResponseBody
	GetGatewayList() *GetUserGatewaysResponseBodyGatewayList
	SetRequestId(v string) *GetUserGatewaysResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetUserGatewaysResponseBody
	GetSuccess() *bool
}

type GetUserGatewaysResponseBody struct {
	// The access denial details.
	AccessDeniedDetail *GetUserGatewaysResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The number of gateways created.
	//
	// example:
	//
	// 20
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The error message.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ErrorMsg    *string                                 `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	GatewayList *GetUserGatewaysResponseBodyGatewayList `json:"GatewayList,omitempty" xml:"GatewayList,omitempty" type:"Struct"`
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

func (s GetUserGatewaysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewaysResponseBody) GoString() string {
	return s.String()
}

func (s *GetUserGatewaysResponseBody) GetAccessDeniedDetail() *GetUserGatewaysResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *GetUserGatewaysResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetUserGatewaysResponseBody) GetCount() *int32 {
	return s.Count
}

func (s *GetUserGatewaysResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetUserGatewaysResponseBody) GetGatewayList() *GetUserGatewaysResponseBodyGatewayList {
	return s.GatewayList
}

func (s *GetUserGatewaysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetUserGatewaysResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetUserGatewaysResponseBody) SetAccessDeniedDetail(v *GetUserGatewaysResponseBodyAccessDeniedDetail) *GetUserGatewaysResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *GetUserGatewaysResponseBody) SetCode(v string) *GetUserGatewaysResponseBody {
	s.Code = &v
	return s
}

func (s *GetUserGatewaysResponseBody) SetCount(v int32) *GetUserGatewaysResponseBody {
	s.Count = &v
	return s
}

func (s *GetUserGatewaysResponseBody) SetErrorMsg(v string) *GetUserGatewaysResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetUserGatewaysResponseBody) SetGatewayList(v *GetUserGatewaysResponseBodyGatewayList) *GetUserGatewaysResponseBody {
	s.GatewayList = v
	return s
}

func (s *GetUserGatewaysResponseBody) SetRequestId(v string) *GetUserGatewaysResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetUserGatewaysResponseBody) SetSuccess(v bool) *GetUserGatewaysResponseBody {
	s.Success = &v
	return s
}

func (s *GetUserGatewaysResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	if s.GatewayList != nil {
		if err := s.GatewayList.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetUserGatewaysResponseBodyAccessDeniedDetail struct {
	// The API operation name.
	//
	// example:
	//
	// dms-dg:GetUserGateways
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The owner ID of the authenticated principal.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authenticated principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded complete diagnostic message.
	//
	// example:
	//
	// AQFprivgaa4r4EEyRDc1QjgxLUY2QkMtNTZDNS1BMkFELTQ5NEUzNURBMjQwNQ==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The reason for the authentication failure.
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

func (s GetUserGatewaysResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewaysResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) SetAuthAction(v string) *GetUserGatewaysResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *GetUserGatewaysResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *GetUserGatewaysResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *GetUserGatewaysResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *GetUserGatewaysResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *GetUserGatewaysResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) SetPolicyType(v string) *GetUserGatewaysResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *GetUserGatewaysResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}

type GetUserGatewaysResponseBodyGatewayList struct {
	Gateway []*GetUserGatewaysResponseBodyGatewayListGateway `json:"Gateway,omitempty" xml:"Gateway,omitempty" type:"Repeated"`
}

func (s GetUserGatewaysResponseBodyGatewayList) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewaysResponseBodyGatewayList) GoString() string {
	return s.String()
}

func (s *GetUserGatewaysResponseBodyGatewayList) GetGateway() []*GetUserGatewaysResponseBodyGatewayListGateway {
	return s.Gateway
}

func (s *GetUserGatewaysResponseBodyGatewayList) SetGateway(v []*GetUserGatewaysResponseBodyGatewayListGateway) *GetUserGatewaysResponseBodyGatewayList {
	s.Gateway = v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayList) Validate() error {
	if s.Gateway != nil {
		for _, item := range s.Gateway {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetUserGatewaysResponseBodyGatewayListGateway struct {
	// 创建用户id
	CreatorId *string `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// 网关版本
	DgVersion *string `json:"DgVersion,omitempty" xml:"DgVersion,omitempty"`
	// 网关异常信息
	ExceptionMsg *string `json:"ExceptionMsg,omitempty" xml:"ExceptionMsg,omitempty"`
	// 网关的描述
	GatewayDesc *string `json:"GatewayDesc,omitempty" xml:"GatewayDesc,omitempty"`
	// 网关的编号
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// 网关的名称
	//
	// This parameter is required.
	GatewayName *string `json:"GatewayName,omitempty" xml:"GatewayName,omitempty"`
	// 异常实例数量
	NumOfExceptionInstance *int32 `json:"NumOfExceptionInstance,omitempty" xml:"NumOfExceptionInstance,omitempty"`
	// 运行中实例数量
	NumOfRunningInstance *int32 `json:"NumOfRunningInstance,omitempty" xml:"NumOfRunningInstance,omitempty"`
	// 地域的编号
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// 网关的状态
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 用户的编号
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s GetUserGatewaysResponseBodyGatewayListGateway) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewaysResponseBodyGatewayListGateway) GoString() string {
	return s.String()
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetCreatorId() *string {
	return s.CreatorId
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetDgVersion() *string {
	return s.DgVersion
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetExceptionMsg() *string {
	return s.ExceptionMsg
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetGatewayDesc() *string {
	return s.GatewayDesc
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetGatewayName() *string {
	return s.GatewayName
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetNumOfExceptionInstance() *int32 {
	return s.NumOfExceptionInstance
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetNumOfRunningInstance() *int32 {
	return s.NumOfRunningInstance
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetRegionId() *string {
	return s.RegionId
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetStatus() *string {
	return s.Status
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) GetUserId() *string {
	return s.UserId
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetCreatorId(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.CreatorId = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetDgVersion(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.DgVersion = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetExceptionMsg(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.ExceptionMsg = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetGatewayDesc(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.GatewayDesc = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetGatewayId(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.GatewayId = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetGatewayName(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.GatewayName = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetNumOfExceptionInstance(v int32) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.NumOfExceptionInstance = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetNumOfRunningInstance(v int32) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.NumOfRunningInstance = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetRegionId(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.RegionId = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetStatus(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.Status = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) SetUserId(v string) *GetUserGatewaysResponseBodyGatewayListGateway {
	s.UserId = &v
	return s
}

func (s *GetUserGatewaysResponseBodyGatewayListGateway) Validate() error {
	return dara.Validate(s)
}
