// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserGatewayInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) *GetUserGatewayInstancesResponseBody
	GetAccessDeniedDetail() *GetUserGatewayInstancesResponseBodyAccessDeniedDetail
	SetCode(v string) *GetUserGatewayInstancesResponseBody
	GetCode() *string
	SetErrorMsg(v string) *GetUserGatewayInstancesResponseBody
	GetErrorMsg() *string
	SetGatewayInstanceList(v []*GetUserGatewayInstancesResponseBodyGatewayInstanceList) *GetUserGatewayInstancesResponseBody
	GetGatewayInstanceList() []*GetUserGatewayInstancesResponseBodyGatewayInstanceList
	SetRequestId(v string) *GetUserGatewayInstancesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetUserGatewayInstancesResponseBody
	GetSuccess() *bool
}

type GetUserGatewayInstancesResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *GetUserGatewayInstancesResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// The list of gateway node instances.
	GatewayInstanceList []*GetUserGatewayInstancesResponseBodyGatewayInstanceList `json:"GatewayInstanceList,omitempty" xml:"GatewayInstanceList,omitempty" type:"Repeated"`
	// The request ID, which is used to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 514F794F-7E30-5DAA-97C0-0B0D75DA0259
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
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

func (s GetUserGatewayInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewayInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *GetUserGatewayInstancesResponseBody) GetAccessDeniedDetail() *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *GetUserGatewayInstancesResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetUserGatewayInstancesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetUserGatewayInstancesResponseBody) GetGatewayInstanceList() []*GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	return s.GatewayInstanceList
}

func (s *GetUserGatewayInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetUserGatewayInstancesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetUserGatewayInstancesResponseBody) SetAccessDeniedDetail(v *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) *GetUserGatewayInstancesResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *GetUserGatewayInstancesResponseBody) SetCode(v string) *GetUserGatewayInstancesResponseBody {
	s.Code = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBody) SetErrorMsg(v string) *GetUserGatewayInstancesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBody) SetGatewayInstanceList(v []*GetUserGatewayInstancesResponseBodyGatewayInstanceList) *GetUserGatewayInstancesResponseBody {
	s.GatewayInstanceList = v
	return s
}

func (s *GetUserGatewayInstancesResponseBody) SetRequestId(v string) *GetUserGatewayInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBody) SetSuccess(v bool) *GetUserGatewayInstancesResponseBody {
	s.Success = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	if s.GatewayInstanceList != nil {
		for _, item := range s.GatewayInstanceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetUserGatewayInstancesResponseBodyAccessDeniedDetail struct {
	// The API operation name.
	//
	// example:
	//
	// dms-dg:GetUserGatewayInstances
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity identifier used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the principal owner.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded complete diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaKvGBjQwQzQ3OUI0LUVDNjQtNTIwQi1CRENDLTY5MDVDQ0Y3N0MxRA==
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

func (s GetUserGatewayInstancesResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) SetAuthAction(v string) *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) SetPolicyType(v string) *GetUserGatewayInstancesResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}

type GetUserGatewayInstancesResponseBodyGatewayInstanceList struct {
	// The connection type.
	//
	// example:
	//
	// internet
	ConnectEndpointType *string `json:"ConnectEndpointType,omitempty" xml:"ConnectEndpointType,omitempty"`
	// The version of the daemon process.
	//
	// example:
	//
	// 3.0
	CurrentDaemonVersion *string `json:"CurrentDaemonVersion,omitempty" xml:"CurrentDaemonVersion,omitempty"`
	// The version number.
	//
	// example:
	//
	// 3.0
	CurrentVersion *string `json:"CurrentVersion,omitempty" xml:"CurrentVersion,omitempty"`
	// The endpoint address.
	//
	// example:
	//
	// 127.0.XX.XX
	EndPoint *string `json:"EndPoint,omitempty" xml:"EndPoint,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// dg-159t17m19ps0****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The gateway node ID.
	//
	// example:
	//
	// dg-node-wJOb0tO-gaaWFCug****
	GatewayInstanceId *string `json:"GatewayInstanceId,omitempty" xml:"GatewayInstanceId,omitempty"`
	// The status of the gateway node.
	//
	// example:
	//
	// STOPPED
	GatewayInstanceStatus *string `json:"GatewayInstanceStatus,omitempty" xml:"GatewayInstanceStatus,omitempty"`
	// The timestamp when the gateway node was last updated.
	//
	// example:
	//
	// 1699330233000
	LastUpdateTime *int64 `json:"LastUpdateTime,omitempty" xml:"LastUpdateTime,omitempty"`
	// The local IP address.
	//
	// example:
	//
	// 127.0.XX.XX
	LocalIP *string `json:"LocalIP,omitempty" xml:"LocalIP,omitempty"`
	// The message.
	//
	// example:
	//
	// SUCCESS
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The host.
	//
	// example:
	//
	// 127.0.0.1
	OutputIP *string `json:"OutputIP,omitempty" xml:"OutputIP,omitempty"`
	// The region where the gateway node is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetUserGatewayInstancesResponseBodyGatewayInstanceList) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewayInstancesResponseBodyGatewayInstanceList) GoString() string {
	return s.String()
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetConnectEndpointType() *string {
	return s.ConnectEndpointType
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetCurrentDaemonVersion() *string {
	return s.CurrentDaemonVersion
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetCurrentVersion() *string {
	return s.CurrentVersion
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetEndPoint() *string {
	return s.EndPoint
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetGatewayInstanceId() *string {
	return s.GatewayInstanceId
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetGatewayInstanceStatus() *string {
	return s.GatewayInstanceStatus
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetLastUpdateTime() *int64 {
	return s.LastUpdateTime
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetLocalIP() *string {
	return s.LocalIP
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetMessage() *string {
	return s.Message
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetOutputIP() *string {
	return s.OutputIP
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) GetRegionId() *string {
	return s.RegionId
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetConnectEndpointType(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.ConnectEndpointType = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetCurrentDaemonVersion(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.CurrentDaemonVersion = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetCurrentVersion(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.CurrentVersion = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetEndPoint(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.EndPoint = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetGatewayId(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.GatewayId = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetGatewayInstanceId(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.GatewayInstanceId = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetGatewayInstanceStatus(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.GatewayInstanceStatus = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetLastUpdateTime(v int64) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.LastUpdateTime = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetLocalIP(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.LocalIP = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetMessage(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.Message = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetOutputIP(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.OutputIP = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) SetRegionId(v string) *GetUserGatewayInstancesResponseBodyGatewayInstanceList {
	s.RegionId = &v
	return s
}

func (s *GetUserGatewayInstancesResponseBodyGatewayInstanceList) Validate() error {
	return dara.Validate(s)
}
