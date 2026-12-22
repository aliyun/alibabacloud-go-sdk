// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSummaryTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetSummaryTableResponseBody
	GetCode() *string
	SetData(v *GetSummaryTableResponseBodyData) *GetSummaryTableResponseBody
	GetData() *GetSummaryTableResponseBodyData
	SetHttpStatusCode(v int32) *GetSummaryTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetSummaryTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetSummaryTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetSummaryTableResponseBody
	GetSuccess() *bool
}

type GetSummaryTableResponseBody struct {
	// The result code of the request. If the request fails, use this code together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The basic information, granularity, and field structure of the specified aggregate table.
	Data *GetSummaryTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the current request. The success of the business operation is determined by the Success field and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The description of the request result. If the request fails, use this message together with Code and RequestId to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the current request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the current request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetSummaryTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSummaryTableResponseBody) GoString() string {
	return s.String()
}

func (s *GetSummaryTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSummaryTableResponseBody) GetData() *GetSummaryTableResponseBodyData {
	return s.Data
}

func (s *GetSummaryTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetSummaryTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSummaryTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSummaryTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetSummaryTableResponseBody) SetCode(v string) *GetSummaryTableResponseBody {
	s.Code = &v
	return s
}

func (s *GetSummaryTableResponseBody) SetData(v *GetSummaryTableResponseBodyData) *GetSummaryTableResponseBody {
	s.Data = v
	return s
}

func (s *GetSummaryTableResponseBody) SetHttpStatusCode(v int32) *GetSummaryTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetSummaryTableResponseBody) SetMessage(v string) *GetSummaryTableResponseBody {
	s.Message = &v
	return s
}

func (s *GetSummaryTableResponseBody) SetRequestId(v string) *GetSummaryTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSummaryTableResponseBody) SetSuccess(v bool) *GetSummaryTableResponseBody {
	s.Success = &v
	return s
}

