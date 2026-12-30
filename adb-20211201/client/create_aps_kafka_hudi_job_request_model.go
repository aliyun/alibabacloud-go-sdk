// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateApsKafkaHudiJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcrossRole(v string) *CreateApsKafkaHudiJobRequest
	GetAcrossRole() *string
	SetAcrossUid(v string) *CreateApsKafkaHudiJobRequest
	GetAcrossUid() *string
	SetAdvancedConfig(v string) *CreateApsKafkaHudiJobRequest
	GetAdvancedConfig() *string
	SetColumns(v []*CreateApsKafkaHudiJobRequestColumns) *CreateApsKafkaHudiJobRequest
	GetColumns() []*CreateApsKafkaHudiJobRequestColumns
	SetDBClusterId(v string) *CreateApsKafkaHudiJobRequest
	GetDBClusterId() *string
	SetDataFormatType(v string) *CreateApsKafkaHudiJobRequest
	GetDataFormatType() *string
	SetDataOutputFormat(v string) *CreateApsKafkaHudiJobRequest
	GetDataOutputFormat() *string
	SetDatasourceId(v int64) *CreateApsKafkaHudiJobRequest
	GetDatasourceId() *int64
	SetDbName(v string) *CreateApsKafkaHudiJobRequest
	GetDbName() *string
	SetFullComputeUnit(v string) *CreateApsKafkaHudiJobRequest
	GetFullComputeUnit() *string
	SetHudiAdvancedConfig(v string) *CreateApsKafkaHudiJobRequest
	GetHudiAdvancedConfig() *string
	SetIncrementalComputeUnit(v string) *CreateApsKafkaHudiJobRequest
	GetIncrementalComputeUnit() *string
	SetJsonParseLevel(v int32) *CreateApsKafkaHudiJobRequest
	GetJsonParseLevel() *int32
	SetKafkaClusterId(v string) *CreateApsKafkaHudiJobRequest
	GetKafkaClusterId() *string
	SetKafkaTopic(v string) *CreateApsKafkaHudiJobRequest
	GetKafkaTopic() *string
	SetLakehouseId(v int64) *CreateApsKafkaHudiJobRequest
	GetLakehouseId() *int64
	SetMaxOffsetsPerTrigger(v int64) *CreateApsKafkaHudiJobRequest
	GetMaxOffsetsPerTrigger() *int64
	SetOssLocation(v string) *CreateApsKafkaHudiJobRequest
	GetOssLocation() *string
	SetOutputFormat(v string) *CreateApsKafkaHudiJobRequest
	GetOutputFormat() *string
	SetPartitionSpecs(v []map[string]interface{}) *CreateApsKafkaHudiJobRequest
	GetPartitionSpecs() []map[string]interface{}
	SetPrimaryKeyDefinition(v string) *CreateApsKafkaHudiJobRequest
	GetPrimaryKeyDefinition() *string
	SetRegionId(v string) *CreateApsKafkaHudiJobRequest
	GetRegionId() *string
	SetResourceGroup(v string) *CreateApsKafkaHudiJobRequest
	GetResourceGroup() *string
	SetSourceRegionId(v string) *CreateApsKafkaHudiJobRequest
	GetSourceRegionId() *string
	SetStartingOffsets(v string) *CreateApsKafkaHudiJobRequest
	GetStartingOffsets() *string
	SetTableName(v string) *CreateApsKafkaHudiJobRequest
	GetTableName() *string
	SetTargetGenerateRule(v string) *CreateApsKafkaHudiJobRequest
	GetTargetGenerateRule() *string
	SetTargetType(v string) *CreateApsKafkaHudiJobRequest
	GetTargetType() *string
	SetWorkloadName(v string) *CreateApsKafkaHudiJobRequest
	GetWorkloadName() *string
}

