// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigureSubscriptionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckpoint(v string) *ConfigureSubscriptionRequest
	GetCheckpoint() *string
	SetDbList(v string) *ConfigureSubscriptionRequest
	GetDbList() *string
	SetDedicatedClusterId(v string) *ConfigureSubscriptionRequest
	GetDedicatedClusterId() *string
	SetDelayNotice(v bool) *ConfigureSubscriptionRequest
	GetDelayNotice() *bool
	SetDelayPhone(v string) *ConfigureSubscriptionRequest
	GetDelayPhone() *string
	SetDelayRuleTime(v int64) *ConfigureSubscriptionRequest
	GetDelayRuleTime() *int64
	SetDtsBisLabel(v string) *ConfigureSubscriptionRequest
	GetDtsBisLabel() *string
	SetDtsInstanceId(v string) *ConfigureSubscriptionRequest
	GetDtsInstanceId() *string
	SetDtsJobId(v string) *ConfigureSubscriptionRequest
	GetDtsJobId() *string
	SetDtsJobName(v string) *ConfigureSubscriptionRequest
	GetDtsJobName() *string
	SetErrorNotice(v bool) *ConfigureSubscriptionRequest
	GetErrorNotice() *bool
	SetErrorPhone(v string) *ConfigureSubscriptionRequest
	GetErrorPhone() *string
	SetMaxDu(v float64) *ConfigureSubscriptionRequest
	GetMaxDu() *float64
	SetMinDu(v float64) *ConfigureSubscriptionRequest
	GetMinDu() *float64
	SetRegionId(v string) *ConfigureSubscriptionRequest
	GetRegionId() *string
	SetReserve(v string) *ConfigureSubscriptionRequest
	GetReserve() *string
	SetResourceGroupId(v string) *ConfigureSubscriptionRequest
	GetResourceGroupId() *string
	SetSourceEndpointDatabaseName(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointDatabaseName() *string
	SetSourceEndpointEngineName(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointEngineName() *string
	SetSourceEndpointIP(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointIP() *string
	SetSourceEndpointInstanceID(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointInstanceID() *string
	SetSourceEndpointInstanceType(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointInstanceType() *string
	SetSourceEndpointOracleSID(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointOracleSID() *string
	SetSourceEndpointOwnerID(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointOwnerID() *string
	SetSourceEndpointPassword(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointPassword() *string
	SetSourceEndpointPort(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointPort() *string
	SetSourceEndpointRegion(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointRegion() *string
	SetSourceEndpointRole(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointRole() *string
	SetSourceEndpointUserName(v string) *ConfigureSubscriptionRequest
	GetSourceEndpointUserName() *string
	SetSrcCaCertificateOssUrl(v string) *ConfigureSubscriptionRequest
	GetSrcCaCertificateOssUrl() *string
	SetSrcCaCertificatePassword(v string) *ConfigureSubscriptionRequest
	GetSrcCaCertificatePassword() *string
	SetSrcClientCertOssUrl(v string) *ConfigureSubscriptionRequest
	GetSrcClientCertOssUrl() *string
	SetSrcClientKeyOssUrl(v string) *ConfigureSubscriptionRequest
	GetSrcClientKeyOssUrl() *string
	SetSrcClientPassword(v string) *ConfigureSubscriptionRequest
	GetSrcClientPassword() *string
	SetSubscriptionDataTypeDDL(v bool) *ConfigureSubscriptionRequest
	GetSubscriptionDataTypeDDL() *bool
	SetSubscriptionDataTypeDML(v bool) *ConfigureSubscriptionRequest
	GetSubscriptionDataTypeDML() *bool
	SetSubscriptionInstanceNetworkType(v string) *ConfigureSubscriptionRequest
	GetSubscriptionInstanceNetworkType() *string
	SetSubscriptionInstanceVPCId(v string) *ConfigureSubscriptionRequest
	GetSubscriptionInstanceVPCId() *string
	SetSubscriptionInstanceVSwitchId(v string) *ConfigureSubscriptionRequest
	GetSubscriptionInstanceVSwitchId() *string
}

type ConfigureSubscriptionRequest struct {
	// The start time of the change tracking task. The value is a UNIX timestamp in seconds.
	//
	// > You can use a search engine to obtain a UNIX timestamp converter.
	//
	// example:
	//
	// 1616902385
	Checkpoint *string `json:"Checkpoint,omitempty" xml:"Checkpoint,omitempty"`
	// The objects to track, in JSON format. For more information, see [Objects for data migration, synchronization, and change tracking](https://help.aliyun.com/document_detail/209545.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// {"dtstest":{"name":"dtstest","all":true}}
	DbList *string `json:"DbList,omitempty" xml:"DbList,omitempty"`
	// The ID of the DTS dedicated cluster. This parameter is used to schedule the change tracking task to a specified DTS dedicated cluster.
	//
	// example:
	//
	// dtscluster_atyl3b5214uk***
	DedicatedClusterId *string `json:"DedicatedClusterId,omitempty" xml:"DedicatedClusterId,omitempty"`
	// Specifies whether to monitor the latency status. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	DelayNotice *bool `json:"DelayNotice,omitempty" xml:"DelayNotice,omitempty"`
	// The mobile phone numbers of the contacts to receive latency alerts. Separate multiple mobile phone numbers with commas (,).
	//
	// > - This parameter is supported only on the Alibaba Cloud China site. Only mobile phone numbers in the Chinese mainland are supported, and you can specify up to 10 mobile phone numbers.
	//
	// - The Alibaba Cloud International site does not support SMS alerts. You can only [configure alert rules for DTS tasks by using CloudMonitor](https://help.aliyun.com/document_detail/175876.html).
	//
	// example:
	//
	// 1361234****,1371234****
	DelayPhone *string `json:"DelayPhone,omitempty" xml:"DelayPhone,omitempty"`
	// The threshold that triggers latency alerts. The value must be an integer in seconds. Set the threshold based on your business requirements. Set the threshold to 10 seconds or more to prevent false alerts caused by latency fluctuations due to network or database loads.
	//
	// > This parameter is required if the **DelayNotice*	- parameter is set to **true**.
	//
	// example:
	//
	// 10
	DelayRuleTime *int64 `json:"DelayRuleTime,omitempty" xml:"DelayRuleTime,omitempty"`
	// The environment tag of the DTS instance. Valid values:
	//
	// - **normal**: Normal
	//
	// - **online**: Online
	//
	// example:
	//
	// normal
	DtsBisLabel *string `json:"DtsBisLabel,omitempty" xml:"DtsBisLabel,omitempty"`
	// The ID of the change tracking instance. You can call the [DescribeDtsJobs](https://help.aliyun.com/document_detail/209702.html) operation to query the instance ID.
	//
	// example:
	//
	// dtsy0zz3t13h7d****
	DtsInstanceId *string `json:"DtsInstanceId,omitempty" xml:"DtsInstanceId,omitempty"`
	// The ID of the change tracking task. You can call the [DescribeDtsJobs](https://help.aliyun.com/document_detail/209702.html) operation to query the task ID.
	//
	// example:
	//
	// y0zz3t13h7d****
	DtsJobId *string `json:"DtsJobId,omitempty" xml:"DtsJobId,omitempty"`
	// The name of the change tracking task.
	//
	// > Specify a descriptive name that reflects the business purpose for easier identification. The name does not need to be unique.
	//
	// This parameter is required.
	//
	// example:
	//
	// MySQL change tracking
	DtsJobName *string `json:"DtsJobName,omitempty" xml:"DtsJobName,omitempty"`
	// Specifies whether to monitor the exception status. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	ErrorNotice *bool `json:"ErrorNotice,omitempty" xml:"ErrorNotice,omitempty"`
	// The mobile phone numbers of the contacts to receive exception alerts. Separate multiple mobile phone numbers with commas (,).
	//
	// > - This parameter is supported only on the Alibaba Cloud China site. Only mobile phone numbers in the Chinese mainland are supported, and you can specify up to 10 mobile phone numbers.
	//
	// - The Alibaba Cloud International site does not support SMS alerts. You can only [configure alert rules for DTS tasks by using CloudMonitor](https://help.aliyun.com/document_detail/175876.html).
	//
	// example:
	//
	// 1361234****,1371234****
	ErrorPhone *string `json:"ErrorPhone,omitempty" xml:"ErrorPhone,omitempty"`
	// The maximum number of DUs for the serverless instance. Valid values: 2, 4, 8, and 16.
	//
	// <props="intl">
	//
	// > This feature is not supported. Do not specify this parameter.
	//
	// example:
	//
	// 16
	MaxDu *float64 `json:"MaxDu,omitempty" xml:"MaxDu,omitempty"`
	// The minimum number of DUs for the serverless instance. Valid values: 1, 2, 4, 8, and 16.
	//
	// <props="intl">
	//
	// > This feature is not supported. Do not specify this parameter.
	//
	// example:
	//
	// 1
	MinDu *float64 `json:"MinDu,omitempty" xml:"MinDu,omitempty"`
	// The region where the change tracking instance resides. For more information, see [Supported regions](https://help.aliyun.com/document_detail/141033.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The reserved parameters of DTS, in JSON format. You can specify this parameter to supplement the information about the source and destination databases, such as the data storage format of the destination Kafka database and the CEN instance ID. For more information, see the [Reserve metric description](https://help.aliyun.com/document_detail/176470.html) metric description.
	//
	// example:
	//
	// {      "srcInstanceId": "cen-9kqshqum*******"  }
	Reserve *string `json:"Reserve,omitempty" xml:"Reserve,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzawhxxc****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The name of the database to track.
	//
	// example:
	//
	// dtstestdata
	SourceEndpointDatabaseName *string `json:"SourceEndpointDatabaseName,omitempty" xml:"SourceEndpointDatabaseName,omitempty"`
	// The engine type of the source database. Valid values: **MySQL**, **PostgreSQL**, and **Oracle**.
	//
	// > This parameter is required if the source database is a self-managed database.
	//
	// example:
	//
	// PostgreSQL
	SourceEndpointEngineName *string `json:"SourceEndpointEngineName,omitempty" xml:"SourceEndpointEngineName,omitempty"`
	// The endpoint of the source database.
	//
	// > This parameter is available and required only if the source database is a self-managed database.
	//
	// example:
	//
	// 172.16.8*.***
	SourceEndpointIP *string `json:"SourceEndpointIP,omitempty" xml:"SourceEndpointIP,omitempty"`
	// The source instance ID.
	//
	// > This parameter is active and required only if the instance type of the source database is ApsaraDB RDS for MySQL, PolarDB-X 1.0, or PolarDB for MySQL.
	//
	// example:
	//
	// rm-bp1zc3iyqe3qw****
	SourceEndpointInstanceID *string `json:"SourceEndpointInstanceID,omitempty" xml:"SourceEndpointInstanceID,omitempty"`
	// The instance type of the source database. Valid values:
	//
	// - **RDS**: ApsaraDB RDS.
	//
	// - **PolarDB**: PolarDB for MySQL.
	//
	// - **DRDS**: PolarDB-X 1.0.
	//
	// - **LocalInstance**: A self-managed database with a public IP address.
	//
	// - **ECS**: A self-managed database hosted on an ECS instance.
	//
	// - **Express**: A self-managed database connected over an Express Connect circuit.
	//
	// - **CEN**: A self-managed database connected over a Cloud Enterprise Network (CEN) instance.
	//
	// - **dg**: A self-managed database connected over a database gateway.
	//
	// example:
	//
	// RDS
	SourceEndpointInstanceType *string `json:"SourceEndpointInstanceType,omitempty" xml:"SourceEndpointInstanceType,omitempty"`
	// The system ID (SID) of the Oracle database.
	//
	// > This parameter is available and required only if the source database is a self-managed Oracle database and the Oracle database is not a Real Application Cluster (RAC) instance.
	//
	// example:
	//
	// testsid
	SourceEndpointOracleSID *string `json:"SourceEndpointOracleSID,omitempty" xml:"SourceEndpointOracleSID,omitempty"`
	// The Alibaba Cloud account ID to which the source instance belongs.
	//
	// > This parameter is available and required only when you configure change tracking across Alibaba Cloud accounts.
	//
	// example:
	//
	// 140692647406****
	SourceEndpointOwnerID *string `json:"SourceEndpointOwnerID,omitempty" xml:"SourceEndpointOwnerID,omitempty"`
	// The password of the database account for the source instance.
	//
	// example:
	//
	// Test123456
	SourceEndpointPassword *string `json:"SourceEndpointPassword,omitempty" xml:"SourceEndpointPassword,omitempty"`
	// The service port number of the source database.
	//
	// > This parameter is available and required only if the source database is a self-managed database.
	//
	// example:
	//
	// 3306
	SourceEndpointPort *string `json:"SourceEndpointPort,omitempty" xml:"SourceEndpointPort,omitempty"`
	// The region where the source instance resides. For more information, see [Supported regions](https://help.aliyun.com/document_detail/141033.html).
	//
	// > If the source instance is a self-managed database with a public IP address, you can set this parameter to **cn-hangzhou*	- or the ID of the region that is closest to the self-managed database.
	//
	// example:
	//
	// cn-hangzhou
	SourceEndpointRegion *string `json:"SourceEndpointRegion,omitempty" xml:"SourceEndpointRegion,omitempty"`
	// The authorized RAM role of the source instance. If the source instance and the change tracking task belong to different Alibaba Cloud accounts, you must specify this parameter to authorize the Alibaba Cloud account that owns the change tracking task to access the source instance.
	//
	// > For more information about the required permissions and authorization methods, see [Configure RAM authorization for cross-account data migration or synchronization](https://help.aliyun.com/document_detail/48468.html).
	//
	// example:
	//
	// ram-for-dts
	SourceEndpointRole *string `json:"SourceEndpointRole,omitempty" xml:"SourceEndpointRole,omitempty"`
	// The database account of the source instance.
	//
	// > The required permissions vary based on the database to track. For more information, see the "Permissions" section in [Prepare the database accounts for change tracking](https://help.aliyun.com/document_detail/212653.html).
	//
	// example:
	//
	// dtstest
	SourceEndpointUserName *string `json:"SourceEndpointUserName,omitempty" xml:"SourceEndpointUserName,omitempty"`
	// The path of the CA certificate when the source database is connected over SSL.
	//
	// > This feature is not supported. Do not specify this parameter.
	//
	// example:
	//
	// https://dts-example.oss-cn-hangzhou.aliyuncs.com/ca-cert.pem
	SrcCaCertificateOssUrl *string `json:"SrcCaCertificateOssUrl,omitempty" xml:"SrcCaCertificateOssUrl,omitempty"`
	// The password of the CA certificate when the source database is connected over SSL.
	//
	// > This feature is not supported. Do not specify this parameter.
	//
	// example:
	//
	// DtsCert****2026
	SrcCaCertificatePassword *string `json:"SrcCaCertificatePassword,omitempty" xml:"SrcCaCertificatePassword,omitempty"`
	// The path of the client certificate when the source database is connected over SSL.
	//
	// > This feature is not supported. Do not specify this parameter.
	//
	// example:
	//
	// https://dts-example.oss-cn-hangzhou.aliyuncs.com/client-cert.pem
	SrcClientCertOssUrl *string `json:"SrcClientCertOssUrl,omitempty" xml:"SrcClientCertOssUrl,omitempty"`
	// The path of the private key of the client certificate when the source database is connected over SSL.
	//
	// > This feature is not supported. Do not specify this parameter.
	//
	// example:
	//
	// https://dts-example.oss-cn-hangzhou.aliyuncs.com/client-key.pem
	SrcClientKeyOssUrl *string `json:"SrcClientKeyOssUrl,omitempty" xml:"SrcClientKeyOssUrl,omitempty"`
	// The password of the private key of the client certificate when the source database is connected over SSL.
	//
	// > This feature is not supported. Do not specify this parameter.
	//
	// example:
	//
	// DtsCert****2026
	SrcClientPassword *string `json:"SrcClientPassword,omitempty" xml:"SrcClientPassword,omitempty"`
	// Specifies whether to track data definition language (DDL) operations. Valid values:
	//
	// - **true**: Yes. This is the default value.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	SubscriptionDataTypeDDL *bool `json:"SubscriptionDataTypeDDL,omitempty" xml:"SubscriptionDataTypeDDL,omitempty"`
	// Specifies whether to track data manipulation language (DML) operations. Valid values:
	//
	// - **true**: Yes. This is the default value.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	SubscriptionDataTypeDML *bool `json:"SubscriptionDataTypeDML,omitempty" xml:"SubscriptionDataTypeDML,omitempty"`
	// The network type of the change tracking task. Set the value to **vpc**, which specifies a virtual private cloud (VPC).
	//
	// > - If you specify this parameter, the change tracking task is defined as a new-version task. You must also correctly set the **SubscriptionInstanceVPCId*	- and **SubscriptionInstanceVSwitchID*	- parameters. If you do not specify this parameter, the change tracking task is defined as a legacy task.
	//
	// - Legacy change tracking tasks support tracking data from self-managed MySQL databases, ApsaraDB RDS for MySQL instances, and PolarDB-X 1.0 instances. New-version change tracking tasks support tracking data from self-managed MySQL databases, ApsaraDB RDS for MySQL instances, PolarDB for MySQL clusters, and Oracle databases.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc
	SubscriptionInstanceNetworkType *string `json:"SubscriptionInstanceNetworkType,omitempty" xml:"SubscriptionInstanceNetworkType,omitempty"`
	// The ID of the VPC where the change tracking instance resides.
	//
	// > This parameter is available and required only if the **SubscriptionInstanceNetworkType*	- parameter is set to **vpc**.
	//
	// example:
	//
	// vpc-bp1vwnn14rqpyiczj****
	SubscriptionInstanceVPCId *string `json:"SubscriptionInstanceVPCId,omitempty" xml:"SubscriptionInstanceVPCId,omitempty"`
	// The ID of the vSwitch where the change tracking instance resides.
	//
	// > This parameter is available and required only if the **SubscriptionInstanceNetworkType*	- parameter is set to **vpc**.
	//
	// example:
	//
	// vsw-bp10df3mxae6lpmku****
	SubscriptionInstanceVSwitchId *string `json:"SubscriptionInstanceVSwitchId,omitempty" xml:"SubscriptionInstanceVSwitchId,omitempty"`
}

func (s ConfigureSubscriptionRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfigureSubscriptionRequest) GoString() string {
	return s.String()
}

func (s *ConfigureSubscriptionRequest) GetCheckpoint() *string {
	return s.Checkpoint
}

func (s *ConfigureSubscriptionRequest) GetDbList() *string {
	return s.DbList
}

func (s *ConfigureSubscriptionRequest) GetDedicatedClusterId() *string {
	return s.DedicatedClusterId
}

func (s *ConfigureSubscriptionRequest) GetDelayNotice() *bool {
	return s.DelayNotice
}

func (s *ConfigureSubscriptionRequest) GetDelayPhone() *string {
	return s.DelayPhone
}

func (s *ConfigureSubscriptionRequest) GetDelayRuleTime() *int64 {
	return s.DelayRuleTime
}

func (s *ConfigureSubscriptionRequest) GetDtsBisLabel() *string {
	return s.DtsBisLabel
}

func (s *ConfigureSubscriptionRequest) GetDtsInstanceId() *string {
	return s.DtsInstanceId
}

func (s *ConfigureSubscriptionRequest) GetDtsJobId() *string {
	return s.DtsJobId
}

func (s *ConfigureSubscriptionRequest) GetDtsJobName() *string {
	return s.DtsJobName
}

func (s *ConfigureSubscriptionRequest) GetErrorNotice() *bool {
	return s.ErrorNotice
}

func (s *ConfigureSubscriptionRequest) GetErrorPhone() *string {
	return s.ErrorPhone
}

func (s *ConfigureSubscriptionRequest) GetMaxDu() *float64 {
	return s.MaxDu
}

func (s *ConfigureSubscriptionRequest) GetMinDu() *float64 {
	return s.MinDu
}

func (s *ConfigureSubscriptionRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ConfigureSubscriptionRequest) GetReserve() *string {
	return s.Reserve
}

func (s *ConfigureSubscriptionRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointDatabaseName() *string {
	return s.SourceEndpointDatabaseName
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointEngineName() *string {
	return s.SourceEndpointEngineName
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointIP() *string {
	return s.SourceEndpointIP
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointInstanceID() *string {
	return s.SourceEndpointInstanceID
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointInstanceType() *string {
	return s.SourceEndpointInstanceType
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointOracleSID() *string {
	return s.SourceEndpointOracleSID
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointOwnerID() *string {
	return s.SourceEndpointOwnerID
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointPassword() *string {
	return s.SourceEndpointPassword
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointPort() *string {
	return s.SourceEndpointPort
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointRegion() *string {
	return s.SourceEndpointRegion
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointRole() *string {
	return s.SourceEndpointRole
}

func (s *ConfigureSubscriptionRequest) GetSourceEndpointUserName() *string {
	return s.SourceEndpointUserName
}

func (s *ConfigureSubscriptionRequest) GetSrcCaCertificateOssUrl() *string {
	return s.SrcCaCertificateOssUrl
}

func (s *ConfigureSubscriptionRequest) GetSrcCaCertificatePassword() *string {
	return s.SrcCaCertificatePassword
}

func (s *ConfigureSubscriptionRequest) GetSrcClientCertOssUrl() *string {
	return s.SrcClientCertOssUrl
}

func (s *ConfigureSubscriptionRequest) GetSrcClientKeyOssUrl() *string {
	return s.SrcClientKeyOssUrl
}

func (s *ConfigureSubscriptionRequest) GetSrcClientPassword() *string {
	return s.SrcClientPassword
}

func (s *ConfigureSubscriptionRequest) GetSubscriptionDataTypeDDL() *bool {
	return s.SubscriptionDataTypeDDL
}

func (s *ConfigureSubscriptionRequest) GetSubscriptionDataTypeDML() *bool {
	return s.SubscriptionDataTypeDML
}

func (s *ConfigureSubscriptionRequest) GetSubscriptionInstanceNetworkType() *string {
	return s.SubscriptionInstanceNetworkType
}

func (s *ConfigureSubscriptionRequest) GetSubscriptionInstanceVPCId() *string {
	return s.SubscriptionInstanceVPCId
}

func (s *ConfigureSubscriptionRequest) GetSubscriptionInstanceVSwitchId() *string {
	return s.SubscriptionInstanceVSwitchId
}

func (s *ConfigureSubscriptionRequest) SetCheckpoint(v string) *ConfigureSubscriptionRequest {
	s.Checkpoint = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDbList(v string) *ConfigureSubscriptionRequest {
	s.DbList = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDedicatedClusterId(v string) *ConfigureSubscriptionRequest {
	s.DedicatedClusterId = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDelayNotice(v bool) *ConfigureSubscriptionRequest {
	s.DelayNotice = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDelayPhone(v string) *ConfigureSubscriptionRequest {
	s.DelayPhone = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDelayRuleTime(v int64) *ConfigureSubscriptionRequest {
	s.DelayRuleTime = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDtsBisLabel(v string) *ConfigureSubscriptionRequest {
	s.DtsBisLabel = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDtsInstanceId(v string) *ConfigureSubscriptionRequest {
	s.DtsInstanceId = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDtsJobId(v string) *ConfigureSubscriptionRequest {
	s.DtsJobId = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetDtsJobName(v string) *ConfigureSubscriptionRequest {
	s.DtsJobName = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetErrorNotice(v bool) *ConfigureSubscriptionRequest {
	s.ErrorNotice = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetErrorPhone(v string) *ConfigureSubscriptionRequest {
	s.ErrorPhone = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetMaxDu(v float64) *ConfigureSubscriptionRequest {
	s.MaxDu = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetMinDu(v float64) *ConfigureSubscriptionRequest {
	s.MinDu = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetRegionId(v string) *ConfigureSubscriptionRequest {
	s.RegionId = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetReserve(v string) *ConfigureSubscriptionRequest {
	s.Reserve = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetResourceGroupId(v string) *ConfigureSubscriptionRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointDatabaseName(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointDatabaseName = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointEngineName(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointEngineName = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointIP(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointIP = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointInstanceID(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointInstanceID = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointInstanceType(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointInstanceType = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointOracleSID(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointOracleSID = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointOwnerID(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointOwnerID = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointPassword(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointPassword = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointPort(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointPort = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointRegion(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointRegion = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointRole(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointRole = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSourceEndpointUserName(v string) *ConfigureSubscriptionRequest {
	s.SourceEndpointUserName = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSrcCaCertificateOssUrl(v string) *ConfigureSubscriptionRequest {
	s.SrcCaCertificateOssUrl = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSrcCaCertificatePassword(v string) *ConfigureSubscriptionRequest {
	s.SrcCaCertificatePassword = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSrcClientCertOssUrl(v string) *ConfigureSubscriptionRequest {
	s.SrcClientCertOssUrl = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSrcClientKeyOssUrl(v string) *ConfigureSubscriptionRequest {
	s.SrcClientKeyOssUrl = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSrcClientPassword(v string) *ConfigureSubscriptionRequest {
	s.SrcClientPassword = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSubscriptionDataTypeDDL(v bool) *ConfigureSubscriptionRequest {
	s.SubscriptionDataTypeDDL = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSubscriptionDataTypeDML(v bool) *ConfigureSubscriptionRequest {
	s.SubscriptionDataTypeDML = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSubscriptionInstanceNetworkType(v string) *ConfigureSubscriptionRequest {
	s.SubscriptionInstanceNetworkType = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSubscriptionInstanceVPCId(v string) *ConfigureSubscriptionRequest {
	s.SubscriptionInstanceVPCId = &v
	return s
}

func (s *ConfigureSubscriptionRequest) SetSubscriptionInstanceVSwitchId(v string) *ConfigureSubscriptionRequest {
	s.SubscriptionInstanceVSwitchId = &v
	return s
}

func (s *ConfigureSubscriptionRequest) Validate() error {
	return dara.Validate(s)
}
