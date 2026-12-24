// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserDatabasesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *GetUserDatabasesResponseBodyAccessDeniedDetail) *GetUserDatabasesResponseBody
	GetAccessDeniedDetail() *GetUserDatabasesResponseBodyAccessDeniedDetail
	SetCode(v string) *GetUserDatabasesResponseBody
	GetCode() *string
	SetCount(v int32) *GetUserDatabasesResponseBody
	GetCount() *int32
	SetDbInstanceList(v *GetUserDatabasesResponseBodyDbInstanceList) *GetUserDatabasesResponseBody
	GetDbInstanceList() *GetUserDatabasesResponseBodyDbInstanceList
	SetErrorMsg(v string) *GetUserDatabasesResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *GetUserDatabasesResponseBody
	GetRequestId() *string
	SetSuccess(v string) *GetUserDatabasesResponseBody
	GetSuccess() *string
}

type GetUserDatabasesResponseBody struct {
	// The details of the request failure.
	AccessDeniedDetail *GetUserDatabasesResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The number of added databases.
	//
	// example:
	//
	// 100
	Count          *int32                                      `json:"Count,omitempty" xml:"Count,omitempty"`
	DbInstanceList *GetUserDatabasesResponseBodyDbInstanceList `json:"DbInstanceList,omitempty" xml:"DbInstanceList,omitempty" type:"Struct"`
	// The error message.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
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
	Success *string `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetUserDatabasesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetUserDatabasesResponseBody) GoString() string {
	return s.String()
}

func (s *GetUserDatabasesResponseBody) GetAccessDeniedDetail() *GetUserDatabasesResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *GetUserDatabasesResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetUserDatabasesResponseBody) GetCount() *int32 {
	return s.Count
}

func (s *GetUserDatabasesResponseBody) GetDbInstanceList() *GetUserDatabasesResponseBodyDbInstanceList {
	return s.DbInstanceList
}

func (s *GetUserDatabasesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetUserDatabasesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetUserDatabasesResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *GetUserDatabasesResponseBody) SetAccessDeniedDetail(v *GetUserDatabasesResponseBodyAccessDeniedDetail) *GetUserDatabasesResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *GetUserDatabasesResponseBody) SetCode(v string) *GetUserDatabasesResponseBody {
	s.Code = &v
	return s
}

func (s *GetUserDatabasesResponseBody) SetCount(v int32) *GetUserDatabasesResponseBody {
	s.Count = &v
	return s
}

func (s *GetUserDatabasesResponseBody) SetDbInstanceList(v *GetUserDatabasesResponseBodyDbInstanceList) *GetUserDatabasesResponseBody {
	s.DbInstanceList = v
	return s
}

func (s *GetUserDatabasesResponseBody) SetErrorMsg(v string) *GetUserDatabasesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetUserDatabasesResponseBody) SetRequestId(v string) *GetUserDatabasesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetUserDatabasesResponseBody) SetSuccess(v string) *GetUserDatabasesResponseBody {
	s.Success = &v
	return s
}

func (s *GetUserDatabasesResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	if s.DbInstanceList != nil {
		if err := s.DbInstanceList.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetUserDatabasesResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:GetUserDatabases
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The owner ID of the authorization principal.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authorization principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The complete encoded diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaKvGBjQwQzQ3OUI0LUVDNjQtNTIwQi1CRENDLTY5MDVDQ0Y3N0MxRA==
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

func (s GetUserDatabasesResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s GetUserDatabasesResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) SetAuthAction(v string) *GetUserDatabasesResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *GetUserDatabasesResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *GetUserDatabasesResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *GetUserDatabasesResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *GetUserDatabasesResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *GetUserDatabasesResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) SetPolicyType(v string) *GetUserDatabasesResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *GetUserDatabasesResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}

type GetUserDatabasesResponseBodyDbInstanceList struct {
	DbInstance []*GetUserDatabasesResponseBodyDbInstanceListDbInstance `json:"DbInstance,omitempty" xml:"DbInstance,omitempty" type:"Repeated"`
}

func (s GetUserDatabasesResponseBodyDbInstanceList) String() string {
	return dara.Prettify(s)
}

func (s GetUserDatabasesResponseBodyDbInstanceList) GoString() string {
	return s.String()
}

func (s *GetUserDatabasesResponseBodyDbInstanceList) GetDbInstance() []*GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	return s.DbInstance
}

func (s *GetUserDatabasesResponseBodyDbInstanceList) SetDbInstance(v []*GetUserDatabasesResponseBodyDbInstanceListDbInstance) *GetUserDatabasesResponseBodyDbInstanceList {
	s.DbInstance = v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceList) Validate() error {
	if s.DbInstance != nil {
		for _, item := range s.DbInstance {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetUserDatabasesResponseBodyDbInstanceListDbInstance struct {
	// 连接使用的主机
	ConnectHost *string `json:"ConnectHost,omitempty" xml:"ConnectHost,omitempty"`
	ConnectPort *int32  `json:"ConnectPort,omitempty" xml:"ConnectPort,omitempty"`
	// 备注信息
	DbDescription *string `json:"DbDescription,omitempty" xml:"DbDescription,omitempty"`
	// 数据库类型。
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// 数据库所在网关ID。
	//
	// This parameter is required.
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// 网关名称
	GatewayName *string `json:"GatewayName,omitempty" xml:"GatewayName,omitempty"`
	// 创建时间
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// 通过网关所在宿主机去访问数据库的地址。
	//
	// This parameter is required.
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// 数据库实例ID
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// 当前实例的状态
	InstanceStatus *string `json:"InstanceStatus,omitempty" xml:"InstanceStatus,omitempty"`
	// 网络类型
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// 节点的ID
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// 归属主账号ID
	ParentId *string `json:"ParentId,omitempty" xml:"ParentId,omitempty"`
	// 通过网关所在宿主机去访问数据库的端口。
	//
	// This parameter is required.
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// 所在的地域编号
	//
	// This parameter is required.
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// 服务类型
	ServiceType *string `json:"ServiceType,omitempty" xml:"ServiceType,omitempty"`
	// 用户ID
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// VpcId
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// VpcInstanceId
	VpcInstanceId *string `json:"VpcInstanceId,omitempty" xml:"VpcInstanceId,omitempty"`
}

func (s GetUserDatabasesResponseBodyDbInstanceListDbInstance) String() string {
	return dara.Prettify(s)
}

func (s GetUserDatabasesResponseBodyDbInstanceListDbInstance) GoString() string {
	return s.String()
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetConnectHost() *string {
	return s.ConnectHost
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetConnectPort() *int32 {
	return s.ConnectPort
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetDbDescription() *string {
	return s.DbDescription
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetDbType() *string {
	return s.DbType
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetGatewayName() *string {
	return s.GatewayName
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetHost() *string {
	return s.Host
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetInstanceStatus() *string {
	return s.InstanceStatus
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetNetworkType() *string {
	return s.NetworkType
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetNodeId() *string {
	return s.NodeId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetParentId() *string {
	return s.ParentId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetPort() *int32 {
	return s.Port
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetRegionId() *string {
	return s.RegionId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetServiceType() *string {
	return s.ServiceType
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetUserId() *string {
	return s.UserId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetVpcId() *string {
	return s.VpcId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) GetVpcInstanceId() *string {
	return s.VpcInstanceId
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetConnectHost(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.ConnectHost = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetConnectPort(v int32) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.ConnectPort = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetDbDescription(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.DbDescription = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetDbType(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.DbType = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetGatewayId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.GatewayId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetGatewayName(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.GatewayName = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetGmtCreate(v int64) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.GmtCreate = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetHost(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.Host = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetInstanceId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.InstanceId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetInstanceStatus(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.InstanceStatus = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetNetworkType(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.NetworkType = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetNodeId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.NodeId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetParentId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.ParentId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetPort(v int32) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.Port = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetRegionId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.RegionId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetServiceType(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.ServiceType = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetUserId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.UserId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetVpcId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.VpcId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) SetVpcInstanceId(v string) *GetUserDatabasesResponseBodyDbInstanceListDbInstance {
	s.VpcInstanceId = &v
	return s
}

func (s *GetUserDatabasesResponseBodyDbInstanceListDbInstance) Validate() error {
	return dara.Validate(s)
}