type CreateApsKafkaHudiJobRequest struct {
	// The RAM role whose trusted entity is an Alibaba Cloud account. For more information about how to create a RAM role, see Create a RAM role for a trusted Alibaba Cloud account.
	//
	// The Alibaba Cloud account to which AnalyticDB for MySQL belongs must be configured as a trusted account for the Alibaba Cloud account to which the Kafka instance belongs in the RAM role.
	//
	// example:
	//
	// aps
	AcrossRole *string `json:"AcrossRole,omitempty" xml:"AcrossRole,omitempty"`
	// The ID of the Alibaba Cloud account to which the source Kafka instance belongs.
	//
	// example:
	//
	// 123************
	AcrossUid *string `json:"AcrossUid,omitempty" xml:"AcrossUid,omitempty"`
	// The advanced configurations.
	//
	// example:
	//
	// test.adv.config=value
	AdvancedConfig *string `json:"AdvancedConfig,omitempty" xml:"AdvancedConfig,omitempty"`
	// The column information.
	//
	// This parameter is required.
	Columns []*CreateApsKafkaHudiJobRequestColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The cluster ID.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the IDs of all AnalyticDB for MySQL Data Lakehouse Edition (3.0) clusters in the specified region.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp11q28kvl688****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The Kafka message type. Valid values: json, general_canal_json, mongo_canal_json, dataworks_json, and shareplex_json.
	//
	// example:
	//
	// json
	DataFormatType *string `json:"DataFormatType,omitempty" xml:"DataFormatType,omitempty"`
	// The data output format. Valid values:
	//
	// Single: The source data is a single-line JSON record.
	//
	// Multi: The source data is a JSON array. A single JSON record must be output.
	//
	// example:
	//
	// Single
	DataOutputFormat *string `json:"DataOutputFormat,omitempty" xml:"DataOutputFormat,omitempty"`
	// The data source ID.
	//
	// example:
	//
	// 1
	DatasourceId *int64 `json:"DatasourceId,omitempty" xml:"DatasourceId,omitempty"`
	// The custom database name.
	//
	// This parameter is required.
	//
	// example:
	//
	// testDB
	DbName *string `json:"DbName,omitempty" xml:"DbName,omitempty"`
	// The full synchronization configurations.
	//
	// example:
	//
	// 2ACU
	FullComputeUnit *string `json:"FullComputeUnit,omitempty" xml:"FullComputeUnit,omitempty"`
	// The advanced Hudi configurations for the destination.
	//
	// example:
	//
	// hoodie.keep.min.commits=20
	HudiAdvancedConfig *string `json:"HudiAdvancedConfig,omitempty" xml:"HudiAdvancedConfig,omitempty"`
	// The incremental synchronization configurations.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2ACU
	IncrementalComputeUnit *string `json:"IncrementalComputeUnit,omitempty" xml:"IncrementalComputeUnit,omitempty"`
	// The JSON nesting parse level. Valid values:
	//
	// 0: does not parse the JSON data.
	//
	// 1: parses one level.
	//
	// 2: parses two levels.
	//
	// 3: parses three levels.
	//
	// 4: parses four levels.
	//
	// Default value: 1. For more information about the JSON nesting parse strategy, see JSON parse levels and schema field inference examples.
	//
	// example:
	//
	// 0
	JsonParseLevel *int32 `json:"JsonParseLevel,omitempty" xml:"JsonParseLevel,omitempty"`
	// Instance ID of the Kafka instance. You can obtain instance ID from the Kafka console.
	//
	// example:
	//
	// alikafka_pre-cn-aaa1a1aa1111
	KafkaClusterId *string `json:"KafkaClusterId,omitempty" xml:"KafkaClusterId,omitempty"`
	// The ID of the Kafka topic. You can obtain the ID from the Kafka console.
	//
	// example:
	//
	// test
	KafkaTopic *string `json:"KafkaTopic,omitempty" xml:"KafkaTopic,omitempty"`
	// The ID of the lakehouse.
	//
	// example:
	//
	// 123
	LakehouseId *int64 `json:"LakehouseId,omitempty" xml:"LakehouseId,omitempty"`
	// The maximum number of messages consumed per trigger.
	//
	// example:
	//
	// 50000
	MaxOffsetsPerTrigger *int64 `json:"MaxOffsetsPerTrigger,omitempty" xml:"MaxOffsetsPerTrigger,omitempty"`
	// The destination data lakehouse address, which is a complete OSS path.
	//
	// example:
	//
	// oss://test-xx-zzz/yyy/
	OssLocation *string `json:"OssLocation,omitempty" xml:"OssLocation,omitempty"`
	// The output data format.
	//
	// example:
	//
	// HUDI
	OutputFormat *string `json:"OutputFormat,omitempty" xml:"OutputFormat,omitempty"`
	// The partition information.
	//
	// if can be null:
	// true
	PartitionSpecs []map[string]interface{} `json:"PartitionSpecs,omitempty" xml:"PartitionSpecs,omitempty" type:"Repeated"`
	// The primary key settings, including the UUID strategy and the mapping strategy.
	//
	// UUID strategy: "Strategy": "uuid".
	//
	// Mapping strategy:
	//
	// "Strategy": "mapping",
	//
	// "Values":[
	//
	//  "f1",
	//
	//  "f2"
	//
	// ],
	//
	// "RecordVersionField": "xxx"
	//
	// RecordVersionField specifies the Hudi record version.
	//
	// example:
	//
	// "Strategy": "mapping"
	PrimaryKeyDefinition *string `json:"PrimaryKeyDefinition,omitempty" xml:"PrimaryKeyDefinition,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The name of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// aps
	ResourceGroup *string `json:"ResourceGroup,omitempty" xml:"ResourceGroup,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	SourceRegionId *string `json:"SourceRegionId,omitempty" xml:"SourceRegionId,omitempty"`
	// The starting consumption offset for Kafka. Valid values:
	//
	// begin_cursor: the earliest offset.
	//
	// end_cursor: the latest offset.
	//
	// timestamp: a specified timestamp.
	//
	// This parameter is required.
	//
	// example:
	//
	// begincursor
	StartingOffsets *string `json:"StartingOffsets,omitempty" xml:"StartingOffsets,omitempty"`
	// The custom table name.
	//
	// This parameter is required.
	//
	// example:
	//
	// testTB
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The destination generation rule.
	//
	// example:
	//
	// NEW
	TargetGenerateRule *string `json:"TargetGenerateRule,omitempty" xml:"TargetGenerateRule,omitempty"`
	// The destination type.
	//
	// example:
	//
	// OSS
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The name of the workload.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	WorkloadName *string `json:"WorkloadName,omitempty" xml:"WorkloadName,omitempty"`
}

func (s CreateApsKafkaHudiJobRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateApsKafkaHudiJobRequest) GoString() string {
	return s.String()
}

func (s *CreateApsKafkaHudiJobRequest) GetAcrossRole() *string {
	return s.AcrossRole
}

func (s *CreateApsKafkaHudiJobRequest) GetAcrossUid() *string {
	return s.AcrossUid
}

func (s *CreateApsKafkaHudiJobRequest) GetAdvancedConfig() *string {
	return s.AdvancedConfig
}

func (s *CreateApsKafkaHudiJobRequest) GetColumns() []*CreateApsKafkaHudiJobRequestColumns {
	return s.Columns
}

func (s *CreateApsKafkaHudiJobRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *CreateApsKafkaHudiJobRequest) GetDataFormatType() *string {
	return s.DataFormatType
}

func (s *CreateApsKafkaHudiJobRequest) GetDataOutputFormat() *string {
	return s.DataOutputFormat
}

func (s *CreateApsKafkaHudiJobRequest) GetDatasourceId() *int64 {
	return s.DatasourceId
}

func (s *CreateApsKafkaHudiJobRequest) GetDbName() *string {
	return s.DbName
}

func (s *CreateApsKafkaHudiJobRequest) GetFullComputeUnit() *string {
	return s.FullComputeUnit
}

