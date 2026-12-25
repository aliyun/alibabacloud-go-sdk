// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataLinkName(v string) *ModifyInstanceRequest
	GetDataLinkName() *string
	SetDatabasePassword(v string) *ModifyInstanceRequest
	GetDatabasePassword() *string
	SetDatabaseUser(v string) *ModifyInstanceRequest
	GetDatabaseUser() *string
	SetDbaId(v int64) *ModifyInstanceRequest
	GetDbaId() *int64
	SetDdlOnline(v int32) *ModifyInstanceRequest
	GetDdlOnline() *int32
	SetEcsInstanceId(v string) *ModifyInstanceRequest
	GetEcsInstanceId() *string
	SetEcsRegion(v string) *ModifyInstanceRequest
	GetEcsRegion() *string
	SetEnableSellCommon(v string) *ModifyInstanceRequest
	GetEnableSellCommon() *string
	SetEnableSellSitd(v string) *ModifyInstanceRequest
	GetEnableSellSitd() *string
	SetEnableSellStable(v string) *ModifyInstanceRequest
	GetEnableSellStable() *string
	SetEnableSellTrust(v string) *ModifyInstanceRequest
	GetEnableSellTrust() *string
	SetEnvType(v string) *ModifyInstanceRequest
	GetEnvType() *string
	SetExportTimeout(v int32) *ModifyInstanceRequest
	GetExportTimeout() *int32
	SetHost(v string) *ModifyInstanceRequest
	GetHost() *string
	SetInstanceAlias(v string) *ModifyInstanceRequest
	GetInstanceAlias() *string
	SetInstanceId(v string) *ModifyInstanceRequest
	GetInstanceId() *string
	SetInstanceSource(v string) *ModifyInstanceRequest
	GetInstanceSource() *string
	SetInstanceType(v string) *ModifyInstanceRequest
	GetInstanceType() *string
	SetNetworkType(v string) *ModifyInstanceRequest
	GetNetworkType() *string
	SetPort(v int32) *ModifyInstanceRequest
	GetPort() *int32
	SetQueryTimeout(v int32) *ModifyInstanceRequest
	GetQueryTimeout() *int32
	SetSafeRule(v string) *ModifyInstanceRequest
	GetSafeRule() *string
	SetSid(v string) *ModifyInstanceRequest
	GetSid() *string
	SetSkipTest(v bool) *ModifyInstanceRequest
	GetSkipTest() *bool
	SetTemplateId(v int64) *ModifyInstanceRequest
	GetTemplateId() *int64
	SetTemplateType(v string) *ModifyInstanceRequest
	GetTemplateType() *string
	SetTid(v int64) *ModifyInstanceRequest
	GetTid() *int64
	SetUseDsql(v int32) *ModifyInstanceRequest
	GetUseDsql() *int32
	SetUseSsl(v int32) *ModifyInstanceRequest
	GetUseSsl() *int32
	SetVpcId(v string) *ModifyInstanceRequest
	GetVpcId() *string
}

