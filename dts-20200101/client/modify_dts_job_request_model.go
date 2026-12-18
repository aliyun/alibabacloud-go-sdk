// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDtsJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyDtsJobRequest
	GetClientToken() *string
	SetDataInitialization(v bool) *ModifyDtsJobRequest
	GetDataInitialization() *bool
	SetDataSynchronization(v bool) *ModifyDtsJobRequest
	GetDataSynchronization() *bool
	SetDbList(v map[string]interface{}) *ModifyDtsJobRequest
	GetDbList() map[string]interface{}
	SetDtsInstanceId(v string) *ModifyDtsJobRequest
	GetDtsInstanceId() *string
	SetDtsJobId(v string) *ModifyDtsJobRequest
	GetDtsJobId() *string
	SetEtlOperatorColumnReference(v string) *ModifyDtsJobRequest
	GetEtlOperatorColumnReference() *string
	SetFileOssUrl(v string) *ModifyDtsJobRequest
	GetFileOssUrl() *string
	SetFilterTableName(v string) *ModifyDtsJobRequest
	GetFilterTableName() *string
	SetModifyTypeEnum(v string) *ModifyDtsJobRequest
	GetModifyTypeEnum() *string
	SetNeedRestart(v bool) *ModifyDtsJobRequest
	GetNeedRestart() *bool
	SetOnlineDdlShadowTableRule(v string) *ModifyDtsJobRequest
	GetOnlineDdlShadowTableRule() *string
	SetOnlineDdlTrashTableRule(v string) *ModifyDtsJobRequest
	GetOnlineDdlTrashTableRule() *string
	SetRegionId(v string) *ModifyDtsJobRequest
	GetRegionId() *string
	SetReserved(v string) *ModifyDtsJobRequest
	GetReserved() *string
	SetResourceGroupId(v string) *ModifyDtsJobRequest
	GetResourceGroupId() *string
	SetSqlparserDmsOriginalDdl(v bool) *ModifyDtsJobRequest
	GetSqlparserDmsOriginalDdl() *bool
	SetSqlparserGhostOriginalDdl(v bool) *ModifyDtsJobRequest
	GetSqlparserGhostOriginalDdl() *bool
	SetStructureInitialization(v bool) *ModifyDtsJobRequest
	GetStructureInitialization() *bool
	SetSynchronizationDirection(v string) *ModifyDtsJobRequest
	GetSynchronizationDirection() *string
	SetWhitelistDmsOnlineDdlEnable(v bool) *ModifyDtsJobRequest
	GetWhitelistDmsOnlineDdlEnable() *bool
	SetWhitelistGhostOnlineDdlEnable(v bool) *ModifyDtsJobRequest
	GetWhitelistGhostOnlineDdlEnable() *bool
	SetZeroEtlJob(v bool) *ModifyDtsJobRequest
	GetZeroEtlJob() *bool
}