func (s *CreateApsKafkaHudiJobRequest) GetHudiAdvancedConfig() *string {
	return s.HudiAdvancedConfig
}

func (s *CreateApsKafkaHudiJobRequest) GetIncrementalComputeUnit() *string {
	return s.IncrementalComputeUnit
}

func (s *CreateApsKafkaHudiJobRequest) GetJsonParseLevel() *int32 {
	return s.JsonParseLevel
}

func (s *CreateApsKafkaHudiJobRequest) GetKafkaClusterId() *string {
	return s.KafkaClusterId
}

func (s *CreateApsKafkaHudiJobRequest) GetKafkaTopic() *string {
	return s.KafkaTopic
}

func (s *CreateApsKafkaHudiJobRequest) GetLakehouseId() *int64 {
	return s.LakehouseId
}

func (s *CreateApsKafkaHudiJobRequest) GetMaxOffsetsPerTrigger() *int64 {
	return s.MaxOffsetsPerTrigger
}

func (s *CreateApsKafkaHudiJobRequest) GetOssLocation() *string {
	return s.OssLocation
}

func (s *CreateApsKafkaHudiJobRequest) GetOutputFormat() *string {
	return s.OutputFormat
}

func (s *CreateApsKafkaHudiJobRequest) GetPartitionSpecs() []map[string]interface{} {
	return s.PartitionSpecs
}

func (s *CreateApsKafkaHudiJobRequest) GetPrimaryKeyDefinition() *string {
	return s.PrimaryKeyDefinition
}

func (s *CreateApsKafkaHudiJobRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateApsKafkaHudiJobRequest) GetResourceGroup() *string {
	return s.ResourceGroup
}

func (s *CreateApsKafkaHudiJobRequest) GetSourceRegionId() *string {
	return s.SourceRegionId
}

func (s *CreateApsKafkaHudiJobRequest) GetStartingOffsets() *string {
	return s.StartingOffsets
}

func (s *CreateApsKafkaHudiJobRequest) GetTableName() *string {
	return s.TableName
}

func (s *CreateApsKafkaHudiJobRequest) GetTargetGenerateRule() *string {
	return s.TargetGenerateRule
}

func (s *CreateApsKafkaHudiJobRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *CreateApsKafkaHudiJobRequest) GetWorkloadName() *string {
	return s.WorkloadName
}

