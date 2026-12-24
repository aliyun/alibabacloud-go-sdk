// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetFactTableResponseBody
	GetCode() *string
	SetData(v *GetFactTableResponseBodyData) *GetFactTableResponseBody
	GetData() *GetFactTableResponseBodyData
	SetHttpStatusCode(v int32) *GetFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetFactTableResponseBody
	GetSuccess() *bool
}

type GetFactTableResponseBody struct {
	// The error code. OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The query result for the fact table details, including the field list, fact table information, and scheduling configuration.
	Data *GetFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code returned by the backend.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetFactTableResponseBody) GetData() *GetFactTableResponseBodyData {
	return s.Data
}

func (s *GetFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetFactTableResponseBody) SetCode(v string) *GetFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *GetFactTableResponseBody) SetData(v *GetFactTableResponseBodyData) *GetFactTableResponseBody {
	s.Data = v
	return s
}

func (s *GetFactTableResponseBody) SetHttpStatusCode(v int32) *GetFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetFactTableResponseBody) SetMessage(v string) *GetFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *GetFactTableResponseBody) SetRequestId(v string) *GetFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFactTableResponseBody) SetSuccess(v bool) *GetFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *GetFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFactTableResponseBodyData struct {
	// The list of fields in the fact table.
	AttributeList []*GetFactTableResponseBodyDataAttributeList `json:"AttributeList,omitempty" xml:"AttributeList,omitempty" type:"Repeated"`
	// The fact table information.
	FactTableDTO *GetFactTableResponseBodyDataFactTableDTO `json:"FactTableDTO,omitempty" xml:"FactTableDTO,omitempty" type:"Struct"`
	// The scheduling configuration string.
	//
	// example:
	//
	// {"modelId":223390,"basicInfo":{"logicalTableName":"fct_c21c3ac0af","operatorType":"ONE_SERVICE_SQL"}}
	LogicalTableScheduleConfigJson *string `json:"LogicalTableScheduleConfigJson,omitempty" xml:"LogicalTableScheduleConfigJson,omitempty"`
}

func (s GetFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyData) GetAttributeList() []*GetFactTableResponseBodyDataAttributeList {
	return s.AttributeList
}

func (s *GetFactTableResponseBodyData) GetFactTableDTO() *GetFactTableResponseBodyDataFactTableDTO {
	return s.FactTableDTO
}

func (s *GetFactTableResponseBodyData) GetLogicalTableScheduleConfigJson() *string {
	return s.LogicalTableScheduleConfigJson
}

func (s *GetFactTableResponseBodyData) SetAttributeList(v []*GetFactTableResponseBodyDataAttributeList) *GetFactTableResponseBodyData {
	s.AttributeList = v
	return s
}

func (s *GetFactTableResponseBodyData) SetFactTableDTO(v *GetFactTableResponseBodyDataFactTableDTO) *GetFactTableResponseBodyData {
	s.FactTableDTO = v
	return s
}

func (s *GetFactTableResponseBodyData) SetLogicalTableScheduleConfigJson(v string) *GetFactTableResponseBodyData {
	s.LogicalTableScheduleConfigJson = &v
	return s
}

func (s *GetFactTableResponseBodyData) Validate() error {
	if s.AttributeList != nil {
		for _, item := range s.AttributeList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.FactTableDTO != nil {
		if err := s.FactTableDTO.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFactTableResponseBodyDataAttributeList struct {
	// The data type of the field.
	//
	// example:
	//
	// BIGINT
	AttributeDataType *string `json:"AttributeDataType,omitempty" xml:"AttributeDataType,omitempty"`
	// Indicates whether the field is a partition field.
	//
	// example:
	//
	// false
	AttributeIsPartition *bool `json:"AttributeIsPartition,omitempty" xml:"AttributeIsPartition,omitempty"`
	// The calculation logic of the field.
	//
	// example:
	//
	// src.id
	AttributeLogic *string `json:"AttributeLogic,omitempty" xml:"AttributeLogic,omitempty"`
	// The scope of the field.
	//
	// example:
	//
	// public
	AttributeScope *string `json:"AttributeScope,omitempty" xml:"AttributeScope,omitempty"`
	// The order of the field.
	//
	// example:
	//
	// 1
	AttributeSeq *int32 `json:"AttributeSeq,omitempty" xml:"AttributeSeq,omitempty"`
	// The code of the attribute type.
	//
	// example:
	//
	// 1
	AttributeType *int32 `json:"AttributeType,omitempty" xml:"AttributeType,omitempty"`
	// The ID of the business owner.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The name of the business owner.
	//
	// example:
	//
	// Sample user
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The ID of the business activity to which the event belongs.
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// The Chinese name of the field.
	//
	// example:
	//
	// Payment number
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The ID of the data owner.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The name of the data owner.
	//
	// example:
	//
	// Sample user
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The description of the field.
	//
	// example:
	//
	// Payment number description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The list of dimension association information for the field.
	DimRelationDTOList []*GetFactTableResponseBodyDataAttributeListDimRelationDTOList `json:"DimRelationDTOList,omitempty" xml:"DimRelationDTOList,omitempty" type:"Repeated"`
	// The dimension ID.
	//
	// example:
	//
	// 223396
	DimensionId *int64 `json:"DimensionId,omitempty" xml:"DimensionId,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// Indicates whether a downstream dependency exists.
	//
	// example:
	//
	// false
	HasChildDependence *bool `json:"HasChildDependence,omitempty" xml:"HasChildDependence,omitempty"`
	// Indicates whether online attributes exist.
	//
	// example:
	//
	// true
	HasOnline *bool `json:"HasOnline,omitempty" xml:"HasOnline,omitempty"`
	// The popularity of the field.
	//
	// example:
	//
	// 1.5
	HotVal *float32 `json:"HotVal,omitempty" xml:"HotVal,omitempty"`
	// The ID of the field.
	//
	// example:
	//
	// 223391
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Indicates whether the field is a foreign key.
	//
	// example:
	//
	// false
	IsFk *bool `json:"IsFk,omitempty" xml:"IsFk,omitempty"`
	// Indicates whether the field has a non-null constraint.
	//
	// example:
	//
	// true
	IsNotNull *bool `json:"IsNotNull,omitempty" xml:"IsNotNull,omitempty"`
	// Indicates whether the field is a physical field.
	//
	// example:
	//
	// true
	IsPhysical *bool `json:"IsPhysical,omitempty" xml:"IsPhysical,omitempty"`
	// Indicates whether the field is a primary key.
	//
	// example:
	//
	// true
	IsPk *bool `json:"IsPk,omitempty" xml:"IsPk,omitempty"`
	// Indicates whether the field is duplicated with the parent dimension.
	//
	// example:
	//
	// false
	IsRepeat *bool `json:"IsRepeat,omitempty" xml:"IsRepeat,omitempty"`
	// Indicates whether the field has a unique constraint.
	//
	// example:
	//
	// true
	IsUnique *bool `json:"IsUnique,omitempty" xml:"IsUnique,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The ID of the model to which the field belongs.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the field.
	//
	// example:
	//
	// c21c3ac0aof_id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the O&M owner.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The name of the O&M owner.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The partition sequence.
	//
	// example:
	//
	// 1
	PartitionSeq *int32 `json:"PartitionSeq,omitempty" xml:"PartitionSeq,omitempty"`
	// The time partition type.
	//
	// example:
	//
	// 1
	PartitionType *int32 `json:"PartitionType,omitempty" xml:"PartitionType,omitempty"`
	// Indicates whether the field is a recommended field.
	//
	// example:
	//
	// false
	Recommend *bool `json:"Recommend,omitempty" xml:"Recommend,omitempty"`
	// The remark of the field.
	//
	// example:
	//
	// Associated by customer code
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The validation status of the field.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The name of the source table.
	//
	// example:
	//
	// s_res_geo
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The dimension attribute type.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetFactTableResponseBodyDataAttributeList) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataAttributeList) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataAttributeList) GetAttributeDataType() *string {
	return s.AttributeDataType
}

func (s *GetFactTableResponseBodyDataAttributeList) GetAttributeIsPartition() *bool {
	return s.AttributeIsPartition
}

func (s *GetFactTableResponseBodyDataAttributeList) GetAttributeLogic() *string {
	return s.AttributeLogic
}

func (s *GetFactTableResponseBodyDataAttributeList) GetAttributeScope() *string {
	return s.AttributeScope
}

func (s *GetFactTableResponseBodyDataAttributeList) GetAttributeSeq() *int32 {
	return s.AttributeSeq
}

func (s *GetFactTableResponseBodyDataAttributeList) GetAttributeType() *int32 {
	return s.AttributeType
}

func (s *GetFactTableResponseBodyDataAttributeList) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetFactTableResponseBodyDataAttributeList) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetFactTableResponseBodyDataAttributeList) GetBizProcessId() *int64 {
	return s.BizProcessId
}

