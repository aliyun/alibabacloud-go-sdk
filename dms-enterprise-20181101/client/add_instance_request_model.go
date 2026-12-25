// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataLinkName(v string) *AddInstanceRequest
	GetDataLinkName() *string
	SetDatabasePassword(v string) *AddInstanceRequest
	GetDatabasePassword() *string
	SetDatabaseUser(v string) *AddInstanceRequest
	GetDatabaseUser() *string
	SetDbaId(v int64) *AddInstanceRequest
	GetDbaId() *int64
	SetDdlOnline(v int32) *AddInstanceRequest
	GetDdlOnline() *int32
	SetEcsInstanceId(v string) *AddInstanceRequest
	GetEcsInstanceId() *string
	SetEcsRegion(v string) *AddInstanceRequest
	GetEcsRegion() *string
	SetEnableSellCommon(v string) *AddInstanceRequest
	GetEnableSellCommon() *string
	SetEnableSellSitd(v string) *AddInstanceRequest
	GetEnableSellSitd() *string
	SetEnableSellStable(v string) *AddInstanceRequest
	GetEnableSellStable() *string
	SetEnableSellTrust(v string) *AddInstanceRequest
	GetEnableSellTrust() *string
	SetEnvType(v string) *AddInstanceRequest
	GetEnvType() *string
	SetExportTimeout(v int32) *AddInstanceRequest
	GetExportTimeout() *int32
	SetHost(v string) *AddInstanceRequest
	GetHost() *string
	SetInstanceAlias(v string) *AddInstanceRequest
	GetInstanceAlias() *string
	SetInstanceSource(v string) *AddInstanceRequest
	GetInstanceSource() *string
	SetInstanceType(v string) *AddInstanceRequest
	GetInstanceType() *string
	SetLoginType(v int32) *AddInstanceRequest
	GetLoginType() *int32
	SetNetworkType(v string) *AddInstanceRequest
	GetNetworkType() *string
	SetPort(v int32) *AddInstanceRequest
	GetPort() *int32
	SetQueryTimeout(v int32) *AddInstanceRequest
	GetQueryTimeout() *int32
	SetRoleArn(v string) *AddInstanceRequest
	GetRoleArn() *string
	SetSafeRule(v string) *AddInstanceRequest
	GetSafeRule() *string
	SetSid(v string) *AddInstanceRequest
	GetSid() *string
	SetSkipTest(v bool) *AddInstanceRequest
	GetSkipTest() *bool
	SetTemplateId(v int64) *AddInstanceRequest
	GetTemplateId() *int64
	SetTemplateType(v string) *AddInstanceRequest
	GetTemplateType() *string
	SetTid(v int64) *AddInstanceRequest
	GetTid() *int64
	SetUseDsql(v int32) *AddInstanceRequest
	GetUseDsql() *int32
	SetUseSsl(v int32) *AddInstanceRequest
	GetUseSsl() *int32
	SetVpcId(v string) *AddInstanceRequest
	GetVpcId() *string
}

