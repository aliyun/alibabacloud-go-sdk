// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *ListInstancesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListInstancesResponseBody
	GetErrorMessage() *string
	SetInstanceList(v *ListInstancesResponseBodyInstanceList) *ListInstancesResponseBody
	GetInstanceList() *ListInstancesResponseBodyInstanceList
	SetRequestId(v string) *ListInstancesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListInstancesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListInstancesResponseBody
	GetTotalCount() *int64
}

type ListInstancesResponseBody struct {
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string                                `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	InstanceList *ListInstancesResponseBodyInstanceList `json:"InstanceList,omitempty" xml:"InstanceList,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// B4B07137-F6AE-4756-8474-7F92BB6C4E04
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
	// The total number of instances that meet the specified conditions.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListInstancesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListInstancesResponseBody) GetInstanceList() *ListInstancesResponseBodyInstanceList {
	return s.InstanceList
}

func (s *ListInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListInstancesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListInstancesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListInstancesResponseBody) SetErrorCode(v string) *ListInstancesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListInstancesResponseBody) SetErrorMessage(v string) *ListInstancesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListInstancesResponseBody) SetInstanceList(v *ListInstancesResponseBodyInstanceList) *ListInstancesResponseBody {
	s.InstanceList = v
	return s
}

func (s *ListInstancesResponseBody) SetRequestId(v string) *ListInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListInstancesResponseBody) SetSuccess(v bool) *ListInstancesResponseBody {
	s.Success = &v
	return s
}

func (s *ListInstancesResponseBody) SetTotalCount(v int64) *ListInstancesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListInstancesResponseBody) Validate() error {
	if s.InstanceList != nil {
		if err := s.InstanceList.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListInstancesResponseBodyInstanceList struct {
	Instance []*ListInstancesResponseBodyInstanceListInstance `json:"Instance,omitempty" xml:"Instance,omitempty" type:"Repeated"`
}

func (s ListInstancesResponseBodyInstanceList) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyInstanceList) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyInstanceList) GetInstance() []*ListInstancesResponseBodyInstanceListInstance {
	return s.Instance
}

func (s *ListInstancesResponseBodyInstanceList) SetInstance(v []*ListInstancesResponseBodyInstanceListInstance) *ListInstancesResponseBodyInstanceList {
	s.Instance = v
	return s
}