func (s *GetFactTableResponseBodyDataAttributeList) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataAttributeList) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetFactTableResponseBodyDataAttributeList) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetFactTableResponseBodyDataAttributeList) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataAttributeList) GetDimRelationDTOList() []*GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	return s.DimRelationDTOList
}

func (s *GetFactTableResponseBodyDataAttributeList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetFactTableResponseBodyDataAttributeList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataAttributeList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataAttributeList) GetHasChildDependence() *bool {
	return s.HasChildDependence
}

func (s *GetFactTableResponseBodyDataAttributeList) GetHasOnline() *bool {
	return s.HasOnline
}

func (s *GetFactTableResponseBodyDataAttributeList) GetHotVal() *float32 {
	return s.HotVal
}

func (s *GetFactTableResponseBodyDataAttributeList) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataAttributeList) GetIsFk() *bool {
	return s.IsFk
}

func (s *GetFactTableResponseBodyDataAttributeList) GetIsNotNull() *bool {
	return s.IsNotNull
}

func (s *GetFactTableResponseBodyDataAttributeList) GetIsPhysical() *bool {
	return s.IsPhysical
}

func (s *GetFactTableResponseBodyDataAttributeList) GetIsPk() *bool {
	return s.IsPk
}

func (s *GetFactTableResponseBodyDataAttributeList) GetIsRepeat() *bool {
	return s.IsRepeat
}

func (s *GetFactTableResponseBodyDataAttributeList) GetIsUnique() *bool {
	return s.IsUnique
}

func (s *GetFactTableResponseBodyDataAttributeList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataAttributeList) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataAttributeList) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetFactTableResponseBodyDataAttributeList) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataAttributeList) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetFactTableResponseBodyDataAttributeList) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetFactTableResponseBodyDataAttributeList) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataAttributeList) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataAttributeList) GetPartitionSeq() *int32 {
	return s.PartitionSeq
}

func (s *GetFactTableResponseBodyDataAttributeList) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *GetFactTableResponseBodyDataAttributeList) GetRecommend() *bool {
	return s.Recommend
}

func (s *GetFactTableResponseBodyDataAttributeList) GetRemark() *string {
	return s.Remark
}

func (s *GetFactTableResponseBodyDataAttributeList) GetStatus() *int32 {
	return s.Status
}

func (s *GetFactTableResponseBodyDataAttributeList) GetTable() *string {
	return s.Table
}

func (s *GetFactTableResponseBodyDataAttributeList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataAttributeList) GetType() *int32 {
	return s.Type
}