type ModifyInstanceRequest struct {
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
	// The user ID of the DBA for the instance. You can call the [ListUsers](https://help.aliyun.com/document_detail/141938.html) or [GetInstance](https://help.aliyun.com/document_detail/141567.html) operation to obtain this parameter.
	//
	// example:
	//
	// 27****
	DbaId *int64 `json:"DbaId,omitempty" xml:"DbaId,omitempty"`
	// Specifies whether structure change priority is enabled. Valid values:
	//
	// - **0**: Do not use.
	//
	// - **1**: Native Online DDL takes priority.
	//
	// - **2**: DMS lock-free structure change takes priority.
	//
	// > Supported database types: ApsaraDB RDS for MySQL, PolarDB for MySQL engine, MyBase for MySQL, and MySQL from other sources.
	//
	// example:
	//
	// 2
	DdlOnline *int32 `json:"DdlOnline,omitempty" xml:"DdlOnline,omitempty"`
	// The instance ID of the ECS instance.
	//
	// > This parameter is required if InstanceSource is set to ECS_OWN.
	//
	// example:
	//
	// i-2zei9gs1t7h8l7ac****
	EcsInstanceId *string `json:"EcsInstanceId,omitempty" xml:"EcsInstanceId,omitempty"`
	// The region in which the instance resides.
	//
	// > This parameter is required if InstanceSource is set to RDS, ECS_OWN, or VPC_IDC.
	//
	// example:
	//
	// cn-hangzhou
	EcsRegion *string `json:"EcsRegion,omitempty" xml:"EcsRegion,omitempty"`
	// Specifies whether to enable the security collaboration feature for the instance.
	//
	// - Y: Enable.
	//
	// - N: Do not enable.
	//
	// example:
	//
	// Y
	EnableSellCommon *string `json:"EnableSellCommon,omitempty" xml:"EnableSellCommon,omitempty"`
	// Specifies whether to enable the sensitive data protection feature for the instance.
	//
	// - Y: Enable sensitive data protection.
	//
	// - N: Do not enable sensitive data protection.
	//
	// example:
	//
	// Y
	EnableSellSitd *string `json:"EnableSellSitd,omitempty" xml:"EnableSellSitd,omitempty"`
	// Specifies whether to enable the stable change feature for the instance.
	//
	// - Y: Enable.
	//
	// - N: Do not enable.
	//
	// example:
	//
	// N
	EnableSellStable *string `json:"EnableSellStable,omitempty" xml:"EnableSellStable,omitempty"`
	// Specifies whether to enable security hosting for the instance.
	//
	// - Y: Enable security hosting mode.
	//
	// - N: Do not enable security hosting mode.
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
	// example:
	//
	// dev
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The export timeout period. Unit: seconds.
	//
	// example:
	//
	// 86400
	ExportTimeout *int32 `json:"ExportTimeout,omitempty" xml:"ExportTimeout,omitempty"`
	// The endpoint of the instance.
	//
	// example:
	//
	// 192.XXX.0.56
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The alias of the instance, which helps users quickly identify and locate the instance.
	//
	// example:
	//
	// instance_test
	InstanceAlias *string `json:"InstanceAlias,omitempty" xml:"InstanceAlias,omitempty"`
	// The instance ID. You can call the [ListInstances](https://help.aliyun.com/document_detail/141936.html) or [GetInstance](https://help.aliyun.com/document_detail/141567.html) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 183****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The source of the instance. Valid values:
	//
	// - **PUBLIC_OWN**: self-managed instance connected over the Internet.
	//
	// - **RDS**: ApsaraDB RDS instance.
	//
	// - **ECS_OWN**: self-managed instance on an ECS instance.
	//
	// - **VPC_IDC**: self-managed instance in a VPC-connected IDC.
	//
	// example:
	//
	// RDS
	InstanceSource *string `json:"InstanceSource,omitempty" xml:"InstanceSource,omitempty"`
	// The database type. For more information about valid values, see [DbType parameter description](https://help.aliyun.com/document_detail/198106.html).
	//
	// example:
	//
	// MySQL
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The network type. Valid values:
	//
	// - **CLASSIC**: classic network.
	//
	// - **VPC**: VPC.
	//
	// example:
	//
	// VPC
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The port used to access the instance.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The query timeout period. Unit: seconds.
	//
	// example:
	//
	// 7200
	QueryTimeout *int32 `json:"QueryTimeout,omitempty" xml:"QueryTimeout,omitempty"`
	// If you want to enable the security collaboration feature package, you must configure a security rule set (GroupName) for the instance. You can call the [ListStandardGroups](https://help.aliyun.com/document_detail/465940.html) or [GetInstance](https://help.aliyun.com/document_detail/465826.html) operation to obtain this parameter.
	//
	// example:
	//
	// Finance-production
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
	// The data classification template ID. You can call the [ListClassificationTemplates](https://help.aliyun.com/document_detail/465947.html) operation to obtain this parameter.
	//
	// example:
	//
	// 31***
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The data categorization templatetype. You can call the [ListClassificationTemplates](https://help.aliyun.com/document_detail/465947.html) operation to obtain this parameter.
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
	// Specifies whether to enable SSL connection. After SSL is enabled, DMS connects to the database over SSL. The prerequisite is that the database has SSL enabled. The following options are supported:
	//
	// - **0**: Default value (DMS and the database service automatically negotiate whether to enable SSL). The system automatically identifies whether the target database has SSL enabled. If the database has SSL enabled, DMS connects to the database over SSL. If the database does not have SSL enabled, DMS connects through a regular connection.
	//
	// - **1**: Enable SSL connection. If the database does not have SSL enabled, this parameter does not take effect.
	//
	// - **-1**: Disable SSL connection.
	//
	// > - This configuration item appears only when the database type is MySQL or Redis.
	//
	// > - SSL (Secure Sockets Layer) encrypts network Connections at the transport layer, improving the security and integrity of communication data, but increases network connection response time.
	//
	// example:
	//
	// 0
	UseSsl *int32 `json:"UseSsl,omitempty" xml:"UseSsl,omitempty"`
	// The VPC ID of the instance.
	//
	// > This parameter is required if InstanceSource is set to VPC_IDC.
	//
	// example:
	//
	// vpc-bp10wnlcmor****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ModifyInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceRequest) GoString() string {
	return s.String()
}

func (s *ModifyInstanceRequest) GetDataLinkName() *string {
	return s.DataLinkName
}

func (s *ModifyInstanceRequest) GetDatabasePassword() *string {
	return s.DatabasePassword
}

func (s *ModifyInstanceRequest) GetDatabaseUser() *string {
	return s.DatabaseUser
}

func (s *ModifyInstanceRequest) GetDbaId() *int64 {
	return s.DbaId
}

func (s *ModifyInstanceRequest) GetDdlOnline() *int32 {
	return s.DdlOnline
}

func (s *ModifyInstanceRequest) GetEcsInstanceId() *string {
	return s.EcsInstanceId
}

func (s *ModifyInstanceRequest) GetEcsRegion() *string {
	return s.EcsRegion
}

func (s *ModifyInstanceRequest) GetEnableSellCommon() *string {
	return s.EnableSellCommon
}

func (s *ModifyInstanceRequest) GetEnableSellSitd() *string {
	return s.EnableSellSitd
}

func (s *ModifyInstanceRequest) GetEnableSellStable() *string {
	return s.EnableSellStable
}

func (s *ModifyInstanceRequest) GetEnableSellTrust() *string {
	return s.EnableSellTrust
}

func (s *ModifyInstanceRequest) GetEnvType() *string {
	return s.EnvType
}

func (s *ModifyInstanceRequest) GetExportTimeout() *int32 {
	return s.ExportTimeout
}

func (s *ModifyInstanceRequest) GetHost() *string {
	return s.Host
}

func (s *ModifyInstanceRequest) GetInstanceAlias() *string {
	return s.InstanceAlias
}

func (s *ModifyInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyInstanceRequest) GetInstanceSource() *string {
	return s.InstanceSource
}

func (s *ModifyInstanceRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *ModifyInstanceRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *ModifyInstanceRequest) GetPort() *int32 {
	return s.Port
}

func (s *ModifyInstanceRequest) GetQueryTimeout() *int32 {
	return s.QueryTimeout
}

func (s *ModifyInstanceRequest) GetSafeRule() *string {
	return s.SafeRule
}

func (s *ModifyInstanceRequest) GetSid() *string {
	return s.Sid
}

func (s *ModifyInstanceRequest) GetSkipTest() *bool {
	return s.SkipTest
}

func (s *ModifyInstanceRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *ModifyInstanceRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *ModifyInstanceRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ModifyInstanceRequest) GetUseDsql() *int32 {
	return s.UseDsql
}

func (s *ModifyInstanceRequest) GetUseSsl() *int32 {
	return s.UseSsl
}

func (s *ModifyInstanceRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ModifyInstanceRequest) SetDataLinkName(v string) *ModifyInstanceRequest {
	s.DataLinkName = &v
	return s
}

func (s *ModifyInstanceRequest) SetDatabasePassword(v string) *ModifyInstanceRequest {
	s.DatabasePassword = &v
	return s
}

func (s *ModifyInstanceRequest) SetDatabaseUser(v string) *ModifyInstanceRequest {
	s.DatabaseUser = &v
	return s
}

func (s *ModifyInstanceRequest) SetDbaId(v int64) *ModifyInstanceRequest {
	s.DbaId = &v
	return s
}

func (s *ModifyInstanceRequest) SetDdlOnline(v int32) *ModifyInstanceRequest {
	s.DdlOnline = &v
	return s
}

func (s *ModifyInstanceRequest) SetEcsInstanceId(v string) *ModifyInstanceRequest {
	s.EcsInstanceId = &v
	return s
}

func (s *ModifyInstanceRequest) SetEcsRegion(v string) *ModifyInstanceRequest {
	s.EcsRegion = &v
	return s
}

func (s *ModifyInstanceRequest) SetEnableSellCommon(v string) *ModifyInstanceRequest {
	s.EnableSellCommon = &v
	return s
}

func (s *ModifyInstanceRequest) SetEnableSellSitd(v string) *ModifyInstanceRequest {
	s.EnableSellSitd = &v
	return s
}

func (s *ModifyInstanceRequest) SetEnableSellStable(v string) *ModifyInstanceRequest {
	s.EnableSellStable = &v
	return s
}

func (s *ModifyInstanceRequest) SetEnableSellTrust(v string) *ModifyInstanceRequest {
	s.EnableSellTrust = &v
	return s
}

func (s *ModifyInstanceRequest) SetEnvType(v string) *ModifyInstanceRequest {
	s.EnvType = &v
	return s
}

func (s *ModifyInstanceRequest) SetExportTimeout(v int32) *ModifyInstanceRequest {
	s.ExportTimeout = &v
	return s
}

func (s *ModifyInstanceRequest) SetHost(v string) *ModifyInstanceRequest {
	s.Host = &v
	return s
}

func (s *ModifyInstanceRequest) SetInstanceAlias(v string) *ModifyInstanceRequest {
	s.InstanceAlias = &v
	return s
}

func (s *ModifyInstanceRequest) SetInstanceId(v string) *ModifyInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyInstanceRequest) SetInstanceSource(v string) *ModifyInstanceRequest {
	s.InstanceSource = &v
	return s
}

