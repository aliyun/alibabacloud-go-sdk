// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDatabaseAccessPointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) *ListDatabaseAccessPointResponseBody
	GetAccessDeniedDetail() *ListDatabaseAccessPointResponseBodyAccessDeniedDetail
	SetCode(v string) *ListDatabaseAccessPointResponseBody
	GetCode() *string
	SetCount(v int32) *ListDatabaseAccessPointResponseBody
	GetCount() *int32
	SetDbInstanceAccessPointList(v []*ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) *ListDatabaseAccessPointResponseBody
	GetDbInstanceAccessPointList() []*ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList
	SetErrorMsg(v string) *ListDatabaseAccessPointResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *ListDatabaseAccessPointResponseBody
	GetRequestId() *string
	SetSuccess(v string) *ListDatabaseAccessPointResponseBody
	GetSuccess() *string
}

type ListDatabaseAccessPointResponseBody struct {
	// The access denial details.
	AccessDeniedDetail *ListDatabaseAccessPointResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The list of database access points.
	DbInstanceAccessPointList []*ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList `json:"DbInstanceAccessPointList,omitempty" xml:"DbInstanceAccessPointList,omitempty" type:"Repeated"`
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
	// C9ADD2AA-27E3-5D62-A676-092EDC5303C1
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

func (s ListDatabaseAccessPointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDatabaseAccessPointResponseBody) GoString() string {
	return s.String()
}

func (s *ListDatabaseAccessPointResponseBody) GetAccessDeniedDetail() *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *ListDatabaseAccessPointResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListDatabaseAccessPointResponseBody) GetCount() *int32 {
	return s.Count
}

func (s *ListDatabaseAccessPointResponseBody) GetDbInstanceAccessPointList() []*ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	return s.DbInstanceAccessPointList
}

func (s *ListDatabaseAccessPointResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListDatabaseAccessPointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDatabaseAccessPointResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *ListDatabaseAccessPointResponseBody) SetAccessDeniedDetail(v *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) *ListDatabaseAccessPointResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *ListDatabaseAccessPointResponseBody) SetCode(v string) *ListDatabaseAccessPointResponseBody {
	s.Code = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBody) SetCount(v int32) *ListDatabaseAccessPointResponseBody {
	s.Count = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBody) SetDbInstanceAccessPointList(v []*ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) *ListDatabaseAccessPointResponseBody {
	s.DbInstanceAccessPointList = v
	return s
}

func (s *ListDatabaseAccessPointResponseBody) SetErrorMsg(v string) *ListDatabaseAccessPointResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBody) SetRequestId(v string) *ListDatabaseAccessPointResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBody) SetSuccess(v string) *ListDatabaseAccessPointResponseBody {
	s.Success = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	if s.DbInstanceAccessPointList != nil {
		for _, item := range s.DbInstanceAccessPointList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDatabaseAccessPointResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:ListDatabaseAccessPoint
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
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
	// The principal type.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded complete diagnostic information.
	//
	// example:
	//
	// AQFpaFA9aWhQPUVGNTY4MDU3LTE1OEQtMzYwMi05RkM5LUM0MEJGRjA4RkExOQ==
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

func (s ListDatabaseAccessPointResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) SetAuthAction(v string) *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) SetPolicyType(v string) *ListDatabaseAccessPointResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}

type ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList struct {
	// The IP address of the access point.
	//
	// example:
	//
	// 10.0.0.0
	AccessAddr *string `json:"AccessAddr,omitempty" xml:"AccessAddr,omitempty"`
	// The port of the access point.
	//
	// example:
	//
	// 33306
	AccessPort *int32 `json:"AccessPort,omitempty" xml:"AccessPort,omitempty"`
	// The database instance ID.
	//
	// example:
	//
	// dg-db-n2a285spnpy3****
	DbInstanceId *string `json:"DbInstanceId,omitempty" xml:"DbInstanceId,omitempty"`
	// The time when the gateway was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1678342804000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The modification time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1678342804000
	GmtModified *int64 `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// dg-nmz841r7b681****
	RouterId *string `json:"RouterId,omitempty" xml:"RouterId,omitempty"`
	// The zone ID of the access point.
	//
	// example:
	//
	// cn-hangzhou-j
	VpcAzoneId *string `json:"VpcAzoneId,omitempty" xml:"VpcAzoneId,omitempty"`
	// The ID of the VPC where the access point is located.
	//
	// example:
	//
	// vpc-2ze0612ts436tn0sh****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The ID of the vSwitch where the access point is located.
	//
	// example:
	//
	// vsw-8vbgi74rgel72rax4****
	VswitchId *string `json:"VswitchId,omitempty" xml:"VswitchId,omitempty"`
}

func (s ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) String() string {
	return dara.Prettify(s)
}

func (s ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GoString() string {
	return s.String()
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetAccessAddr() *string {
	return s.AccessAddr
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetAccessPort() *int32 {
	return s.AccessPort
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetDbInstanceId() *string {
	return s.DbInstanceId
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetRouterId() *string {
	return s.RouterId
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetVpcAzoneId() *string {
	return s.VpcAzoneId
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetVpcId() *string {
	return s.VpcId
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) GetVswitchId() *string {
	return s.VswitchId
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetAccessAddr(v string) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.AccessAddr = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetAccessPort(v int32) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.AccessPort = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetDbInstanceId(v string) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.DbInstanceId = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetGmtCreate(v int64) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.GmtCreate = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetGmtModified(v int64) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.GmtModified = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetRouterId(v string) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.RouterId = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetVpcAzoneId(v string) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.VpcAzoneId = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetVpcId(v string) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.VpcId = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) SetVswitchId(v string) *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList {
	s.VswitchId = &v
	return s
}

func (s *ListDatabaseAccessPointResponseBodyDbInstanceAccessPointList) Validate() error {
	return dara.Validate(s)
}