func (s *GetFactTableResponseBodyDataAttributeList) SetAttributeDataType(v string) *GetFactTableResponseBodyDataAttributeList {
	s.AttributeDataType = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetAttributeIsPartition(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.AttributeIsPartition = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetAttributeLogic(v string) *GetFactTableResponseBodyDataAttributeList {
	s.AttributeLogic = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetAttributeScope(v string) *GetFactTableResponseBodyDataAttributeList {
	s.AttributeScope = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetAttributeSeq(v int32) *GetFactTableResponseBodyDataAttributeList {
	s.AttributeSeq = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetAttributeType(v int32) *GetFactTableResponseBodyDataAttributeList {
	s.AttributeType = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetBizOwner(v string) *GetFactTableResponseBodyDataAttributeList {
	s.BizOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetBizOwnerName(v string) *GetFactTableResponseBodyDataAttributeList {
	s.BizOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetBizProcessId(v int64) *GetFactTableResponseBodyDataAttributeList {
	s.BizProcessId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetCn(v string) *GetFactTableResponseBodyDataAttributeList {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetDataOwner(v string) *GetFactTableResponseBodyDataAttributeList {
	s.DataOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetDataOwnerName(v string) *GetFactTableResponseBodyDataAttributeList {
	s.DataOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetDes(v string) *GetFactTableResponseBodyDataAttributeList {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetDimRelationDTOList(v []*GetFactTableResponseBodyDataAttributeListDimRelationDTOList) *GetFactTableResponseBodyDataAttributeList {
	s.DimRelationDTOList = v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetDimensionId(v int64) *GetFactTableResponseBodyDataAttributeList {
	s.DimensionId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetGmtCreate(v string) *GetFactTableResponseBodyDataAttributeList {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetGmtModified(v string) *GetFactTableResponseBodyDataAttributeList {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetHasChildDependence(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.HasChildDependence = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetHasOnline(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.HasOnline = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetHotVal(v float32) *GetFactTableResponseBodyDataAttributeList {
	s.HotVal = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetId(v int64) *GetFactTableResponseBodyDataAttributeList {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetIsFk(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.IsFk = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetIsNotNull(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.IsNotNull = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetIsPhysical(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.IsPhysical = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetIsPk(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.IsPk = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetIsRepeat(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.IsRepeat = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetIsUnique(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.IsUnique = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetLastModifier(v string) *GetFactTableResponseBodyDataAttributeList {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetLastModifierName(v string) *GetFactTableResponseBodyDataAttributeList {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetModelId(v int64) *GetFactTableResponseBodyDataAttributeList {
	s.ModelId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetName(v string) *GetFactTableResponseBodyDataAttributeList {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetOpsOwner(v string) *GetFactTableResponseBodyDataAttributeList {
	s.OpsOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetOpsOwnerName(v string) *GetFactTableResponseBodyDataAttributeList {
	s.OpsOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetOwner(v string) *GetFactTableResponseBodyDataAttributeList {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetOwnerName(v string) *GetFactTableResponseBodyDataAttributeList {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetPartitionSeq(v int32) *GetFactTableResponseBodyDataAttributeList {
	s.PartitionSeq = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetPartitionType(v int32) *GetFactTableResponseBodyDataAttributeList {
	s.PartitionType = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetRecommend(v bool) *GetFactTableResponseBodyDataAttributeList {
	s.Recommend = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetRemark(v string) *GetFactTableResponseBodyDataAttributeList {
	s.Remark = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetStatus(v int32) *GetFactTableResponseBodyDataAttributeList {
	s.Status = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetTable(v string) *GetFactTableResponseBodyDataAttributeList {
	s.Table = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetTenantId(v int64) *GetFactTableResponseBodyDataAttributeList {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) SetType(v int32) *GetFactTableResponseBodyDataAttributeList {
	s.Type = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeList) Validate() error {
	if s.DimRelationDTOList != nil {
		for _, item := range s.DimRelationDTOList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetFactTableResponseBodyDataAttributeListDimRelationDTOList struct {
	// The default value for the association.
	//
	// example:
	//
	// -1
	AttributeDefaultValue *string `json:"AttributeDefaultValue,omitempty" xml:"AttributeDefaultValue,omitempty"`
	// The ID of the logical attribute.
	//
	// example:
	//
	// 201
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The ID of the dimension to which it belongs.
	//
	// example:
	//
	// 223396
	DimId *int64 `json:"DimId,omitempty" xml:"DimId,omitempty"`
	// Indicates whether a dependency exists.
	//
	// example:
	//
	// true
	HaveDenepency *bool `json:"HaveDenepency,omitempty" xml:"HaveDenepency,omitempty"`
	// The ID of the referenced business object.
	//
	// example:
	//
	// 103
	RefBizObjectId *int64 `json:"RefBizObjectId,omitempty" xml:"RefBizObjectId,omitempty"`
	// The ID of the referenced dimension.
	//
	// example:
	//
	// 223396
	RefDimId *int64 `json:"RefDimId,omitempty" xml:"RefDimId,omitempty"`
	// The associated dimension role.
	//
	// example:
	//
	// buyer
	RefDimRole *string `json:"RefDimRole,omitempty" xml:"RefDimRole,omitempty"`
	// The Chinese name of the associated dimension role.
	//
	// example:
	//
	// Buyer
	RefDimRoleCn *string `json:"RefDimRoleCn,omitempty" xml:"RefDimRoleCn,omitempty"`
	// The mapping method for the dimension partition.
	//
	// example:
	//
	// TIME_ALIGN
	RefDimensionPartitionMappingType *string `json:"RefDimensionPartitionMappingType,omitempty" xml:"RefDimensionPartitionMappingType,omitempty"`
	// The handling method for unmatched associations.
	//
	// example:
	//
	// 0
	RelationType *int32 `json:"RelationType,omitempty" xml:"RelationType,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetFactTableResponseBodyDataAttributeListDimRelationDTOList) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetAttributeDefaultValue() *string {
	return s.AttributeDefaultValue
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetDimId() *int64 {
	return s.DimId
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetHaveDenepency() *bool {
	return s.HaveDenepency
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetRefBizObjectId() *int64 {
	return s.RefBizObjectId
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimId() *int64 {
	return s.RefDimId
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimRole() *string {
	return s.RefDimRole
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimRoleCn() *string {
	return s.RefDimRoleCn
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimensionPartitionMappingType() *string {
	return s.RefDimensionPartitionMappingType
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetRelationType() *int32 {
	return s.RelationType
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetAttributeDefaultValue(v string) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.AttributeDefaultValue = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetAttributeId(v int64) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.AttributeId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetDimId(v int64) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.DimId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetHaveDenepency(v bool) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.HaveDenepency = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetRefBizObjectId(v int64) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefBizObjectId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimId(v int64) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimRole(v string) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimRole = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimRoleCn(v string) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimRoleCn = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimensionPartitionMappingType(v string) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimensionPartitionMappingType = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetRelationType(v int32) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RelationType = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) SetTenantId(v int64) *GetFactTableResponseBodyDataAttributeListDimRelationDTOList {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataAttributeListDimRelationDTOList) Validate() error {
	return dara.Validate(s)
}

type GetFactTableResponseBodyDataFactTableDTO struct {
	// Indicates whether a version upgrade is allowed.
	//
	// example:
	//
	// false
	AllowRebuild *bool `json:"AllowRebuild,omitempty" xml:"AllowRebuild,omitempty"`
	// The business end condition.
	//
	// example:
	//
	// status=\"DONE\"
	BizEndCondition *string `json:"BizEndCondition,omitempty" xml:"BizEndCondition,omitempty"`
	// The name of the business main table.
	//
	// example:
	//
	// payment
	BizMainTable *string `json:"BizMainTable,omitempty" xml:"BizMainTable,omitempty"`
	// The filter condition for the business main table.
	//
	// example:
	//
	// amount>0
	BizMainTableCondition *string `json:"BizMainTableCondition,omitempty" xml:"BizMainTableCondition,omitempty"`
	// The query statement for the main table.
	//
	// example:
	//
	// SELECT 	- FROM payment
	BizMainTableLogic *string `json:"BizMainTableLogic,omitempty" xml:"BizMainTableLogic,omitempty"`
	// The alias for the main table query.
	//
	// example:
	//
	// payment_src
	BizMainTableLogicName *string `json:"BizMainTableLogicName,omitempty" xml:"BizMainTableLogicName,omitempty"`
	// The type of the business main table.
	//
	// example:
	//
	// 1
	BizMainTableType *int32 `json:"BizMainTableType,omitempty" xml:"BizMainTableType,omitempty"`
	// The ID of the business owner.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The name of the business owner.
	//
	// example:
	//
	// Sample user
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The list of business process information associated with the fact table.
	BizProcessDTOS []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS `json:"BizProcessDTOS,omitempty" xml:"BizProcessDTOS,omitempty" type:"Repeated"`
	// The list of business activity IDs associated with the fact table.
	BizProcessIds []*int64 `json:"BizProcessIds,omitempty" xml:"BizProcessIds,omitempty" type:"Repeated"`
	// The business time column.
	//
	// example:
	//
	// pay_time
	BizTimeColumn *string `json:"BizTimeColumn,omitempty" xml:"BizTimeColumn,omitempty"`
	// The business unit ID.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the fact table.
	//
	// example:
	//
	// 支付事实表
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The calculation method of the fact table.
	//
	// example:
	//
	// 1
	ComputeType *int32 `json:"ComputeType,omitempty" xml:"ComputeType,omitempty"`
	// The information about the data domain to which the fact table belongs.
	DataDomain *GetFactTableResponseBodyDataFactTableDTODataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The ID of the data owner.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The name of the data owner.
	//
	// example:
	//
	// Sample user
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The partitioning strategy for derived metrics.
	//
	// example:
	//
	// bizdate
	DerivedIndexPartition *string `json:"DerivedIndexPartition,omitempty" xml:"DerivedIndexPartition,omitempty"`
	// The fact table description.
	//
	// example:
	//
	// Payment fact table description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// Indicates whether an event time field is included.
	//
	// example:
	//
	// true
	HasEventTimeAttribute *bool `json:"HasEventTimeAttribute,omitempty" xml:"HasEventTimeAttribute,omitempty"`
	// Indicates whether a production version is available.
	//
	// example:
	//
	// true
	HasProd *bool `json:"HasProd,omitempty" xml:"HasProd,omitempty"`
	// The ID of the fact table.
	//
	// example:
	//
	// 223390
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether the main table is a parameterized view.
	//
	// example:
	//
	// false
	IsBizMainTableParamView *bool `json:"IsBizMainTableParamView,omitempty" xml:"IsBizMainTableParamView,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The main table information of the fact table.
	MainTable *GetFactTableResponseBodyDataFactTableDTOMainTable `json:"MainTable,omitempty" xml:"MainTable,omitempty" type:"Struct"`
	// The lifecycle of the fact table.
	//
	// example:
	//
	// 365
	ModelLifecycle *int32 `json:"ModelLifecycle,omitempty" xml:"ModelLifecycle,omitempty"`
	// The model type of the fact table.
	//
	// example:
	//
	// 1
	ModelType *int32 `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The English name of the fact table.
	//
	// example:
	//
	// fct_c21c3ac0af
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Indicates whether publishing is required.
	//
	// example:
	//
	// true
	NeedPublish *bool `json:"NeedPublish,omitempty" xml:"NeedPublish,omitempty"`
	// The ID of the O&M owner.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The name of the O&M owner.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The calculation period type.
	//
	// example:
	//
	// 1
	PeriodType *int32 `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// The primary key field information of the fact table.
	PkAttribute *GetFactTableResponseBodyDataFactTableDTOPkAttribute `json:"PkAttribute,omitempty" xml:"PkAttribute,omitempty" type:"Struct"`
	// The Chinese name of the project.
	//
	// example:
	//
	// Transaction development project
	ProjectCn *string `json:"ProjectCn,omitempty" xml:"ProjectCn,omitempty"`
	// The ID of the associated project.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The English name of the project.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The development status.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The suffix type of the table name.
	//
	// example:
	//
	// 1
	SuffixType *int32 `json:"SuffixType,omitempty" xml:"SuffixType,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTO) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTO) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetAllowRebuild() *bool {
	return s.AllowRebuild
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizEndCondition() *string {
	return s.BizEndCondition
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizMainTable() *string {
	return s.BizMainTable
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizMainTableCondition() *string {
	return s.BizMainTableCondition
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizMainTableLogic() *string {
	return s.BizMainTableLogic
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizMainTableLogicName() *string {
	return s.BizMainTableLogicName
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizMainTableType() *int32 {
	return s.BizMainTableType
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizProcessDTOS() []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	return s.BizProcessDTOS
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizProcessIds() []*int64 {
	return s.BizProcessIds
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizTimeColumn() *string {
	return s.BizTimeColumn
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetComputeType() *int32 {
	return s.ComputeType
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetDataDomain() *GetFactTableResponseBodyDataFactTableDTODataDomain {
	return s.DataDomain
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetDerivedIndexPartition() *string {
	return s.DerivedIndexPartition
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetHasEventTimeAttribute() *bool {
	return s.HasEventTimeAttribute
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetHasProd() *bool {
	return s.HasProd
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetIsBizMainTableParamView() *bool {
	return s.IsBizMainTableParamView
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetMainTable() *GetFactTableResponseBodyDataFactTableDTOMainTable {
	return s.MainTable
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetModelLifecycle() *int32 {
	return s.ModelLifecycle
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetModelType() *int32 {
	return s.ModelType
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetNeedPublish() *bool {
	return s.NeedPublish
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetPkAttribute() *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	return s.PkAttribute
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetStatus() *int32 {
	return s.Status
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetSuffixType() *int32 {
	return s.SuffixType
}

func (s *GetFactTableResponseBodyDataFactTableDTO) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetAllowRebuild(v bool) *GetFactTableResponseBodyDataFactTableDTO {
	s.AllowRebuild = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizEndCondition(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizEndCondition = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizMainTable(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizMainTable = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizMainTableCondition(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizMainTableCondition = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizMainTableLogic(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizMainTableLogic = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizMainTableLogicName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizMainTableLogicName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizMainTableType(v int32) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizMainTableType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizOwner(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizProcessDTOS(v []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizProcessDTOS = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizProcessIds(v []*int64) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizProcessIds = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizTimeColumn(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizTimeColumn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetBizUnitId(v int64) *GetFactTableResponseBodyDataFactTableDTO {
	s.BizUnitId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetCn(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetComputeType(v int32) *GetFactTableResponseBodyDataFactTableDTO {
	s.ComputeType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetDataDomain(v *GetFactTableResponseBodyDataFactTableDTODataDomain) *GetFactTableResponseBodyDataFactTableDTO {
	s.DataDomain = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetDataOwner(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.DataOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetDataOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.DataOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetDerivedIndexPartition(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.DerivedIndexPartition = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetDes(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetGmtCreate(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetGmtModified(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetHasEventTimeAttribute(v bool) *GetFactTableResponseBodyDataFactTableDTO {
	s.HasEventTimeAttribute = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetHasProd(v bool) *GetFactTableResponseBodyDataFactTableDTO {
	s.HasProd = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetId(v int64) *GetFactTableResponseBodyDataFactTableDTO {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetIsBizMainTableParamView(v bool) *GetFactTableResponseBodyDataFactTableDTO {
	s.IsBizMainTableParamView = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetLastModifier(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetLastModifierName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetMainTable(v *GetFactTableResponseBodyDataFactTableDTOMainTable) *GetFactTableResponseBodyDataFactTableDTO {
	s.MainTable = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetModelLifecycle(v int32) *GetFactTableResponseBodyDataFactTableDTO {
	s.ModelLifecycle = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetModelType(v int32) *GetFactTableResponseBodyDataFactTableDTO {
	s.ModelType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetNeedPublish(v bool) *GetFactTableResponseBodyDataFactTableDTO {
	s.NeedPublish = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetOpsOwner(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.OpsOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetOpsOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.OpsOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetOwner(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetPeriodType(v int32) *GetFactTableResponseBodyDataFactTableDTO {
	s.PeriodType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetPkAttribute(v *GetFactTableResponseBodyDataFactTableDTOPkAttribute) *GetFactTableResponseBodyDataFactTableDTO {
	s.PkAttribute = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetProjectCn(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.ProjectCn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetProjectId(v int64) *GetFactTableResponseBodyDataFactTableDTO {
	s.ProjectId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetProjectName(v string) *GetFactTableResponseBodyDataFactTableDTO {
	s.ProjectName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetStatus(v int32) *GetFactTableResponseBodyDataFactTableDTO {
	s.Status = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetSuffixType(v int32) *GetFactTableResponseBodyDataFactTableDTO {
	s.SuffixType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTO {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTO) Validate() error {
	if s.BizProcessDTOS != nil {
		for _, item := range s.BizProcessDTOS {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DataDomain != nil {
		if err := s.DataDomain.Validate(); err != nil {
			return err
		}
	}
	if s.MainTable != nil {
		if err := s.MainTable.Validate(); err != nil {
			return err
		}
	}
	if s.PkAttribute != nil {
		if err := s.PkAttribute.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS struct {
	// The ID of the approval process.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status code.
	//
	// example:
	//
	// 3
	ApprovalStatus *int32 `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The Chinese name of the business unit.
	//
	// example:
	//
	// 交易
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The business unit ID.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the business process.
	//
	// example:
	//
	// 支付事件
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The list of business events contained in the business process.
	ContainedBizEvents []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents `json:"ContainedBizEvents,omitempty" xml:"ContainedBizEvents,omitempty" type:"Repeated"`
	// The data domain ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// Indicates whether the business event is being deleted.
	//
	// example:
	//
	// false
	Deleting *bool `json:"Deleting,omitempty" xml:"Deleting,omitempty"`
	// The description of the business process.
	//
	// example:
	//
	// Payment event description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// Indicates whether the business process has dependents.
	//
	// example:
	//
	// true
	HasDependcy *bool `json:"HasDependcy,omitempty" xml:"HasDependcy,omitempty"`
	// The ID of the business process.
	//
	// example:
	//
	// 223386
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the business process.
	//
	// example:
	//
	// c21c3ac0aof
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of Chinese names of the nodes.
	//
	// example:
	//
	// []
	NodeCns []*string `json:"NodeCns,omitempty" xml:"NodeCns,omitempty" type:"Repeated"`
	// The node names.
	//
	// example:
	//
	// []
	NodeNames []*string `json:"NodeNames,omitempty" xml:"NodeNames,omitempty" type:"Repeated"`
	// The list of node IDs.
	//
	// example:
	//
	// []
	Nodes []*int64 `json:"Nodes,omitempty" xml:"Nodes,omitempty" type:"Repeated"`
	// Indicates whether the business event is going offline.
	//
	// example:
	//
	// false
	Offlining *bool `json:"Offlining,omitempty" xml:"Offlining,omitempty"`
	// The online status code.
	//
	// example:
	//
	// 3
	OnlineStatus *int32 `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The list of precursor business processes.
	PrecursorBizProcesses []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses `json:"PrecursorBizProcesses,omitempty" xml:"PrecursorBizProcesses,omitempty" type:"Repeated"`
	// The ID of the associated project.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Indicates whether the business event is being published.
	//
	// example:
	//
	// false
	Publishing *bool `json:"Publishing,omitempty" xml:"Publishing,omitempty"`
	// The number of referenced fact tables.
	//
	// example:
	//
	// 1
	RefFactTableCount *int32 `json:"RefFactTableCount,omitempty" xml:"RefFactTableCount,omitempty"`
	// The list of referenced entities for the business process.
	RefRelations []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations `json:"RefRelations,omitempty" xml:"RefRelations,omitempty" type:"Repeated"`
	// The status of the business entity.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The submission comment.
	//
	// example:
	//
	// Add payment event
	SubmitComment *string `json:"SubmitComment,omitempty" xml:"SubmitComment,omitempty"`
	// Indicates whether the business event is being submitted.
	//
	// example:
	//
	// false
	Submitting *bool `json:"Submitting,omitempty" xml:"Submitting,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The type of the business activity.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetApprovalStatus() *int32 {
	return s.ApprovalStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetContainedBizEvents() []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	return s.ContainedBizEvents
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetDeleting() *bool {
	return s.Deleting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetHasDependcy() *bool {
	return s.HasDependcy
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetNodeCns() []*string {
	return s.NodeCns
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetNodeNames() []*string {
	return s.NodeNames
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetNodes() []*int64 {
	return s.Nodes
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetOfflining() *bool {
	return s.Offlining
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetOnlineStatus() *int32 {
	return s.OnlineStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetPrecursorBizProcesses() []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	return s.PrecursorBizProcesses
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetPublishing() *bool {
	return s.Publishing
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetRefFactTableCount() *int32 {
	return s.RefFactTableCount
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetRefRelations() []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	return s.RefRelations
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetStatus() *int32 {
	return s.Status
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetSubmitComment() *string {
	return s.SubmitComment
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetSubmitting() *bool {
	return s.Submitting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) GetType() *int32 {
	return s.Type
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetApprovalProcessId(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetApprovalStatus(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.ApprovalStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetBizUnitCn(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.BizUnitCn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetBizUnitId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.BizUnitId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetCn(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetContainedBizEvents(v []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.ContainedBizEvents = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetDataDomainId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.DataDomainId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetDeleting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Deleting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetDes(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetGmtCreate(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetGmtModified(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetHasDependcy(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.HasDependcy = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetLastModifier(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetLastModifierName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetNodeCns(v []*string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.NodeCns = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetNodeNames(v []*string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.NodeNames = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetNodes(v []*int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Nodes = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetOfflining(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Offlining = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetOnlineStatus(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.OnlineStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetOwner(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetPrecursorBizProcesses(v []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.PrecursorBizProcesses = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetProjectId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.ProjectId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetPublishing(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Publishing = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetRefFactTableCount(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.RefFactTableCount = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetRefRelations(v []*GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.RefRelations = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetStatus(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Status = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetSubmitComment(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.SubmitComment = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetSubmitting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Submitting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) SetType(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS {
	s.Type = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOS) Validate() error {
	if s.ContainedBizEvents != nil {
		for _, item := range s.ContainedBizEvents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PrecursorBizProcesses != nil {
		for _, item := range s.PrecursorBizProcesses {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RefRelations != nil {
		for _, item := range s.RefRelations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents struct {
	// The ID of the approval process.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status.
	//
	// example:
	//
	// INIT
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The business unit ID.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the contained business event.
	//
	// example:
	//
	// 支付
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The data domain ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// Indicates whether the business event is being deleted.
	//
	// example:
	//
	// false
	Deleting *bool `json:"Deleting,omitempty" xml:"Deleting,omitempty"`
	// The description of the contained business event.
	//
	// example:
	//
	// Payment description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The ID of the contained business event.
	//
	// example:
	//
	// 105
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the contained business event.
	//
	// example:
	//
	// pay
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Indicates whether the business event is going offline.
	//
	// example:
	//
	// false
	Offlining *bool `json:"Offlining,omitempty" xml:"Offlining,omitempty"`
	// The online status.
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// Indicates whether the business event is being published.
	//
	// example:
	//
	// false
	Publishing *bool `json:"Publishing,omitempty" xml:"Publishing,omitempty"`
	// The status of the business entity.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subdivision type of the entity.
	//
	// example:
	//
	// BIZ_EVENT
	SubdividedType *string `json:"SubdividedType,omitempty" xml:"SubdividedType,omitempty"`
	// Indicates whether the business event is being submitted.
	//
	// example:
	//
	// false
	Submitting *bool `json:"Submitting,omitempty" xml:"Submitting,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The category of the business entity.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetDeleting() *bool {
	return s.Deleting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetOfflining() *bool {
	return s.Offlining
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetPublishing() *bool {
	return s.Publishing
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetStatus() *int32 {
	return s.Status
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetSubmitting() *bool {
	return s.Submitting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) GetType() *string {
	return s.Type
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetApprovalProcessId(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetApprovalStatus(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.ApprovalStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetBizUnitId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.BizUnitId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetCn(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetDataDomainId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.DataDomainId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetDeleting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Deleting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetDes(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetGmtCreate(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetGmtModified(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetLastModifier(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetLastModifierName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetOfflining(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Offlining = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetOnlineStatus(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.OnlineStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetOwner(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetPublishing(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Publishing = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetStatus(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Status = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetSubdividedType(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.SubdividedType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetSubmitting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Submitting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) SetType(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents {
	s.Type = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSContainedBizEvents) Validate() error {
	return dara.Validate(s)
}

type GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses struct {
	// The ID of the approval process.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status.
	//
	// example:
	//
	// INIT
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The business unit ID.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the precursor business process.
	//
	// example:
	//
	// 下单
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The data domain ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// Indicates whether the business event is being deleted.
	//
	// example:
	//
	// false
	Deleting *bool `json:"Deleting,omitempty" xml:"Deleting,omitempty"`
	// The description of the precursor business process.
	//
	// example:
	//
	// Order placement description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The ID of the precursor business process.
	//
	// example:
	//
	// 106
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the precursor business process.
	//
	// example:
	//
	// order
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Indicates whether the business event is going offline.
	//
	// example:
	//
	// false
	Offlining *bool `json:"Offlining,omitempty" xml:"Offlining,omitempty"`
	// The online status.
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// Indicates whether the business event is being published.
	//
	// example:
	//
	// false
	Publishing *bool `json:"Publishing,omitempty" xml:"Publishing,omitempty"`
	// The status of the business entity.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subdivision type of the entity.
	//
	// example:
	//
	// BIZ_EVENT
	SubdividedType *string `json:"SubdividedType,omitempty" xml:"SubdividedType,omitempty"`
	// Indicates whether the business event is being submitted.
	//
	// example:
	//
	// false
	Submitting *bool `json:"Submitting,omitempty" xml:"Submitting,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The category of the business entity.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetDeleting() *bool {
	return s.Deleting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetOfflining() *bool {
	return s.Offlining
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetPublishing() *bool {
	return s.Publishing
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetStatus() *int32 {
	return s.Status
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetSubmitting() *bool {
	return s.Submitting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) GetType() *string {
	return s.Type
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetApprovalProcessId(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetApprovalStatus(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.ApprovalStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetBizUnitId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.BizUnitId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetCn(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetDataDomainId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.DataDomainId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetDeleting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Deleting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetDes(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetGmtCreate(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetGmtModified(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetLastModifier(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetLastModifierName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetOfflining(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Offlining = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetOnlineStatus(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.OnlineStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetOwner(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetPublishing(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Publishing = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetStatus(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Status = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetSubdividedType(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.SubdividedType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetSubmitting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Submitting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) SetType(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses {
	s.Type = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSPrecursorBizProcesses) Validate() error {
	return dara.Validate(s)
}

type GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations struct {
	// The ID of the approval process.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status.
	//
	// example:
	//
	// INIT
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The business unit ID.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the referenced entity.
	//
	// example:
	//
	// 客户
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The data domain ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// Indicates whether the business event is being deleted.
	//
	// example:
	//
	// false
	Deleting *bool `json:"Deleting,omitempty" xml:"Deleting,omitempty"`
	// The description of the referenced entity.
	//
	// example:
	//
	// Customer description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The ID of the referenced entity.
	//
	// example:
	//
	// 107
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the referenced entity.
	//
	// example:
	//
	// customer
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Indicates whether the business event is going offline.
	//
	// example:
	//
	// false
	Offlining *bool `json:"Offlining,omitempty" xml:"Offlining,omitempty"`
	// The online status.
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// Indicates whether the business event is being published.
	//
	// example:
	//
	// false
	Publishing *bool `json:"Publishing,omitempty" xml:"Publishing,omitempty"`
	// The status of the business entity.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subdivision type of the entity.
	//
	// example:
	//
	// BIZ_EVENT
	SubdividedType *string `json:"SubdividedType,omitempty" xml:"SubdividedType,omitempty"`
	// Indicates whether the business event is being submitted.
	//
	// example:
	//
	// false
	Submitting *bool `json:"Submitting,omitempty" xml:"Submitting,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The category of the business entity.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetDeleting() *bool {
	return s.Deleting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetOfflining() *bool {
	return s.Offlining
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetPublishing() *bool {
	return s.Publishing
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetStatus() *int32 {
	return s.Status
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetSubmitting() *bool {
	return s.Submitting
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) GetType() *string {
	return s.Type
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetApprovalProcessId(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetApprovalStatus(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.ApprovalStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetBizUnitId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.BizUnitId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetCn(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetDataDomainId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.DataDomainId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetDeleting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Deleting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetDes(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetGmtCreate(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetGmtModified(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetLastModifier(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetLastModifierName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetOfflining(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Offlining = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetOnlineStatus(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.OnlineStatus = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetOwner(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetPublishing(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Publishing = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetStatus(v int32) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Status = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetSubdividedType(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.SubdividedType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetSubmitting(v bool) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Submitting = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) SetType(v string) *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations {
	s.Type = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOBizProcessDTOSRefRelations) Validate() error {
	return dara.Validate(s)
}

type GetFactTableResponseBodyDataFactTableDTODataDomain struct {
	// The abbreviation of the data domain.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The ID of the business owner.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The name of the business owner.
	//
	// example:
	//
	// Sample user
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The business unit ID.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the data domain.
	//
	// example:
	//
	// 交易
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The ID of the data owner.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The name of the data owner.
	//
	// example:
	//
	// Sample user
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The data domain description.
	//
	// example:
	//
	// Transaction description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The full Chinese name of the data domain.
	//
	// example:
	//
	// Transaction/Payment
	FullCn *string `json:"FullCn,omitempty" xml:"FullCn,omitempty"`
	// The full English name of the data domain.
	//
	// example:
	//
	// trade/payment
	FullName *string `json:"FullName,omitempty" xml:"FullName,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The data domain ID.
	//
	// example:
	//
	// 214510
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the data domain.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the O&M owner.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The name of the O&M owner.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The ID of the parent data domain.
	//
	// example:
	//
	// 102
	ParentDataDomainId *int64 `json:"ParentDataDomainId,omitempty" xml:"ParentDataDomainId,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTODataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTODataDomain) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetAbbreviation(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetBizOwner(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetBizOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetBizUnitId(v int64) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetCn(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetDataOwner(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetDataOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetDes(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetFullCn(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.FullCn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetFullName(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.FullName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetGmtCreate(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetGmtModified(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetId(v int64) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetLastModifier(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetLastModifierName(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetName(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetOpsOwner(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetOpsOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetOwner(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetParentDataDomainId(v int64) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTODataDomain {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTODataDomain) Validate() error {
	return dara.Validate(s)
}

type GetFactTableResponseBodyDataFactTableDTOMainTable struct {
	// The main table description.
	//
	// example:
	//
	// Payment details
	Desc *string `json:"Desc,omitempty" xml:"Desc,omitempty"`
	// The globally unique identifier of the main table.
	//
	// example:
	//
	// odps_project_dev.payment
	Guid *string `json:"Guid,omitempty" xml:"Guid,omitempty"`
	// Indicates whether it is a parameterized view.
	//
	// example:
	//
	// false
	IsParamView *bool `json:"IsParamView,omitempty" xml:"IsParamView,omitempty"`
	// The modification timestamp of the main table.
	//
	// example:
	//
	// 1797559200000
	LastModifierTime *int64 `json:"LastModifierTime,omitempty" xml:"LastModifierTime,omitempty"`
	// The ID of the associated project.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The ID of the source main table.
	//
	// example:
	//
	// 920
	TableId *string `json:"TableId,omitempty" xml:"TableId,omitempty"`
	// The name of the main table.
	//
	// example:
	//
	// payment
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The type of the source logical table.
	//
	// example:
	//
	// 1
	TableType *int32 `json:"TableType,omitempty" xml:"TableType,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTOMainTable) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTOMainTable) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetDesc() *string {
	return s.Desc
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetGuid() *string {
	return s.Guid
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetIsParamView() *bool {
	return s.IsParamView
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetLastModifierTime() *int64 {
	return s.LastModifierTime
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetTableId() *string {
	return s.TableId
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetTableName() *string {
	return s.TableName
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) GetTableType() *int32 {
	return s.TableType
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetDesc(v string) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.Desc = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetGuid(v string) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.Guid = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetIsParamView(v bool) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.IsParamView = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetLastModifierTime(v int64) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.LastModifierTime = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetProjectId(v int64) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.ProjectId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetTableId(v string) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.TableId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetTableName(v string) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.TableName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) SetTableType(v int32) *GetFactTableResponseBodyDataFactTableDTOMainTable {
	s.TableType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOMainTable) Validate() error {
	return dara.Validate(s)
}

type GetFactTableResponseBodyDataFactTableDTOPkAttribute struct {
	// The data type of the field.
	//
	// example:
	//
	// BIGINT
	AttributeDataType *string `json:"AttributeDataType,omitempty" xml:"AttributeDataType,omitempty"`
	// Indicates whether the field is a partition field.
	//
	// example:
	//
	// false
	AttributeIsPartition *bool `json:"AttributeIsPartition,omitempty" xml:"AttributeIsPartition,omitempty"`
	// The calculation logic of the field.
	//
	// example:
	//
	// src.id
	AttributeLogic *string `json:"AttributeLogic,omitempty" xml:"AttributeLogic,omitempty"`
	// The scope of the field.
	//
	// example:
	//
	// public
	AttributeScope *string `json:"AttributeScope,omitempty" xml:"AttributeScope,omitempty"`
	// The order of the field.
	//
	// example:
	//
	// 1
	AttributeSeq *int32 `json:"AttributeSeq,omitempty" xml:"AttributeSeq,omitempty"`
	// The code of the attribute type.
	//
	// example:
	//
	// 1
	AttributeType *int32 `json:"AttributeType,omitempty" xml:"AttributeType,omitempty"`
	// The ID of the business owner.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The name of the business owner.
	//
	// example:
	//
	// Sample user
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The ID of the business activity to which the event belongs.
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// The Chinese name of the field.
	//
	// example:
	//
	// Payment number
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The ID of the data owner.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The name of the data owner.
	//
	// example:
	//
	// Sample user
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The description of the field.
	//
	// example:
	//
	// Payment number description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The list of dimension association information for the primary key field.
	DimRelationDTOList []*GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList `json:"DimRelationDTOList,omitempty" xml:"DimRelationDTOList,omitempty" type:"Repeated"`
	// The dimension ID.
	//
	// example:
	//
	// 223396
	DimensionId *int64 `json:"DimensionId,omitempty" xml:"DimensionId,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// Indicates whether a downstream dependency exists.
	//
	// example:
	//
	// false
	HasChildDependence *bool `json:"HasChildDependence,omitempty" xml:"HasChildDependence,omitempty"`
	// Indicates whether online attributes exist.
	//
	// example:
	//
	// true
	HasOnline *bool `json:"HasOnline,omitempty" xml:"HasOnline,omitempty"`
	// The popularity of the field.
	//
	// example:
	//
	// 1.5
	HotVal *float32 `json:"HotVal,omitempty" xml:"HotVal,omitempty"`
	// The ID of the field.
	//
	// example:
	//
	// 223391
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Indicates whether the field is a foreign key.
	//
	// example:
	//
	// false
	IsFk *bool `json:"IsFk,omitempty" xml:"IsFk,omitempty"`
	// Indicates whether the field has a non-null constraint.
	//
	// example:
	//
	// true
	IsNotNull *bool `json:"IsNotNull,omitempty" xml:"IsNotNull,omitempty"`
	// Indicates whether the field is a physical field.
	//
	// example:
	//
	// true
	IsPhysical *bool `json:"IsPhysical,omitempty" xml:"IsPhysical,omitempty"`
	// Indicates whether the field is a primary key.
	//
	// example:
	//
	// true
	IsPk *bool `json:"IsPk,omitempty" xml:"IsPk,omitempty"`
	// Indicates whether the field is duplicated with the parent dimension.
	//
	// example:
	//
	// false
	IsRepeat *bool `json:"IsRepeat,omitempty" xml:"IsRepeat,omitempty"`
	// Indicates whether the field has a unique constraint.
	//
	// example:
	//
	// true
	IsUnique *bool `json:"IsUnique,omitempty" xml:"IsUnique,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the last modifier.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The ID of the model to which the field belongs.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the field.
	//
	// example:
	//
	// c21c3ac0aof_id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the O&M owner.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The name of the O&M owner.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The partition sequence.
	//
	// example:
	//
	// 1
	PartitionSeq *int32 `json:"PartitionSeq,omitempty" xml:"PartitionSeq,omitempty"`
	// The time partition type.
	//
	// example:
	//
	// 1
	PartitionType *int32 `json:"PartitionType,omitempty" xml:"PartitionType,omitempty"`
	// Indicates whether the field is a recommended field.
	//
	// example:
	//
	// false
	Recommend *bool `json:"Recommend,omitempty" xml:"Recommend,omitempty"`
	// The remark of the field.
	//
	// example:
	//
	// Associated by customer code
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The validation status of the field.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The name of the source table.
	//
	// example:
	//
	// s_res_geo
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The dimension attribute type.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTOPkAttribute) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTOPkAttribute) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetAttributeDataType() *string {
	return s.AttributeDataType
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetAttributeIsPartition() *bool {
	return s.AttributeIsPartition
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetAttributeLogic() *string {
	return s.AttributeLogic
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetAttributeScope() *string {
	return s.AttributeScope
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetAttributeSeq() *int32 {
	return s.AttributeSeq
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetAttributeType() *int32 {
	return s.AttributeType
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetBizProcessId() *int64 {
	return s.BizProcessId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetCn() *string {
	return s.Cn
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetDes() *string {
	return s.Des
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetDimRelationDTOList() []*GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	return s.DimRelationDTOList
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetHasChildDependence() *bool {
	return s.HasChildDependence
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetHasOnline() *bool {
	return s.HasOnline
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetHotVal() *float32 {
	return s.HotVal
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetId() *int64 {
	return s.Id
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetIsFk() *bool {
	return s.IsFk
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetIsNotNull() *bool {
	return s.IsNotNull
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetIsPhysical() *bool {
	return s.IsPhysical
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetIsPk() *bool {
	return s.IsPk
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetIsRepeat() *bool {
	return s.IsRepeat
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetIsUnique() *bool {
	return s.IsUnique
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetName() *string {
	return s.Name
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetOwner() *string {
	return s.Owner
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetPartitionSeq() *int32 {
	return s.PartitionSeq
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetRecommend() *bool {
	return s.Recommend
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetRemark() *string {
	return s.Remark
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetStatus() *int32 {
	return s.Status
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetTable() *string {
	return s.Table
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) GetType() *int32 {
	return s.Type
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetAttributeDataType(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.AttributeDataType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetAttributeIsPartition(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.AttributeIsPartition = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetAttributeLogic(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.AttributeLogic = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetAttributeScope(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.AttributeScope = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetAttributeSeq(v int32) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.AttributeSeq = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetAttributeType(v int32) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.AttributeType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetBizOwner(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.BizOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetBizOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.BizOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetBizProcessId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.BizProcessId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetCn(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Cn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetDataOwner(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.DataOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetDataOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.DataOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetDes(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Des = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetDimRelationDTOList(v []*GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.DimRelationDTOList = v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetDimensionId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.DimensionId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetGmtCreate(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.GmtCreate = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetGmtModified(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.GmtModified = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetHasChildDependence(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.HasChildDependence = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetHasOnline(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.HasOnline = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetHotVal(v float32) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.HotVal = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Id = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetIsFk(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.IsFk = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetIsNotNull(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.IsNotNull = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetIsPhysical(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.IsPhysical = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetIsPk(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.IsPk = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetIsRepeat(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.IsRepeat = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetIsUnique(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.IsUnique = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetLastModifier(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.LastModifier = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetLastModifierName(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.LastModifierName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetModelId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.ModelId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetName(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Name = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetOpsOwner(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.OpsOwner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetOpsOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.OpsOwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetOwner(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Owner = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetOwnerName(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.OwnerName = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetPartitionSeq(v int32) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.PartitionSeq = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetPartitionType(v int32) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.PartitionType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetRecommend(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Recommend = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetRemark(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Remark = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetStatus(v int32) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Status = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetTable(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Table = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) SetType(v int32) *GetFactTableResponseBodyDataFactTableDTOPkAttribute {
	s.Type = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttribute) Validate() error {
	if s.DimRelationDTOList != nil {
		for _, item := range s.DimRelationDTOList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList struct {
	// The default value for the association.
	//
	// example:
	//
	// -1
	AttributeDefaultValue *string `json:"AttributeDefaultValue,omitempty" xml:"AttributeDefaultValue,omitempty"`
	// The ID of the logical attribute.
	//
	// example:
	//
	// 201
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The ID of the dimension to which it belongs.
	//
	// example:
	//
	// 223396
	DimId *int64 `json:"DimId,omitempty" xml:"DimId,omitempty"`
	// Indicates whether a dependency exists.
	//
	// example:
	//
	// true
	HaveDenepency *bool `json:"HaveDenepency,omitempty" xml:"HaveDenepency,omitempty"`
	// The ID of the referenced business object.
	//
	// example:
	//
	// 103
	RefBizObjectId *int64 `json:"RefBizObjectId,omitempty" xml:"RefBizObjectId,omitempty"`
	// The ID of the referenced dimension.
	//
	// example:
	//
	// 223396
	RefDimId *int64 `json:"RefDimId,omitempty" xml:"RefDimId,omitempty"`
	// The associated dimension role.
	//
	// example:
	//
	// buyer
	RefDimRole *string `json:"RefDimRole,omitempty" xml:"RefDimRole,omitempty"`
	// The Chinese name of the associated dimension role.
	//
	// example:
	//
	// Buyer
	RefDimRoleCn *string `json:"RefDimRoleCn,omitempty" xml:"RefDimRoleCn,omitempty"`
	// The mapping method for the dimension partition.
	//
	// example:
	//
	// TIME_ALIGN
	RefDimensionPartitionMappingType *string `json:"RefDimensionPartitionMappingType,omitempty" xml:"RefDimensionPartitionMappingType,omitempty"`
	// The handling method for unmatched associations.
	//
	// example:
	//
	// 0
	RelationType *int32 `json:"RelationType,omitempty" xml:"RelationType,omitempty"`
	// The ID of the tenant to which it belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GoString() string {
	return s.String()
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetAttributeDefaultValue() *string {
	return s.AttributeDefaultValue
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetDimId() *int64 {
	return s.DimId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetHaveDenepency() *bool {
	return s.HaveDenepency
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetRefBizObjectId() *int64 {
	return s.RefBizObjectId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetRefDimId() *int64 {
	return s.RefDimId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetRefDimRole() *string {
	return s.RefDimRole
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetRefDimRoleCn() *string {
	return s.RefDimRoleCn
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetRefDimensionPartitionMappingType() *string {
	return s.RefDimensionPartitionMappingType
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetRelationType() *int32 {
	return s.RelationType
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetAttributeDefaultValue(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.AttributeDefaultValue = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetAttributeId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.AttributeId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetDimId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.DimId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetHaveDenepency(v bool) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.HaveDenepency = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetRefBizObjectId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.RefBizObjectId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetRefDimId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.RefDimId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetRefDimRole(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.RefDimRole = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetRefDimRoleCn(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.RefDimRoleCn = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetRefDimensionPartitionMappingType(v string) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.RefDimensionPartitionMappingType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetRelationType(v int32) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.RelationType = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) SetTenantId(v int64) *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList {
	s.TenantId = &v
	return s
}

func (s *GetFactTableResponseBodyDataFactTableDTOPkAttributeDimRelationDTOList) Validate() error {
	return dara.Validate(s)
}