func (s *ModifyInstanceRequest) SetInstanceType(v string) *ModifyInstanceRequest {
	s.InstanceType = &v
	return s
}

func (s *ModifyInstanceRequest) SetNetworkType(v string) *ModifyInstanceRequest {
	s.NetworkType = &v
	return s
}

func (s *ModifyInstanceRequest) SetPort(v int32) *ModifyInstanceRequest {
	s.Port = &v
	return s
}

func (s *ModifyInstanceRequest) SetQueryTimeout(v int32) *ModifyInstanceRequest {
	s.QueryTimeout = &v
	return s
}

func (s *ModifyInstanceRequest) SetSafeRule(v string) *ModifyInstanceRequest {
	s.SafeRule = &v
	return s
}

func (s *ModifyInstanceRequest) SetSid(v string) *ModifyInstanceRequest {
	s.Sid = &v
	return s
}

func (s *ModifyInstanceRequest) SetSkipTest(v bool) *ModifyInstanceRequest {
	s.SkipTest = &v
	return s
}

func (s *ModifyInstanceRequest) SetTemplateId(v int64) *ModifyInstanceRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifyInstanceRequest) SetTemplateType(v string) *ModifyInstanceRequest {
	s.TemplateType = &v
	return s
}

func (s *ModifyInstanceRequest) SetTid(v int64) *ModifyInstanceRequest {
	s.Tid = &v
	return s
}

func (s *ModifyInstanceRequest) SetUseDsql(v int32) *ModifyInstanceRequest {
	s.UseDsql = &v
	return s
}

func (s *ModifyInstanceRequest) SetUseSsl(v int32) *ModifyInstanceRequest {
	s.UseSsl = &v
	return s
}

func (s *ModifyInstanceRequest) SetVpcId(v string) *ModifyInstanceRequest {
	s.VpcId = &v
	return s
}

func (s *ModifyInstanceRequest) Validate() error {
	return dara.Validate(s)
}