func (s *CreateApsKafkaHudiJobRequest) SetAcrossRole(v string) *CreateApsKafkaHudiJobRequest {
	s.AcrossRole = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetAcrossUid(v string) *CreateApsKafkaHudiJobRequest {
	s.AcrossUid = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetAdvancedConfig(v string) *CreateApsKafkaHudiJobRequest {
	s.AdvancedConfig = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetColumns(v []*CreateApsKafkaHudiJobRequestColumns) *CreateApsKafkaHudiJobRequest {
	s.Columns = v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetDBClusterId(v string) *CreateApsKafkaHudiJobRequest {
	s.DBClusterId = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetDataFormatType(v string) *CreateApsKafkaHudiJobRequest {
	s.DataFormatType = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetDataOutputFormat(v string) *CreateApsKafkaHudiJobRequest {
	s.DataOutputFormat = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetDatasourceId(v int64) *CreateApsKafkaHudiJobRequest {
	s.DatasourceId = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetDbName(v string) *CreateApsKafkaHudiJobRequest {
	s.DbName = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetFullComputeUnit(v string) *CreateApsKafkaHudiJobRequest {
	s.FullComputeUnit = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetHudiAdvancedConfig(v string) *CreateApsKafkaHudiJobRequest {
	s.HudiAdvancedConfig = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetIncrementalComputeUnit(v string) *CreateApsKafkaHudiJobRequest {
	s.IncrementalComputeUnit = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetJsonParseLevel(v int32) *CreateApsKafkaHudiJobRequest {
	s.JsonParseLevel = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetKafkaClusterId(v string) *CreateApsKafkaHudiJobRequest {
	s.KafkaClusterId = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetKafkaTopic(v string) *CreateApsKafkaHudiJobRequest {
	s.KafkaTopic = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetLakehouseId(v int64) *CreateApsKafkaHudiJobRequest {
	s.LakehouseId = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetMaxOffsetsPerTrigger(v int64) *CreateApsKafkaHudiJobRequest {
	s.MaxOffsetsPerTrigger = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetOssLocation(v string) *CreateApsKafkaHudiJobRequest {
	s.OssLocation = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetOutputFormat(v string) *CreateApsKafkaHudiJobRequest {
	s.OutputFormat = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetPartitionSpecs(v []map[string]interface{}) *CreateApsKafkaHudiJobRequest {
	s.PartitionSpecs = v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetPrimaryKeyDefinition(v string) *CreateApsKafkaHudiJobRequest {
	s.PrimaryKeyDefinition = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetRegionId(v string) *CreateApsKafkaHudiJobRequest {
	s.RegionId = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetResourceGroup(v string) *CreateApsKafkaHudiJobRequest {
	s.ResourceGroup = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetSourceRegionId(v string) *CreateApsKafkaHudiJobRequest {
	s.SourceRegionId = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetStartingOffsets(v string) *CreateApsKafkaHudiJobRequest {
	s.StartingOffsets = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetTableName(v string) *CreateApsKafkaHudiJobRequest {
	s.TableName = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetTargetGenerateRule(v string) *CreateApsKafkaHudiJobRequest {
	s.TargetGenerateRule = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetTargetType(v string) *CreateApsKafkaHudiJobRequest {
	s.TargetType = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) SetWorkloadName(v string) *CreateApsKafkaHudiJobRequest {
	s.WorkloadName = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequest) Validate() error {
	if s.Columns != nil {
		for _, item := range s.Columns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateApsKafkaHudiJobRequestColumns struct {
	// The name of the destination field.
	//
	// example:
	//
	// b
	MapName *string `json:"MapName,omitempty" xml:"MapName,omitempty"`
	// The data type of the destination field.
	//
	// example:
	//
	// string
	MapType *string `json:"MapType,omitempty" xml:"MapType,omitempty"`
	// The name of the source field.
	//
	// example:
	//
	// a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The data type of the source field.
	//
	// example:
	//
	// string
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateApsKafkaHudiJobRequestColumns) String() string {
	return dara.Prettify(s)
}

func (s CreateApsKafkaHudiJobRequestColumns) GoString() string {
	return s.String()
}

func (s *CreateApsKafkaHudiJobRequestColumns) GetMapName() *string {
	return s.MapName
}

func (s *CreateApsKafkaHudiJobRequestColumns) GetMapType() *string {
	return s.MapType
}

func (s *CreateApsKafkaHudiJobRequestColumns) GetName() *string {
	return s.Name
}

func (s *CreateApsKafkaHudiJobRequestColumns) GetType() *string {
	return s.Type
}

func (s *CreateApsKafkaHudiJobRequestColumns) SetMapName(v string) *CreateApsKafkaHudiJobRequestColumns {
	s.MapName = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequestColumns) SetMapType(v string) *CreateApsKafkaHudiJobRequestColumns {
	s.MapType = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequestColumns) SetName(v string) *CreateApsKafkaHudiJobRequestColumns {
	s.Name = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequestColumns) SetType(v string) *CreateApsKafkaHudiJobRequestColumns {
	s.Type = &v
	return s
}

func (s *CreateApsKafkaHudiJobRequestColumns) Validate() error {
	return dara.Validate(s)
}