type AddInstanceRequest struct {
	// The name of the cross-database query datalink.
	//
	// > - This parameter is required if UseDsql is set to 1.
	//
	// > - The DBLink name can contain only lowercase letters and underscores (_).
	//
	// > - The DBLink name must be globally unique within the tenant.
	//
	// example:
	//
	// dblink_test
	DataLinkName *string `json:"DataLinkName,omitempty" xml:"DataLinkName,omitempty"`
	// The database password.
	//
	// example:
	//
	// test***
	DatabasePassword *string `json:"DatabasePassword,omitempty" xml:"DatabasePassword,omitempty"`
	// The database account.
	//
	// example:
	//
	// testsdb
	DatabaseUser *string `json:"DatabaseUser,omitempty" xml:"DatabaseUser,omitempty"`
	// The user ID of the DBA for the instance. You can call the [ListUsers](https://help.aliyun.com/document_detail/141938.html) or [GetInstance](https://help.aliyun.com/document_detail/141567.html) operation to obtain this value.
	//
	// example:
	//
	// 27****
	DbaId *int64 `json:"DbaId,omitempty" xml:"DbaId,omitempty"`
	// Specifies whether DMS structure change is prioritized. Valid values:
	//
	// - **0**: Do not use.
	//
	// - **1**: Native Online DDL takes priority.
	//
	// - **2**: DMS lock-free structure change takes priority.
	//
	// > Supported database types: ApsaraDB RDS for MySQL, PolarDB for MySQL, MyBase for MySQL, and other MySQL sources.
	//
	// example:
	//
	// 2
	DdlOnline *int32 `json:"DdlOnline,omitempty" xml:"DdlOnline,omitempty"`
	// The instance ID. For example, if your instance is a Database Gateway instance, enter the gateway ID.
	//
	// > This parameter is required if InstanceSource is set to ECS_OWN or GATEWAY.
	//
	// example:
	//
	// i-2zei9gs1t7h8l7ac****
	EcsInstanceId *string `json:"EcsInstanceId,omitempty" xml:"EcsInstanceId,omitempty"`
	// The region in which the instance resides.
	//
	// > This parameter is required if InstanceSource is set to RDS, ECS_OWN, GATEWAY, or VPC_IDC.
	//
	// example:
	//
	// cn-hangzhou
	EcsRegion *string `json:"EcsRegion,omitempty" xml:"EcsRegion,omitempty"`
	// Specifies whether to enable the security collaboration feature for the instance. Valid values:
	//
	// - Y: Enable.
	//
	// - N: Do not enable.
	//
	// example:
	//
	// Y
	EnableSellCommon *string `json:"EnableSellCommon,omitempty" xml:"EnableSellCommon,omitempty"`
	// Specifies whether to enable the sensitive data protection feature for the instance. Valid values:
	//
	// - Y: Enable.
	//
	// - N: Do not enable.
	//
	// example:
	//
	// Y
	EnableSellSitd *string `json:"EnableSellSitd,omitempty" xml:"EnableSellSitd,omitempty"`
	// Specifies whether to enable the stable change feature for the instance. Valid values:
	//
	// - Y: Enable.
	//
	// - N: Do not enable.
	//
	// example:
	//
	// N
	EnableSellStable *string `json:"EnableSellStable,omitempty" xml:"EnableSellStable,omitempty"`
	// Specifies whether to enable security hosting for the instance. Valid values:
	//
	// - Y: Enable security hosting mode.
	//
	// - N: Do not enable security hosting mode.
	//
	// This parameter is required.
	//
	// example:
	//
	// Y
	EnableSellTrust *string `json:"EnableSellTrust,omitempty" xml:"EnableSellTrust,omitempty"`
	// The environment type. Valid values:
	//
	// - **product**: production environment.
	//
	// - **dev**: development environment.
	//
	// - **pre**: pre-release environment.
	//
	// - **test**: test environment.
	//
	// - **sit**: SIT environment.
	//
	// - **uat**: UAT environment.
	//
	// - **pet**: stress testing environment.
	//
	// - **stag**: STAG environment.
	//
	// This parameter is required.
	//
	// example:
	//
	// product
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The export timeout period. Unit: seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 86400
	ExportTimeout *int32 `json:"ExportTimeout,omitempty" xml:"ExportTimeout,omitempty"`
	// The database connection address.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-bp1g3tf90******.sqlserver.rds.aliyuncs.com
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The alias of the instance, which helps you quickly identify the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// Test instance.
	InstanceAlias *string `json:"InstanceAlias,omitempty" xml:"InstanceAlias,omitempty"`
	// The source of the instance. Valid values:
	//
	// - **PUBLIC_OWN**: a self-managed instance connected over the Internet.
	//
	// - **RDS**: an ApsaraDB RDS instance.
	//
	// - **ECS_OWN**: a self-managed instance on an ECS instance.
	//
	// - **VPC_IDC**: a self-managed instance in a VPC-connected IDC.
	//
	// - **GATEWAY**: a Database Gateway instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// RDS
	InstanceSource *string `json:"InstanceSource,omitempty" xml:"InstanceSource,omitempty"`
	// The database type. For valid values, see [DbType parameter description](https://help.aliyun.com/document_detail/198106.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// MySQL
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// - 0: username and password logon.
	//
	// - 1: password-only (Redis).
	//
	// - 2: password-free logon (Redis).
	//
	// example:
	//
	// 0
	LoginType *int32 `json:"LoginType,omitempty" xml:"LoginType,omitempty"`
	// The network type. Valid values:
	//
	// - **CLASSIC**: classic network.
	//
	// - **VPC**: VPC network.
	//
	// This parameter is required.
	//
	// example:
	//
	// VPC
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The database connection port.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The query timeout period. Unit: seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7200
	QueryTimeout *int32 `json:"QueryTimeout,omitempty" xml:"QueryTimeout,omitempty"`
	// The ARN of the authorized role in the target account, used for cross-tenant registration.
	//
	// example:
	//
	// acs:ram::1760865*********:role/dms-role-arn
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
	// If you want to enable the security collaboration feature, you must specify the security rule set (GroupName) for the instance. You can call the [ListStandardGroups](https://help.aliyun.com/document_detail/465940.html) or [GetInstance](https://help.aliyun.com/document_detail/465826.html) operation to obtain this value.
	//
	// example:
	//
	// Finance-Production.
	SafeRule *string `json:"SafeRule,omitempty" xml:"SafeRule,omitempty"`
	// The SID of the instance.
	//
	// > This parameter is required if InstanceType is set to ORACLE.
	//
	// example:
	//
	// testSid
	Sid *string `json:"Sid,omitempty" xml:"Sid,omitempty"`
	// Specifies whether to skip the connectivity test for the instance. Valid values:
	//
	// - **true**: Skip.
	//
	// - **false**: Do not skip.
	//
	// example:
	//
	// false
	SkipTest *bool `json:"SkipTest,omitempty" xml:"SkipTest,omitempty"`
	// The ID of the data classification template. You can call the [ListClassificationTemplates](https://help.aliyun.com/document_detail/465947.html) operation to obtain this value.
	//
	// example:
	//
	// 31***
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The categorization templatetype. You can call the [ListClassificationTemplates](https://help.aliyun.com/document_detail/465947.html) operation to obtain this value.
	//
	// example:
	//
	// INNER
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// The tenant ID.
	//
	// > You can find the tenant ID by hovering over the profile icon in the upper-right corner of the DMS console.
	//
	// example:
	//
	// 23****
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// Specifies whether to enable cross-instance query. Valid values:
	//
	// - **0**: Disable.
	//
	// - **1**: Enable.
	//
	// > Supported database types: MySQL, SQL Server, PostgreSQL, PolarDB for PostgreSQL (Oracle-Compatible), and Redis.
	//
	// example:
	//
	// 1
	UseDsql *int32 `json:"UseDsql,omitempty" xml:"UseDsql,omitempty"`
	// Specifies whether to enable SSL connection. After SSL is enabled, DMS connects to the database over SSL. The database must have SSL enabled before you use this parameter. Valid values:
	//
	// - **0**: Default value (DMS and the database service automatically negotiate whether to enable SSL). The system automatically identifies whether the target database has SSL enabled. If SSL is enabled, DMS connects to the database over SSL. Otherwise, DMS connects through a regular method.
	//
	// - **1**: Enable SSL connection. If the database does not have SSL enabled, this parameter does not take effect.
	//
	// - **-1**: Disable SSL connection.
	//
	// > - This configuration item is available only when the database type is MySQL or Redis.
	//
	// > - SSL (Secure Sockets Layer) encrypts network Connections at the transport layer, improving the security and integrity of communication data, but increases network connection response time.
	//
	// example:
	//
	// 0
	UseSsl *int32 `json:"UseSsl,omitempty" xml:"UseSsl,omitempty"`
	// The instance ID of the VPC.
	//
	// > This parameter is required if InstanceSource is set to VPC_IDC.
	//
	// example:
	//
	// vpc-2zef4o1hu7ljd****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s AddInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s AddInstanceRequest) GoString() string {
	return s.String()
}

func (s *AddInstanceRequest) GetDataLinkName() *string {
	return s.DataLinkName
}

func (s *AddInstanceRequest) GetDatabasePassword() *string {
	return s.DatabasePassword
}

func (s *AddInstanceRequest) GetDatabaseUser() *string {
	return s.DatabaseUser
}

func (s *AddInstanceRequest) GetDbaId() *int64 {
	return s.DbaId
}

func (s *AddInstanceRequest) GetDdlOnline() *int32 {
	return s.DdlOnline
}

func (s *AddInstanceRequest) GetEcsInstanceId() *string {
	return s.EcsInstanceId
}

func (s *AddInstanceRequest) GetEcsRegion() *string {
	return s.EcsRegion
}

func (s *AddInstanceRequest) GetEnableSellCommon() *string {
	return s.EnableSellCommon
}

func (s *AddInstanceRequest) GetEnableSellSitd() *string {
	return s.EnableSellSitd
}

func (s *AddInstanceRequest) GetEnableSellStable() *string {
	return s.EnableSellStable
}

func (s *AddInstanceRequest) GetEnableSellTrust() *string {
	return s.EnableSellTrust
}

func (s *AddInstanceRequest) GetEnvType() *string {
	return s.EnvType
}

func (s *AddInstanceRequest) GetExportTimeout() *int32 {
	return s.ExportTimeout
}

func (s *AddInstanceRequest) GetHost() *string {
	return s.Host
}

func (s *AddInstanceRequest) GetInstanceAlias() *string {
	return s.InstanceAlias
}

func (s *AddInstanceRequest) GetInstanceSource() *string {
	return s.InstanceSource
}

func (s *AddInstanceRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *AddInstanceRequest) GetLoginType() *int32 {
	return s.LoginType
}

func (s *AddInstanceRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *AddInstanceRequest) GetPort() *int32 {
	return s.Port
}

func (s *AddInstanceRequest) GetQueryTimeout() *int32 {
	return s.QueryTimeout
}

func (s *AddInstanceRequest) GetRoleArn() *string {
	return s.RoleArn
}

func (s *AddInstanceRequest) GetSafeRule() *string {
	return s.SafeRule
}

func (s *AddInstanceRequest) GetSid() *string {
	return s.Sid
}

func (s *AddInstanceRequest) GetSkipTest() *bool {
	return s.SkipTest
}

func (s *AddInstanceRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *AddInstanceRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *AddInstanceRequest) GetTid() *int64 {
	return s.Tid
}

func (s *AddInstanceRequest) GetUseDsql() *int32 {
	return s.UseDsql
}

func (s *AddInstanceRequest) GetUseSsl() *int32 {
	return s.UseSsl
}

func (s *AddInstanceRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *AddInstanceRequest) SetDataLinkName(v string) *AddInstanceRequest {
	s.DataLinkName = &v
	return s
}

func (s *AddInstanceRequest) SetDatabasePassword(v string) *AddInstanceRequest {
	s.DatabasePassword = &v
	return s
}

func (s *AddInstanceRequest) SetDatabaseUser(v string) *AddInstanceRequest {
	s.DatabaseUser = &v
	return s
}

func (s *AddInstanceRequest) SetDbaId(v int64) *AddInstanceRequest {
	s.DbaId = &v
	return s
}

func (s *AddInstanceRequest) SetDdlOnline(v int32) *AddInstanceRequest {
	s.DdlOnline = &v
	return s
}

func (s *AddInstanceRequest) SetEcsInstanceId(v string) *AddInstanceRequest {
	s.EcsInstanceId = &v
	return s
}

func (s *AddInstanceRequest) SetEcsRegion(v string) *AddInstanceRequest {
	s.EcsRegion = &v
	return s
}

func (s *AddInstanceRequest) SetEnableSellCommon(v string) *AddInstanceRequest {
	s.EnableSellCommon = &v
	return s
}

func (s *AddInstanceRequest) SetEnableSellSitd(v string) *AddInstanceRequest {
	s.EnableSellSitd = &v
	return s
}

func (s *AddInstanceRequest) SetEnableSellStable(v string) *AddInstanceRequest {
	s.EnableSellStable = &v
	return s
}

func (s *AddInstanceRequest) SetEnableSellTrust(v string) *AddInstanceRequest {
	s.EnableSellTrust = &v
	return s
}

func (s *AddInstanceRequest) SetEnvType(v string) *AddInstanceRequest {
	s.EnvType = &v
	return s
}

func (s *AddInstanceRequest) SetExportTimeout(v int32) *AddInstanceRequest {
	s.ExportTimeout = &v
	return s
}

func (s *AddInstanceRequest) SetHost(v string) *AddInstanceRequest {
	s.Host = &v
	return s
}

func (s *AddInstanceRequest) SetInstanceAlias(v string) *AddInstanceRequest {
	s.InstanceAlias = &v
	return s
}

func (s *AddInstanceRequest) SetInstanceSource(v string) *AddInstanceRequest {
	s.InstanceSource = &v
	return s
}

func (s *AddInstanceRequest) SetInstanceType(v string) *AddInstanceRequest {
	s.InstanceType = &v
	return s
}

func (s *AddInstanceRequest) SetLoginType(v int32) *AddInstanceRequest {
	s.LoginType = &v
	return s
}

func (s *AddInstanceRequest) SetNetworkType(v string) *AddInstanceRequest {
	s.NetworkType = &v
	return s
}

func (s *AddInstanceRequest) SetPort(v int32) *AddInstanceRequest {
	s.Port = &v
	return s
}

func (s *AddInstanceRequest) SetQueryTimeout(v int32) *AddInstanceRequest {
	s.QueryTimeout = &v
	return s
}

func (s *AddInstanceRequest) SetRoleArn(v string) *AddInstanceRequest {
	s.RoleArn = &v
	return s
}

func (s *AddInstanceRequest) SetSafeRule(v string) *AddInstanceRequest {
	s.SafeRule = &v
	return s
}

func (s *AddInstanceRequest) SetSid(v string) *AddInstanceRequest {
	s.Sid = &v
	return s
}

func (s *AddInstanceRequest) SetSkipTest(v bool) *AddInstanceRequest {
	s.SkipTest = &v
	return s
}

func (s *AddInstanceRequest) SetTemplateId(v int64) *AddInstanceRequest {
	s.TemplateId = &v
	return s
}

func (s *AddInstanceRequest) SetTemplateType(v string) *AddInstanceRequest {
	s.TemplateType = &v
	return s
}

func (s *AddInstanceRequest) SetTid(v int64) *AddInstanceRequest {
	s.Tid = &v
	return s
}

func (s *AddInstanceRequest) SetUseDsql(v int32) *AddInstanceRequest {
	s.UseDsql = &v
	return s
}

func (s *AddInstanceRequest) SetUseSsl(v int32) *AddInstanceRequest {
	s.UseSsl = &v
	return s
}

func (s *AddInstanceRequest) SetVpcId(v string) *AddInstanceRequest {
	s.VpcId = &v
	return s
}

func (s *AddInstanceRequest) Validate() error {
	return dara.Validate(s)
}