func (s *GetSummaryTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSummaryTableResponseBodyData struct {
	// The ID of the business unit to which the aggregate table belongs. Use this value when calling GetSummaryTable.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The business description of the aggregate table.
	//
	// example:
	//
	// Daily aggregation of derived metrics for the joint debugging object
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The development status of the aggregate table. Valid values: DRAFT (draft), DEVELOPING (developing), and SUBMITTED (submitted).
	//
	// example:
	//
	// SUBMITTED
	DevStatus *string `json:"DevStatus,omitempty" xml:"DevStatus,omitempty"`
	// The array of dimension table IDs that make up the statistical granularity.
	DimIds []*int64 `json:"DimIds,omitempty" xml:"DimIds,omitempty" type:"Repeated"`
	// The Chinese name of the aggregate table.
	//
	// example:
	//
	// 联调对象c21c3ac0an_天_汇总表_天
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The Chinese name of the statistical granularity.
	//
	// example:
	//
	// 联调对象c21c3ac0an_天
	GranularityDisplayName *string `json:"GranularityDisplayName,omitempty" xml:"GranularityDisplayName,omitempty"`
	// The ID of the statistical granularity. You can use this ID to identify aggregate tables of the same granularity. Do not use it as a ModelId.
	//
	// example:
	//
	// 223551
	GranularityId *int64 `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// The English name of the statistical granularity.
	//
	// example:
	//
	// c21c3ac0aon_df
	GranularityName *string `json:"GranularityName,omitempty" xml:"GranularityName,omitempty"`
	// The ID of the aggregate table. You can use this ID together with BizUnitId and Env to query details, or use it with ProjectId when taking the table offline or deleting it.
	//
	// example:
	//
	// 223553
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The lifecycle settings of the aggregate table. This field is empty if not configured.
	//
	// example:
	//
	// 36000
	ModelLifecycle *int32 `json:"ModelLifecycle,omitempty" xml:"ModelLifecycle,omitempty"`
	// The English name of the aggregate table.
	//
	// example:
	//
	// dws_c21c3ac0aon
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of partition fields. For the time partition type, see TimePartitionType.
	Partitions []*GetSummaryTableResponseBodyDataPartitions `json:"Partitions,omitempty" xml:"Partitions,omitempty" type:"Repeated"`
	// The period type of the aggregate table. Valid values: DAY (day), HOUR (hour), and MINUTE (minute).
	//
	// example:
	//
	// DAY
	PeriodType *string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// The physical columns and source mappings of the current aggregate table.
	PhysicalColumns []*GetSummaryTableResponseBodyDataPhysicalColumns `json:"PhysicalColumns,omitempty" xml:"PhysicalColumns,omitempty" type:"Repeated"`
	// The list of primary key fields of the aggregate table. The field order is identified by Sequence.
	PrimaryKeys []*GetSummaryTableResponseBodyDataPrimaryKeys `json:"PrimaryKeys,omitempty" xml:"PrimaryKeys,omitempty" type:"Repeated"`
	// The ID of the project to which the aggregate table belongs. Use this value when calling OfflineSummaryTable, DeleteSummaryTable, and the subsequent GetModelAsyncResult.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetSummaryTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetSummaryTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetSummaryTableResponseBodyData) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetSummaryTableResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetSummaryTableResponseBodyData) GetDevStatus() *string {
	return s.DevStatus
}

func (s *GetSummaryTableResponseBodyData) GetDimIds() []*int64 {
	return s.DimIds
}

func (s *GetSummaryTableResponseBodyData) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetSummaryTableResponseBodyData) GetGranularityDisplayName() *string {
	return s.GranularityDisplayName
}

func (s *GetSummaryTableResponseBodyData) GetGranularityId() *int64 {
	return s.GranularityId
}

func (s *GetSummaryTableResponseBodyData) GetGranularityName() *string {
	return s.GranularityName
}

func (s *GetSummaryTableResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetSummaryTableResponseBodyData) GetModelLifecycle() *int32 {
	return s.ModelLifecycle
}

func (s *GetSummaryTableResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetSummaryTableResponseBodyData) GetPartitions() []*GetSummaryTableResponseBodyDataPartitions {
	return s.Partitions
}

func (s *GetSummaryTableResponseBodyData) GetPeriodType() *string {
	return s.PeriodType
}

func (s *GetSummaryTableResponseBodyData) GetPhysicalColumns() []*GetSummaryTableResponseBodyDataPhysicalColumns {
	return s.PhysicalColumns
}

func (s *GetSummaryTableResponseBodyData) GetPrimaryKeys() []*GetSummaryTableResponseBodyDataPrimaryKeys {
	return s.PrimaryKeys
}

func (s *GetSummaryTableResponseBodyData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetSummaryTableResponseBodyData) SetBizUnitId(v int64) *GetSummaryTableResponseBodyData {
	s.BizUnitId = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetDescription(v string) *GetSummaryTableResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetDevStatus(v string) *GetSummaryTableResponseBodyData {
	s.DevStatus = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetDimIds(v []*int64) *GetSummaryTableResponseBodyData {
	s.DimIds = v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetDisplayName(v string) *GetSummaryTableResponseBodyData {
	s.DisplayName = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetGranularityDisplayName(v string) *GetSummaryTableResponseBodyData {
	s.GranularityDisplayName = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetGranularityId(v int64) *GetSummaryTableResponseBodyData {
	s.GranularityId = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetGranularityName(v string) *GetSummaryTableResponseBodyData {
	s.GranularityName = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetModelId(v int64) *GetSummaryTableResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetModelLifecycle(v int32) *GetSummaryTableResponseBodyData {
	s.ModelLifecycle = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetName(v string) *GetSummaryTableResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetPartitions(v []*GetSummaryTableResponseBodyDataPartitions) *GetSummaryTableResponseBodyData {
	s.Partitions = v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetPeriodType(v string) *GetSummaryTableResponseBodyData {
	s.PeriodType = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetPhysicalColumns(v []*GetSummaryTableResponseBodyDataPhysicalColumns) *GetSummaryTableResponseBodyData {
	s.PhysicalColumns = v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetPrimaryKeys(v []*GetSummaryTableResponseBodyDataPrimaryKeys) *GetSummaryTableResponseBodyData {
	s.PrimaryKeys = v
	return s
}

func (s *GetSummaryTableResponseBodyData) SetProjectId(v int64) *GetSummaryTableResponseBodyData {
	s.ProjectId = &v
	return s
}

func (s *GetSummaryTableResponseBodyData) Validate() error {
	if s.Partitions != nil {
		for _, item := range s.Partitions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PhysicalColumns != nil {
		for _, item := range s.PhysicalColumns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PrimaryKeys != nil {
		for _, item := range s.PrimaryKeys {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSummaryTableResponseBodyDataPartitions struct {
	// The ID of the logical field, which is used to identify a primary key or partition field.
	//
	// example:
	//
	// 223554
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The data type of the field. The specific type depends on the computing engine and field definition.
	//
	// example:
	//
	// STRING
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The Chinese name of the partition field.
	//
	// example:
	//
	// 时间分区
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The English name of the partition field.
	//
	// example:
	//
	// ds
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the associated dimension table. This field can be empty if no dimension table is associated.
	//
	// example:
	//
	// 223396
	RefDimensionId *int64 `json:"RefDimensionId,omitempty" xml:"RefDimensionId,omitempty"`
	// The English name of the role of the same dimension table in the current association.
	//
	// example:
	//
	// dim_c21c3ac0an
	RefDimensionRole *string `json:"RefDimensionRole,omitempty" xml:"RefDimensionRole,omitempty"`
	// The Chinese name of the associated dimension role.
	//
	// example:
	//
	// 关联普通维度
	RefDimensionRoleDisplayName *string `json:"RefDimensionRoleDisplayName,omitempty" xml:"RefDimensionRoleDisplayName,omitempty"`
	// The sequence of the field within its field group.
	//
	// example:
	//
	// 1
	Sequence *int32 `json:"Sequence,omitempty" xml:"Sequence,omitempty"`
	// The time partition type. Valid values: 1 (day), 2 (hour), and 3 (minute). This field can be empty for non-time partition fields.
	//
	// example:
	//
	// 1
	TimePartitionType *int32 `json:"TimePartitionType,omitempty" xml:"TimePartitionType,omitempty"`
}

func (s GetSummaryTableResponseBodyDataPartitions) String() string {
	return dara.Prettify(s)
}

func (s GetSummaryTableResponseBodyDataPartitions) GoString() string {
	return s.String()
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetDataType() *string {
	return s.DataType
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetName() *string {
	return s.Name
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetRefDimensionId() *int64 {
	return s.RefDimensionId
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetRefDimensionRole() *string {
	return s.RefDimensionRole
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetRefDimensionRoleDisplayName() *string {
	return s.RefDimensionRoleDisplayName
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetSequence() *int32 {
	return s.Sequence
}

func (s *GetSummaryTableResponseBodyDataPartitions) GetTimePartitionType() *int32 {
	return s.TimePartitionType
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetAttributeId(v int64) *GetSummaryTableResponseBodyDataPartitions {
	s.AttributeId = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetDataType(v string) *GetSummaryTableResponseBodyDataPartitions {
	s.DataType = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetDisplayName(v string) *GetSummaryTableResponseBodyDataPartitions {
	s.DisplayName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetName(v string) *GetSummaryTableResponseBodyDataPartitions {
	s.Name = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetRefDimensionId(v int64) *GetSummaryTableResponseBodyDataPartitions {
	s.RefDimensionId = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetRefDimensionRole(v string) *GetSummaryTableResponseBodyDataPartitions {
	s.RefDimensionRole = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetRefDimensionRoleDisplayName(v string) *GetSummaryTableResponseBodyDataPartitions {
	s.RefDimensionRoleDisplayName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetSequence(v int32) *GetSummaryTableResponseBodyDataPartitions {
	s.Sequence = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) SetTimePartitionType(v int32) *GetSummaryTableResponseBodyDataPartitions {
	s.TimePartitionType = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPartitions) Validate() error {
	return dara.Validate(s)
}

type GetSummaryTableResponseBodyDataPhysicalColumns struct {
	// The data type of the field. The specific type depends on the computing engine and field definition.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The Chinese name of the physical column.
	//
	// example:
	//
	// 联调金额
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The ID of the physical column, used to identify the physical field.
	//
	// example:
	//
	// 223522
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the dimension table associated with the physical column. This field is empty if no association exists.
	//
	// example:
	//
	// 223396
	JoinDimId *int64 `json:"JoinDimId,omitempty" xml:"JoinDimId,omitempty"`
	// The English name of the physical column.
	//
	// example:
	//
	// rpc_amount
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The name of the corresponding partition field.
	//
	// example:
	//
	// ds
	PartitionName *string `json:"PartitionName,omitempty" xml:"PartitionName,omitempty"`
	// The name of the source column for the physical column.
	//
	// example:
	//
	// rpc_amount
	SourceColumnName *string `json:"SourceColumnName,omitempty" xml:"SourceColumnName,omitempty"`
	// The name of the source table for the physical column.
	//
	// example:
	//
	// fct_c21c3ac0af
	SourceTableName *string `json:"SourceTableName,omitempty" xml:"SourceTableName,omitempty"`
}

func (s GetSummaryTableResponseBodyDataPhysicalColumns) String() string {
	return dara.Prettify(s)
}

func (s GetSummaryTableResponseBodyDataPhysicalColumns) GoString() string {
	return s.String()
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetDataType() *string {
	return s.DataType
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetId() *int64 {
	return s.Id
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetJoinDimId() *int64 {
	return s.JoinDimId
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetName() *string {
	return s.Name
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetPartitionName() *string {
	return s.PartitionName
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetSourceColumnName() *string {
	return s.SourceColumnName
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) GetSourceTableName() *string {
	return s.SourceTableName
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetDataType(v string) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.DataType = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetDisplayName(v string) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.DisplayName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetId(v int64) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.Id = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetJoinDimId(v int64) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.JoinDimId = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetName(v string) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.Name = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetPartitionName(v string) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.PartitionName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetSourceColumnName(v string) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.SourceColumnName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) SetSourceTableName(v string) *GetSummaryTableResponseBodyDataPhysicalColumns {
	s.SourceTableName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPhysicalColumns) Validate() error {
	return dara.Validate(s)
}

type GetSummaryTableResponseBodyDataPrimaryKeys struct {
	// The ID of the logical field, which is used to identify a primary key or partition field.
	//
	// example:
	//
	// 223555
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The data type of the field. The specific type depends on the computing engine and field definition.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The Chinese name of the primary key field.
	//
	// example:
	//
	// c21c3ac0aon_主键
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The English name of the primary key field.
	//
	// example:
	//
	// c21c3ac0aon_id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the associated dimension table. This field can be empty if no dimension table is associated.
	//
	// example:
	//
	// 223396
	RefDimensionId *int64 `json:"RefDimensionId,omitempty" xml:"RefDimensionId,omitempty"`
	// The English name of the role of the same dimension table in the current association.
	//
	// example:
	//
	// dim_c21c3ac0an
	RefDimensionRole *string `json:"RefDimensionRole,omitempty" xml:"RefDimensionRole,omitempty"`
	// The Chinese name of the associated dimension role.
	//
	// example:
	//
	// 关联普通维度
	RefDimensionRoleDisplayName *string `json:"RefDimensionRoleDisplayName,omitempty" xml:"RefDimensionRoleDisplayName,omitempty"`
	// The sequence of the field within its field group.
	//
	// example:
	//
	// 1
	Sequence *int32 `json:"Sequence,omitempty" xml:"Sequence,omitempty"`
	// The time partition type. Valid values: 1 (day), 2 (hour), and 3 (minute). This field can be empty for non-time partition fields.
	//
	// example:
	//
	// 1
	TimePartitionType *int32 `json:"TimePartitionType,omitempty" xml:"TimePartitionType,omitempty"`
}

func (s GetSummaryTableResponseBodyDataPrimaryKeys) String() string {
	return dara.Prettify(s)
}

func (s GetSummaryTableResponseBodyDataPrimaryKeys) GoString() string {
	return s.String()
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetDataType() *string {
	return s.DataType
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetName() *string {
	return s.Name
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetRefDimensionId() *int64 {
	return s.RefDimensionId
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetRefDimensionRole() *string {
	return s.RefDimensionRole
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetRefDimensionRoleDisplayName() *string {
	return s.RefDimensionRoleDisplayName
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetSequence() *int32 {
	return s.Sequence
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) GetTimePartitionType() *int32 {
	return s.TimePartitionType
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetAttributeId(v int64) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.AttributeId = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetDataType(v string) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.DataType = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetDisplayName(v string) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.DisplayName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetName(v string) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.Name = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetRefDimensionId(v int64) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.RefDimensionId = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetRefDimensionRole(v string) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.RefDimensionRole = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetRefDimensionRoleDisplayName(v string) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.RefDimensionRoleDisplayName = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetSequence(v int32) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.Sequence = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) SetTimePartitionType(v int32) *GetSummaryTableResponseBodyDataPrimaryKeys {
	s.TimePartitionType = &v
	return s
}

func (s *GetSummaryTableResponseBodyDataPrimaryKeys) Validate() error {
	return dara.Validate(s)
}