type ModifyDtsJobRequest struct {
	// Ensures the idempotence of the request. You can generate a parameter value from your client to ensure that the value is unique across different requests. **ClientToken*	- supports only ASCII characters and can be up to 64 characters in length.
	//
	// example:
	//
	// 0c593ea1-3bea-11e9-b96b-88e9fe63****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform full data migration or initial full data synchronization. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	DataInitialization *bool `json:"DataInitialization,omitempty" xml:"DataInitialization,omitempty"`
	// Specifies whether to perform incremental data migration or synchronization. Valid values:
	//
	// - **false**: No.
	//
	// - **true**: Yes.
	//
	// example:
	//
	// true
	DataSynchronization *bool `json:"DataSynchronization,omitempty" xml:"DataSynchronization,omitempty"`
	// The modified synchronization objects. The value is a JSON string. For more information about the definition, see [Objects for data migration, synchronization, and change tracking](https://help.aliyun.com/document_detail/209545.html).
	//
	// - The original DbList is overwritten by the new DbList. Make sure that the new DbList contains all the objects to be synchronized. Otherwise, synchronization objects may be lost. Proceed with caution.
	//
	// - We recommend that you call the [DescribeDtsJobDetail](https://help.aliyun.com/document_detail/208925.html) operation to query the current synchronization objects in advance, and then specify the modified synchronization objects based on your business requirements. For example, if the current objects are Table A and Table B, and you want to add Table C, you must specify Table A, Table B, and Table C in this parameter.
	//
	// - The DbList parameter supports up to 1 MB of data.
	//
	// - If the DbList contains filter conditions, the total length of the DbList, including the filter conditions, can be up to 1 MB.
	//
	// - For distributed tasks, such as data migration or synchronization tasks whose source is PolarDB-X 1.0, the DbList is split based on physical table shards to generate multiple subtasks. The DbList of each subtask supports up to 1 MB of data.
	//
	// example:
	//
	// {"dtstest":{"name":"dtstest","all":true}}
	DbList map[string]interface{} `json:"DbList,omitempty" xml:"DbList,omitempty"`
	// The instance ID of the data synchronization instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// dtsbi6e22ay243****
	DtsInstanceId *string `json:"DtsInstanceId,omitempty" xml:"DtsInstanceId,omitempty"`
	// The ID of the synchronization task. You can call the [DescribeDtsJobs](https://help.aliyun.com/document_detail/209702.html) operation to query the task ID.
	//
	// example:
	//
	// fpx1149rw7p***
	DtsJobId *string `json:"DtsJobId,omitempty" xml:"DtsJobId,omitempty"`
	// The ETL operator column reference. This is a dedicated field for T+1 business scenarios.
	//
	// example:
	//
	// {
	//
	//   "configKeyMap": [
	//
	//     {
	//
	//       "moduleCode": "03",
	//
	//       "etlOperatorColumnReference": "etlOperatorColumnReference",
	//
	//       "etlOperatorSetting": "etlOperatorSetting"
	//
	//     },
	//
	//     {
	//
	//       "moduleCode": "07",
	//
	//       "etlOperatorColumnReference": "etlOperatorColumnReference",
	//
	//       "etlOperatorSetting": "etlOperatorSetting"
	//
	//     }
	//
	//   ],
	//
	//   "amp.increment.replicator.compare.all.columns.enable": false,
	//
	//   "srcNetType": "VPC",
	//
	//   "etlOperatorColumnReference": {
	//
	//     "MODIFY_TIME": [
	//
	//       {
	//
	//         "datasynchron.test_timing_user_000": "user_create_date"
	//
	//       },
	//
	//       {
	//
	//         "datasynchron.test_timing_user_001": "user_create_date"
	//
	//       },
	//
	//       {
	//
	//         "datasynchron.test_timing_user_002": "user_create_date"
	//
	//       },
	//
	//       {
	//
	//         "datasynchron.test_timing_user_003": "user_create_date"
	//
	//       }
	//
	//     ]
	//
	//   },
	//
	//   "destNetType": "VPC",
	//
	//   "originalSrcDbInst": "sg-sit-db2-primary.mysql.polardb.rds.aliyuncs.com",
	//
	//   "etlOperatorSetting": "adb_time_travel",
	//
	//   "sjobUseJobTask": "1",
	//
	//   "srcVpcNetMappingInst": "172.19.XXX.XXX:4261",
	//
	//   "destVpcNetMappingInst": "172.19.XXX.XXX:4260",
	//
	//   "useJobTask": "1"
	//
	// }
	EtlOperatorColumnReference *string `json:"EtlOperatorColumnReference,omitempty" xml:"EtlOperatorColumnReference,omitempty"`
	// The OSS URL of the synchronization file.
	//
	// example:
	//
	// http://db-list-os-file.oss-cn-shanghai.aliyuncs.com/8e42_12185******43989_************
	FileOssUrl *string `json:"FileOssUrl,omitempty" xml:"FileOssUrl,omitempty"`
	// The name of the table to be filtered.
	//
	// example:
	//
	// testtable
	FilterTableName *string `json:"FilterTableName,omitempty" xml:"FilterTableName,omitempty"`
	// Specifies the method to modify the synchronization task. If you do not specify this parameter, the synchronization objects are modified by default. If you set this parameter to UPDATE_RESERVED, the reserved parameters are modified.
	//
	// example:
	//
	// UPDATE_RESERVED
	ModifyTypeEnum *string `json:"ModifyTypeEnum,omitempty" xml:"ModifyTypeEnum,omitempty"`
	// Specifies whether to restart the task immediately after the modification. Default value: false. A value of true indicates that the task is restarted immediately after the modification. This is allowed only when the task is in the running state.
	//
	// example:
	//
	// false
	NeedRestart *bool `json:"NeedRestart,omitempty" xml:"NeedRestart,omitempty"`
	// The regular expression used to identify shadow temporary tables. The value must be a valid Java regular expression, cannot be empty, and can be up to 256 characters in length.
	//
	// example:
	//
	// ^#[a-zA-Z0-9_]+$
	OnlineDdlShadowTableRule *string `json:"OnlineDdlShadowTableRule,omitempty" xml:"OnlineDdlShadowTableRule,omitempty"`
	// The regular expression used to identify trash temporary tables. The validation rules are the same as those for the OnlineDdlShadowTableRule parameter.
	//
	// example:
	//
	// ^#[a-zA-Z0-9_]+$
	OnlineDdlTrashTableRule *string `json:"OnlineDdlTrashTableRule,omitempty" xml:"OnlineDdlTrashTableRule,omitempty"`
	// The region where the instance resides. For more information, see [Supported regions](https://help.aliyun.com/document_detail/141033.html).
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The reserved parameters of DTS. The update method is addition rather than overwrite. The format is a MAP JSON string. You can specify this parameter to implement special requirements, such as whether to automatically start the precheck. The usage is similar to the Reserve parameter. For more information, see [Reserve parameter description](https://help.aliyun.com/document_detail/273111.html).
	//
	// example:
	//
	// {"definer": false,"syncArchitecture": "oneway","whitelist.dms.online.ddl.enable": false,"destSSL": "0","triggerMode": "manual","sqlparser.dms.original.ddl": true,"whitelist.ghost.online.ddl.enable": false,"privilegeMigration": false,"maxRetryTime": 43200,"srcSSL": "0","autoStartModulesAfterConfig": "none"}
	Reserved *string `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzawhxxc****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Specifies whether to enable the parsing of original DDL statements for DMS online DDL.
	//
	// example:
	//
	// false
	SqlparserDmsOriginalDdl *bool `json:"SqlparserDmsOriginalDdl,omitempty" xml:"SqlparserDmsOriginalDdl,omitempty"`
	// Specifies whether to enable the parsing of original DDL statements for gh-ost online DDL.
	//
	// example:
	//
	// false
	SqlparserGhostOriginalDdl *bool `json:"SqlparserGhostOriginalDdl,omitempty" xml:"SqlparserGhostOriginalDdl,omitempty"`
	// Specifies whether to perform schema migration or initial schema synchronization. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	StructureInitialization *bool `json:"StructureInitialization,omitempty" xml:"StructureInitialization,omitempty"`
	// Specifies the synchronization direction. Valid values:
	//
	// - **Forward**: Forward synchronization.
	//
	// - **Reverse**: Reverse synchronization.
	//
	// > - Default value: **Forward**.
	//
	// - This parameter is required only when the synchronization topology of the data synchronization instance is two-way synchronization.
	//
	// example:
	//
	// Forward
	SynchronizationDirection *string `json:"SynchronizationDirection,omitempty" xml:"SynchronizationDirection,omitempty"`
	// Specifies whether to enable the whitelist for DMS online DDL.
	//
	// example:
	//
	// false
	WhitelistDmsOnlineDdlEnable *bool `json:"WhitelistDmsOnlineDdlEnable,omitempty" xml:"WhitelistDmsOnlineDdlEnable,omitempty"`
	// Specifies whether to enable the whitelist for gh-ost online DDL.
	//
	// example:
	//
	// false
	WhitelistGhostOnlineDdlEnable *bool `json:"WhitelistGhostOnlineDdlEnable,omitempty" xml:"WhitelistGhostOnlineDdlEnable,omitempty"`
	// Specifies whether the node is a seamless integration (Zero-ETL) node. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// false
	ZeroEtlJob *bool `json:"ZeroEtlJob,omitempty" xml:"ZeroEtlJob,omitempty"`
}

func (s ModifyDtsJobRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDtsJobRequest) GoString() string {
	return s.String()
}

func (s *ModifyDtsJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDtsJobRequest) GetDataInitialization() *bool {
	return s.DataInitialization
}

func (s *ModifyDtsJobRequest) GetDataSynchronization() *bool {
	return s.DataSynchronization
}

func (s *ModifyDtsJobRequest) GetDbList() map[string]interface{} {
	return s.DbList
}

func (s *ModifyDtsJobRequest) GetDtsInstanceId() *string {
	return s.DtsInstanceId
}

func (s *ModifyDtsJobRequest) GetDtsJobId() *string {
	return s.DtsJobId
}

func (s *ModifyDtsJobRequest) GetEtlOperatorColumnReference() *string {
	return s.EtlOperatorColumnReference
}

func (s *ModifyDtsJobRequest) GetFileOssUrl() *string {
	return s.FileOssUrl
}

func (s *ModifyDtsJobRequest) GetFilterTableName() *string {
	return s.FilterTableName
}

func (s *ModifyDtsJobRequest) GetModifyTypeEnum() *string {
	return s.ModifyTypeEnum
}

func (s *ModifyDtsJobRequest) GetNeedRestart() *bool {
	return s.NeedRestart
}

func (s *ModifyDtsJobRequest) GetOnlineDdlShadowTableRule() *string {
	return s.OnlineDdlShadowTableRule
}

func (s *ModifyDtsJobRequest) GetOnlineDdlTrashTableRule() *string {
	return s.OnlineDdlTrashTableRule
}

func (s *ModifyDtsJobRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDtsJobRequest) GetReserved() *string {
	return s.Reserved
}

func (s *ModifyDtsJobRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyDtsJobRequest) GetSqlparserDmsOriginalDdl() *bool {
	return s.SqlparserDmsOriginalDdl
}

func (s *ModifyDtsJobRequest) GetSqlparserGhostOriginalDdl() *bool {
	return s.SqlparserGhostOriginalDdl
}

func (s *ModifyDtsJobRequest) GetStructureInitialization() *bool {
	return s.StructureInitialization
}

func (s *ModifyDtsJobRequest) GetSynchronizationDirection() *string {
	return s.SynchronizationDirection
}

func (s *ModifyDtsJobRequest) GetWhitelistDmsOnlineDdlEnable() *bool {
	return s.WhitelistDmsOnlineDdlEnable
}

func (s *ModifyDtsJobRequest) GetWhitelistGhostOnlineDdlEnable() *bool {
	return s.WhitelistGhostOnlineDdlEnable
}

func (s *ModifyDtsJobRequest) GetZeroEtlJob() *bool {
	return s.ZeroEtlJob
}

func (s *ModifyDtsJobRequest) SetClientToken(v string) *ModifyDtsJobRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDtsJobRequest) SetDataInitialization(v bool) *ModifyDtsJobRequest {
	s.DataInitialization = &v
	return s
}

func (s *ModifyDtsJobRequest) SetDataSynchronization(v bool) *ModifyDtsJobRequest {
	s.DataSynchronization = &v
	return s
}

func (s *ModifyDtsJobRequest) SetDbList(v map[string]interface{}) *ModifyDtsJobRequest {
	s.DbList = v
	return s
}

func (s *ModifyDtsJobRequest) SetDtsInstanceId(v string) *ModifyDtsJobRequest {
	s.DtsInstanceId = &v
	return s
}

func (s *ModifyDtsJobRequest) SetDtsJobId(v string) *ModifyDtsJobRequest {
	s.DtsJobId = &v
	return s
}

func (s *ModifyDtsJobRequest) SetEtlOperatorColumnReference(v string) *ModifyDtsJobRequest {
	s.EtlOperatorColumnReference = &v
	return s
}

func (s *ModifyDtsJobRequest) SetFileOssUrl(v string) *ModifyDtsJobRequest {
	s.FileOssUrl = &v
	return s
}

func (s *ModifyDtsJobRequest) SetFilterTableName(v string) *ModifyDtsJobRequest {
	s.FilterTableName = &v
	return s
}

func (s *ModifyDtsJobRequest) SetModifyTypeEnum(v string) *ModifyDtsJobRequest {
	s.ModifyTypeEnum = &v
	return s
}

func (s *ModifyDtsJobRequest) SetNeedRestart(v bool) *ModifyDtsJobRequest {
	s.NeedRestart = &v
	return s
}

func (s *ModifyDtsJobRequest) SetOnlineDdlShadowTableRule(v string) *ModifyDtsJobRequest {
	s.OnlineDdlShadowTableRule = &v
	return s
}

func (s *ModifyDtsJobRequest) SetOnlineDdlTrashTableRule(v string) *ModifyDtsJobRequest {
	s.OnlineDdlTrashTableRule = &v
	return s
}

func (s *ModifyDtsJobRequest) SetRegionId(v string) *ModifyDtsJobRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDtsJobRequest) SetReserved(v string) *ModifyDtsJobRequest {
	s.Reserved = &v
	return s
}

func (s *ModifyDtsJobRequest) SetResourceGroupId(v string) *ModifyDtsJobRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyDtsJobRequest) SetSqlparserDmsOriginalDdl(v bool) *ModifyDtsJobRequest {
	s.SqlparserDmsOriginalDdl = &v
	return s
}

func (s *ModifyDtsJobRequest) SetSqlparserGhostOriginalDdl(v bool) *ModifyDtsJobRequest {
	s.SqlparserGhostOriginalDdl = &v
	return s
}

func (s *ModifyDtsJobRequest) SetStructureInitialization(v bool) *ModifyDtsJobRequest {
	s.StructureInitialization = &v
	return s
}

func (s *ModifyDtsJobRequest) SetSynchronizationDirection(v string) *ModifyDtsJobRequest {
	s.SynchronizationDirection = &v
	return s
}

func (s *ModifyDtsJobRequest) SetWhitelistDmsOnlineDdlEnable(v bool) *ModifyDtsJobRequest {
	s.WhitelistDmsOnlineDdlEnable = &v
	return s
}

func (s *ModifyDtsJobRequest) SetWhitelistGhostOnlineDdlEnable(v bool) *ModifyDtsJobRequest {
	s.WhitelistGhostOnlineDdlEnable = &v
	return s
}

func (s *ModifyDtsJobRequest) SetZeroEtlJob(v bool) *ModifyDtsJobRequest {
	s.ZeroEtlJob = &v
	return s
}

func (s *ModifyDtsJobRequest) Validate() error {
	return dara.Validate(s)
}