func (s *ListInstancesResponseBodyInstanceList) Validate() error {
	if s.Instance != nil {
		for _, item := range s.Instance {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListInstancesResponseBodyInstanceListInstance struct {
	DataLinkName     *string                                                     `json:"DataLinkName,omitempty" xml:"DataLinkName,omitempty"`
	DatabasePassword *string                                                     `json:"DatabasePassword,omitempty" xml:"DatabasePassword,omitempty"`
	DatabaseUser     *string                                                     `json:"DatabaseUser,omitempty" xml:"DatabaseUser,omitempty"`
	DbaId            *string                                                     `json:"DbaId,omitempty" xml:"DbaId,omitempty"`
	DbaNickName      *string                                                     `json:"DbaNickName,omitempty" xml:"DbaNickName,omitempty"`
	DdlOnline        *int32                                                      `json:"DdlOnline,omitempty" xml:"DdlOnline,omitempty"`
	EcsInstanceId    *string                                                     `json:"EcsInstanceId,omitempty" xml:"EcsInstanceId,omitempty"`
	EcsRegion        *string                                                     `json:"EcsRegion,omitempty" xml:"EcsRegion,omitempty"`
	EnvType          *string                                                     `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	ExportTimeout    *int32                                                      `json:"ExportTimeout,omitempty" xml:"ExportTimeout,omitempty"`
	Host             *string                                                     `json:"Host,omitempty" xml:"Host,omitempty"`
	InstanceAlias    *string                                                     `json:"InstanceAlias,omitempty" xml:"InstanceAlias,omitempty"`
	InstanceId       *string                                                     `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	InstanceSource   *string                                                     `json:"InstanceSource,omitempty" xml:"InstanceSource,omitempty"`
	InstanceType     *string                                                     `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	OwnerIdList      *ListInstancesResponseBodyInstanceListInstanceOwnerIdList   `json:"OwnerIdList,omitempty" xml:"OwnerIdList,omitempty" type:"Struct"`
	OwnerNameList    *ListInstancesResponseBodyInstanceListInstanceOwnerNameList `json:"OwnerNameList,omitempty" xml:"OwnerNameList,omitempty" type:"Struct"`
	Port             *int32                                                      `json:"Port,omitempty" xml:"Port,omitempty"`
	QueryTimeout     *int32                                                      `json:"QueryTimeout,omitempty" xml:"QueryTimeout,omitempty"`
	SafeRuleId       *string                                                     `json:"SafeRuleId,omitempty" xml:"SafeRuleId,omitempty"`
	SellSitd         *bool                                                       `json:"SellSitd,omitempty" xml:"SellSitd,omitempty"`
	SellTrust        *string                                                     `json:"SellTrust,omitempty" xml:"SellTrust,omitempty"`
	Sid              *string                                                     `json:"Sid,omitempty" xml:"Sid,omitempty"`
	StandardGroup    *ListInstancesResponseBodyInstanceListInstanceStandardGroup `json:"StandardGroup,omitempty" xml:"StandardGroup,omitempty" type:"Struct"`
	State            *string                                                     `json:"State,omitempty" xml:"State,omitempty"`
	UseDsql          *int32                                                      `json:"UseDsql,omitempty" xml:"UseDsql,omitempty"`
	// if can be null:
	// false
	UseSsl *int32  `json:"UseSsl,omitempty" xml:"UseSsl,omitempty"`
	VpcId  *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListInstancesResponseBodyInstanceListInstance) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyInstanceListInstance) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetDataLinkName() *string {
	return s.DataLinkName
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetDatabasePassword() *string {
	return s.DatabasePassword
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetDatabaseUser() *string {
	return s.DatabaseUser
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetDbaId() *string {
	return s.DbaId
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetDbaNickName() *string {
	return s.DbaNickName
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetDdlOnline() *int32 {
	return s.DdlOnline
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetEcsInstanceId() *string {
	return s.EcsInstanceId
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetEcsRegion() *string {
	return s.EcsRegion
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetEnvType() *string {
	return s.EnvType
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetExportTimeout() *int32 {
	return s.ExportTimeout
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetHost() *string {
	return s.Host
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetInstanceAlias() *string {
	return s.InstanceAlias
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetInstanceSource() *string {
	return s.InstanceSource
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetInstanceType() *string {
	return s.InstanceType
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetOwnerIdList() *ListInstancesResponseBodyInstanceListInstanceOwnerIdList {
	return s.OwnerIdList
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetOwnerNameList() *ListInstancesResponseBodyInstanceListInstanceOwnerNameList {
	return s.OwnerNameList
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetPort() *int32 {
	return s.Port
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetQueryTimeout() *int32 {
	return s.QueryTimeout
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetSafeRuleId() *string {
	return s.SafeRuleId
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetSellSitd() *bool {
	return s.SellSitd
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetSellTrust() *string {
	return s.SellTrust
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetSid() *string {
	return s.Sid
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetStandardGroup() *ListInstancesResponseBodyInstanceListInstanceStandardGroup {
	return s.StandardGroup
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetState() *string {
	return s.State
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetUseDsql() *int32 {
	return s.UseDsql
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetUseSsl() *int32 {
	return s.UseSsl
}

func (s *ListInstancesResponseBodyInstanceListInstance) GetVpcId() *string {
	return s.VpcId
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetDataLinkName(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.DataLinkName = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetDatabasePassword(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.DatabasePassword = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetDatabaseUser(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.DatabaseUser = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetDbaId(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.DbaId = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetDbaNickName(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.DbaNickName = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetDdlOnline(v int32) *ListInstancesResponseBodyInstanceListInstance {
	s.DdlOnline = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetEcsInstanceId(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.EcsInstanceId = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetEcsRegion(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.EcsRegion = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetEnvType(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.EnvType = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetExportTimeout(v int32) *ListInstancesResponseBodyInstanceListInstance {
	s.ExportTimeout = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetHost(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.Host = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetInstanceAlias(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.InstanceAlias = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetInstanceId(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.InstanceId = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetInstanceSource(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.InstanceSource = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetInstanceType(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.InstanceType = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetOwnerIdList(v *ListInstancesResponseBodyInstanceListInstanceOwnerIdList) *ListInstancesResponseBodyInstanceListInstance {
	s.OwnerIdList = v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetOwnerNameList(v *ListInstancesResponseBodyInstanceListInstanceOwnerNameList) *ListInstancesResponseBodyInstanceListInstance {
	s.OwnerNameList = v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetPort(v int32) *ListInstancesResponseBodyInstanceListInstance {
	s.Port = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetQueryTimeout(v int32) *ListInstancesResponseBodyInstanceListInstance {
	s.QueryTimeout = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetSafeRuleId(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.SafeRuleId = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetSellSitd(v bool) *ListInstancesResponseBodyInstanceListInstance {
	s.SellSitd = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetSellTrust(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.SellTrust = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetSid(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.Sid = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetStandardGroup(v *ListInstancesResponseBodyInstanceListInstanceStandardGroup) *ListInstancesResponseBodyInstanceListInstance {
	s.StandardGroup = v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetState(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.State = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetUseDsql(v int32) *ListInstancesResponseBodyInstanceListInstance {
	s.UseDsql = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetUseSsl(v int32) *ListInstancesResponseBodyInstanceListInstance {
	s.UseSsl = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) SetVpcId(v string) *ListInstancesResponseBodyInstanceListInstance {
	s.VpcId = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstance) Validate() error {
	if s.OwnerIdList != nil {
		if err := s.OwnerIdList.Validate(); err != nil {
			return err
		}
	}
	if s.OwnerNameList != nil {
		if err := s.OwnerNameList.Validate(); err != nil {
			return err
		}
	}
	if s.StandardGroup != nil {
		if err := s.StandardGroup.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListInstancesResponseBodyInstanceListInstanceOwnerIdList struct {
	OwnerIds []*string `json:"OwnerIds,omitempty" xml:"OwnerIds,omitempty" type:"Repeated"`
}

func (s ListInstancesResponseBodyInstanceListInstanceOwnerIdList) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyInstanceListInstanceOwnerIdList) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyInstanceListInstanceOwnerIdList) GetOwnerIds() []*string {
	return s.OwnerIds
}

func (s *ListInstancesResponseBodyInstanceListInstanceOwnerIdList) SetOwnerIds(v []*string) *ListInstancesResponseBodyInstanceListInstanceOwnerIdList {
	s.OwnerIds = v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstanceOwnerIdList) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyInstanceListInstanceOwnerNameList struct {
	OwnerNames []*string `json:"OwnerNames,omitempty" xml:"OwnerNames,omitempty" type:"Repeated"`
}

func (s ListInstancesResponseBodyInstanceListInstanceOwnerNameList) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyInstanceListInstanceOwnerNameList) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyInstanceListInstanceOwnerNameList) GetOwnerNames() []*string {
	return s.OwnerNames
}

func (s *ListInstancesResponseBodyInstanceListInstanceOwnerNameList) SetOwnerNames(v []*string) *ListInstancesResponseBodyInstanceListInstanceOwnerNameList {
	s.OwnerNames = v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstanceOwnerNameList) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyInstanceListInstanceStandardGroup struct {
	GroupMode *string `json:"GroupMode,omitempty" xml:"GroupMode,omitempty"`
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
}

func (s ListInstancesResponseBodyInstanceListInstanceStandardGroup) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyInstanceListInstanceStandardGroup) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyInstanceListInstanceStandardGroup) GetGroupMode() *string {
	return s.GroupMode
}

func (s *ListInstancesResponseBodyInstanceListInstanceStandardGroup) GetGroupName() *string {
	return s.GroupName
}

func (s *ListInstancesResponseBodyInstanceListInstanceStandardGroup) SetGroupMode(v string) *ListInstancesResponseBodyInstanceListInstanceStandardGroup {
	s.GroupMode = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstanceStandardGroup) SetGroupName(v string) *ListInstancesResponseBodyInstanceListInstanceStandardGroup {
	s.GroupName = &v
	return s
}

func (s *ListInstancesResponseBodyInstanceListInstanceStandardGroup) Validate() error {
	return dara.Validate(s)
}
