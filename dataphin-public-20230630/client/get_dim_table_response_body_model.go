// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDimTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetDimTableResponseBody
	GetCode() *string
	SetData(v *GetDimTableResponseBodyData) *GetDimTableResponseBody
	GetData() *GetDimTableResponseBodyData
	SetHttpStatusCode(v int32) *GetDimTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetDimTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetDimTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetDimTableResponseBody
	GetSuccess() *bool
}

type GetDimTableResponseBody struct {
	// The error code. OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The dimension table details.
	Data *GetDimTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetDimTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBody) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetDimTableResponseBody) GetData() *GetDimTableResponseBodyData {
	return s.Data
}

func (s *GetDimTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetDimTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetDimTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDimTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetDimTableResponseBody) SetCode(v string) *GetDimTableResponseBody {
	s.Code = &v
	return s
}

func (s *GetDimTableResponseBody) SetData(v *GetDimTableResponseBodyData) *GetDimTableResponseBody {
	s.Data = v
	return s
}

func (s *GetDimTableResponseBody) SetHttpStatusCode(v int32) *GetDimTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetDimTableResponseBody) SetMessage(v string) *GetDimTableResponseBody {
	s.Message = &v
	return s
}

func (s *GetDimTableResponseBody) SetRequestId(v string) *GetDimTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDimTableResponseBody) SetSuccess(v bool) *GetDimTableResponseBody {
	s.Success = &v
	return s
}

func (s *GetDimTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDimTableResponseBodyData struct {
	// The list of fields in the dimension table.
	AttributeList []*GetDimTableResponseBodyDataAttributeList `json:"AttributeList,omitempty" xml:"AttributeList,omitempty" type:"Repeated"`
	// The list of child dimensions.
	ChildDims []*GetDimTableResponseBodyDataChildDims `json:"ChildDims,omitempty" xml:"ChildDims,omitempty" type:"Repeated"`
	// The basic information about the dimension table.
	DimDTO *GetDimTableResponseBodyDataDimDTO `json:"DimDTO,omitempty" xml:"DimDTO,omitempty" type:"Struct"`
	// The scheduling configuration string.
	//
	// example:
	//
	// {"modelId":223396,"basicInfo":{"logicalTableName":"dim_c21c3ac0an","operatorType":"ONE_SERVICE_SQL"}}
	LogicalTableScheduleConfigJson *string `json:"LogicalTableScheduleConfigJson,omitempty" xml:"LogicalTableScheduleConfigJson,omitempty"`
	// The parent dimension information.
	ParentDim *GetDimTableResponseBodyDataParentDim `json:"ParentDim,omitempty" xml:"ParentDim,omitempty" type:"Struct"`
}

func (s GetDimTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyData) GetAttributeList() []*GetDimTableResponseBodyDataAttributeList {
	return s.AttributeList
}

func (s *GetDimTableResponseBodyData) GetChildDims() []*GetDimTableResponseBodyDataChildDims {
	return s.ChildDims
}

func (s *GetDimTableResponseBodyData) GetDimDTO() *GetDimTableResponseBodyDataDimDTO {
	return s.DimDTO
}

func (s *GetDimTableResponseBodyData) GetLogicalTableScheduleConfigJson() *string {
	return s.LogicalTableScheduleConfigJson
}

func (s *GetDimTableResponseBodyData) GetParentDim() *GetDimTableResponseBodyDataParentDim {
	return s.ParentDim
}

func (s *GetDimTableResponseBodyData) SetAttributeList(v []*GetDimTableResponseBodyDataAttributeList) *GetDimTableResponseBodyData {
	s.AttributeList = v
	return s
}

func (s *GetDimTableResponseBodyData) SetChildDims(v []*GetDimTableResponseBodyDataChildDims) *GetDimTableResponseBodyData {
	s.ChildDims = v
	return s
}

func (s *GetDimTableResponseBodyData) SetDimDTO(v *GetDimTableResponseBodyDataDimDTO) *GetDimTableResponseBodyData {
	s.DimDTO = v
	return s
}

func (s *GetDimTableResponseBodyData) SetLogicalTableScheduleConfigJson(v string) *GetDimTableResponseBodyData {
	s.LogicalTableScheduleConfigJson = &v
	return s
}

func (s *GetDimTableResponseBodyData) SetParentDim(v *GetDimTableResponseBodyDataParentDim) *GetDimTableResponseBodyData {
	s.ParentDim = v
	return s
}

func (s *GetDimTableResponseBodyData) Validate() error {
	if s.AttributeList != nil {
		for _, item := range s.AttributeList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ChildDims != nil {
		for _, item := range s.ChildDims {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DimDTO != nil {
		if err := s.DimDTO.Validate(); err != nil {
			return err
		}
	}
	if s.ParentDim != nil {
		if err := s.ParentDim.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDimTableResponseBodyDataAttributeList struct {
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
	// The ID of the business process to which the event belongs.
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// The Chinese name of the field.
	//
	// example:
	//
	// 客户编号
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
	// Customer ID description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The list of dimension association information for the field.
	DimRelationDTOList []*GetDimTableResponseBodyDataAttributeListDimRelationDTOList `json:"DimRelationDTOList,omitempty" xml:"DimRelationDTOList,omitempty" type:"Repeated"`
	// The ID of the dimension.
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
	// 223397
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Indicates whether the field is a foreign key.
	//
	// example:
	//
	// false
	IsFk *bool `json:"IsFk,omitempty" xml:"IsFk,omitempty"`
	// Indicates whether the field has a not null constraint.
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
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the field.
	//
	// example:
	//
	// c21c3ac0aon_id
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
	// The sequence of the partition.
	//
	// example:
	//
	// 1
	PartitionSeq *int32 `json:"PartitionSeq,omitempty" xml:"PartitionSeq,omitempty"`
	// The type of the time partition.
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The type code of the field.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetDimTableResponseBodyDataAttributeList) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataAttributeList) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataAttributeList) GetAttributeDataType() *string {
	return s.AttributeDataType
}

func (s *GetDimTableResponseBodyDataAttributeList) GetAttributeIsPartition() *bool {
	return s.AttributeIsPartition
}

func (s *GetDimTableResponseBodyDataAttributeList) GetAttributeLogic() *string {
	return s.AttributeLogic
}

func (s *GetDimTableResponseBodyDataAttributeList) GetAttributeScope() *string {
	return s.AttributeScope
}

func (s *GetDimTableResponseBodyDataAttributeList) GetAttributeSeq() *int32 {
	return s.AttributeSeq
}

func (s *GetDimTableResponseBodyDataAttributeList) GetAttributeType() *int32 {
	return s.AttributeType
}

func (s *GetDimTableResponseBodyDataAttributeList) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDimTableResponseBodyDataAttributeList) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDimTableResponseBodyDataAttributeList) GetBizProcessId() *int64 {
	return s.BizProcessId
}

func (s *GetDimTableResponseBodyDataAttributeList) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataAttributeList) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDimTableResponseBodyDataAttributeList) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDimTableResponseBodyDataAttributeList) GetDes() *string {
	return s.Des
}

func (s *GetDimTableResponseBodyDataAttributeList) GetDimRelationDTOList() []*GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	return s.DimRelationDTOList
}

func (s *GetDimTableResponseBodyDataAttributeList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetDimTableResponseBodyDataAttributeList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDimTableResponseBodyDataAttributeList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDimTableResponseBodyDataAttributeList) GetHasChildDependence() *bool {
	return s.HasChildDependence
}

func (s *GetDimTableResponseBodyDataAttributeList) GetHasOnline() *bool {
	return s.HasOnline
}

func (s *GetDimTableResponseBodyDataAttributeList) GetHotVal() *float32 {
	return s.HotVal
}

func (s *GetDimTableResponseBodyDataAttributeList) GetId() *int64 {
	return s.Id
}

func (s *GetDimTableResponseBodyDataAttributeList) GetIsFk() *bool {
	return s.IsFk
}

func (s *GetDimTableResponseBodyDataAttributeList) GetIsNotNull() *bool {
	return s.IsNotNull
}

func (s *GetDimTableResponseBodyDataAttributeList) GetIsPhysical() *bool {
	return s.IsPhysical
}

func (s *GetDimTableResponseBodyDataAttributeList) GetIsPk() *bool {
	return s.IsPk
}

func (s *GetDimTableResponseBodyDataAttributeList) GetIsRepeat() *bool {
	return s.IsRepeat
}

func (s *GetDimTableResponseBodyDataAttributeList) GetIsUnique() *bool {
	return s.IsUnique
}

func (s *GetDimTableResponseBodyDataAttributeList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDimTableResponseBodyDataAttributeList) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDimTableResponseBodyDataAttributeList) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDimTableResponseBodyDataAttributeList) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataAttributeList) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDimTableResponseBodyDataAttributeList) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDimTableResponseBodyDataAttributeList) GetOwner() *string {
	return s.Owner
}

func (s *GetDimTableResponseBodyDataAttributeList) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDimTableResponseBodyDataAttributeList) GetPartitionSeq() *int32 {
	return s.PartitionSeq
}

func (s *GetDimTableResponseBodyDataAttributeList) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *GetDimTableResponseBodyDataAttributeList) GetRecommend() *bool {
	return s.Recommend
}

func (s *GetDimTableResponseBodyDataAttributeList) GetRemark() *string {
	return s.Remark
}

func (s *GetDimTableResponseBodyDataAttributeList) GetStatus() *int32 {
	return s.Status
}

func (s *GetDimTableResponseBodyDataAttributeList) GetTable() *string {
	return s.Table
}

func (s *GetDimTableResponseBodyDataAttributeList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataAttributeList) GetType() *int32 {
	return s.Type
}

func (s *GetDimTableResponseBodyDataAttributeList) SetAttributeDataType(v string) *GetDimTableResponseBodyDataAttributeList {
	s.AttributeDataType = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetAttributeIsPartition(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.AttributeIsPartition = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetAttributeLogic(v string) *GetDimTableResponseBodyDataAttributeList {
	s.AttributeLogic = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetAttributeScope(v string) *GetDimTableResponseBodyDataAttributeList {
	s.AttributeScope = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetAttributeSeq(v int32) *GetDimTableResponseBodyDataAttributeList {
	s.AttributeSeq = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetAttributeType(v int32) *GetDimTableResponseBodyDataAttributeList {
	s.AttributeType = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetBizOwner(v string) *GetDimTableResponseBodyDataAttributeList {
	s.BizOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetBizOwnerName(v string) *GetDimTableResponseBodyDataAttributeList {
	s.BizOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetBizProcessId(v int64) *GetDimTableResponseBodyDataAttributeList {
	s.BizProcessId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetCn(v string) *GetDimTableResponseBodyDataAttributeList {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetDataOwner(v string) *GetDimTableResponseBodyDataAttributeList {
	s.DataOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetDataOwnerName(v string) *GetDimTableResponseBodyDataAttributeList {
	s.DataOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetDes(v string) *GetDimTableResponseBodyDataAttributeList {
	s.Des = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetDimRelationDTOList(v []*GetDimTableResponseBodyDataAttributeListDimRelationDTOList) *GetDimTableResponseBodyDataAttributeList {
	s.DimRelationDTOList = v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetDimensionId(v int64) *GetDimTableResponseBodyDataAttributeList {
	s.DimensionId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetGmtCreate(v string) *GetDimTableResponseBodyDataAttributeList {
	s.GmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetGmtModified(v string) *GetDimTableResponseBodyDataAttributeList {
	s.GmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetHasChildDependence(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.HasChildDependence = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetHasOnline(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.HasOnline = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetHotVal(v float32) *GetDimTableResponseBodyDataAttributeList {
	s.HotVal = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetId(v int64) *GetDimTableResponseBodyDataAttributeList {
	s.Id = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetIsFk(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.IsFk = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetIsNotNull(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.IsNotNull = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetIsPhysical(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.IsPhysical = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetIsPk(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.IsPk = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetIsRepeat(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.IsRepeat = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetIsUnique(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.IsUnique = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetLastModifier(v string) *GetDimTableResponseBodyDataAttributeList {
	s.LastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetLastModifierName(v string) *GetDimTableResponseBodyDataAttributeList {
	s.LastModifierName = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetModelId(v int64) *GetDimTableResponseBodyDataAttributeList {
	s.ModelId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetName(v string) *GetDimTableResponseBodyDataAttributeList {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetOpsOwner(v string) *GetDimTableResponseBodyDataAttributeList {
	s.OpsOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetOpsOwnerName(v string) *GetDimTableResponseBodyDataAttributeList {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetOwner(v string) *GetDimTableResponseBodyDataAttributeList {
	s.Owner = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetOwnerName(v string) *GetDimTableResponseBodyDataAttributeList {
	s.OwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetPartitionSeq(v int32) *GetDimTableResponseBodyDataAttributeList {
	s.PartitionSeq = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetPartitionType(v int32) *GetDimTableResponseBodyDataAttributeList {
	s.PartitionType = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetRecommend(v bool) *GetDimTableResponseBodyDataAttributeList {
	s.Recommend = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetRemark(v string) *GetDimTableResponseBodyDataAttributeList {
	s.Remark = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetStatus(v int32) *GetDimTableResponseBodyDataAttributeList {
	s.Status = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetTable(v string) *GetDimTableResponseBodyDataAttributeList {
	s.Table = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetTenantId(v int64) *GetDimTableResponseBodyDataAttributeList {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) SetType(v int32) *GetDimTableResponseBodyDataAttributeList {
	s.Type = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeList) Validate() error {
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

type GetDimTableResponseBodyDataAttributeListDimRelationDTOList struct {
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
	// The ID of the associated dimension.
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
	// 买家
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDimTableResponseBodyDataAttributeListDimRelationDTOList) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetAttributeDefaultValue() *string {
	return s.AttributeDefaultValue
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetDimId() *int64 {
	return s.DimId
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetHaveDenepency() *bool {
	return s.HaveDenepency
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetRefBizObjectId() *int64 {
	return s.RefBizObjectId
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimId() *int64 {
	return s.RefDimId
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimRole() *string {
	return s.RefDimRole
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimRoleCn() *string {
	return s.RefDimRoleCn
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetRefDimensionPartitionMappingType() *string {
	return s.RefDimensionPartitionMappingType
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetRelationType() *int32 {
	return s.RelationType
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetAttributeDefaultValue(v string) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.AttributeDefaultValue = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetAttributeId(v int64) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.AttributeId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetDimId(v int64) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.DimId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetHaveDenepency(v bool) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.HaveDenepency = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetRefBizObjectId(v int64) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefBizObjectId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimId(v int64) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimRole(v string) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimRole = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimRoleCn(v string) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimRoleCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetRefDimensionPartitionMappingType(v string) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RefDimensionPartitionMappingType = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetRelationType(v int32) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.RelationType = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) SetTenantId(v int64) *GetDimTableResponseBodyDataAttributeListDimRelationDTOList {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataAttributeListDimRelationDTOList) Validate() error {
	return dara.Validate(s)
}

type GetDimTableResponseBodyDataChildDims struct {
	// The list of fields in the child dimension.
	AttributeList []*GetDimTableResponseBodyDataChildDimsAttributeList `json:"AttributeList,omitempty" xml:"AttributeList,omitempty" type:"Repeated"`
	// The Chinese name of the child dimension.
	//
	// example:
	//
	// 城市
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The ID of the child dimension.
	//
	// example:
	//
	// 406
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the child dimension.
	//
	// example:
	//
	// dim_city
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetDimTableResponseBodyDataChildDims) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataChildDims) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataChildDims) GetAttributeList() []*GetDimTableResponseBodyDataChildDimsAttributeList {
	return s.AttributeList
}

func (s *GetDimTableResponseBodyDataChildDims) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataChildDims) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDimTableResponseBodyDataChildDims) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataChildDims) SetAttributeList(v []*GetDimTableResponseBodyDataChildDimsAttributeList) *GetDimTableResponseBodyDataChildDims {
	s.AttributeList = v
	return s
}

func (s *GetDimTableResponseBodyDataChildDims) SetCn(v string) *GetDimTableResponseBodyDataChildDims {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDims) SetModelId(v int64) *GetDimTableResponseBodyDataChildDims {
	s.ModelId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDims) SetName(v string) *GetDimTableResponseBodyDataChildDims {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDims) Validate() error {
	if s.AttributeList != nil {
		for _, item := range s.AttributeList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDimTableResponseBodyDataChildDimsAttributeList struct {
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
	// The ID of the business process to which the event belongs.
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// The Chinese name of the field.
	//
	// example:
	//
	// 客户编号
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
	// Customer ID description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The list of dimension relation information for the child dimension field.
	DimRelationDTOList []*GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList `json:"DimRelationDTOList,omitempty" xml:"DimRelationDTOList,omitempty" type:"Repeated"`
	// The ID of the dimension.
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
	// 223397
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Indicates whether the field is a foreign key.
	//
	// example:
	//
	// false
	IsFk *bool `json:"IsFk,omitempty" xml:"IsFk,omitempty"`
	// Indicates whether the field has a not null constraint.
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
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the field.
	//
	// example:
	//
	// c21c3ac0aon_id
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
	// The sequence of the partition.
	//
	// example:
	//
	// 1
	PartitionSeq *int32 `json:"PartitionSeq,omitempty" xml:"PartitionSeq,omitempty"`
	// The type of the time partition.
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The type code of the field.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetDimTableResponseBodyDataChildDimsAttributeList) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataChildDimsAttributeList) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetAttributeDataType() *string {
	return s.AttributeDataType
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetAttributeIsPartition() *bool {
	return s.AttributeIsPartition
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetAttributeLogic() *string {
	return s.AttributeLogic
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetAttributeScope() *string {
	return s.AttributeScope
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetAttributeSeq() *int32 {
	return s.AttributeSeq
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetAttributeType() *int32 {
	return s.AttributeType
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetBizProcessId() *int64 {
	return s.BizProcessId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetDes() *string {
	return s.Des
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetDimRelationDTOList() []*GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	return s.DimRelationDTOList
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetHasChildDependence() *bool {
	return s.HasChildDependence
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetHasOnline() *bool {
	return s.HasOnline
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetHotVal() *float32 {
	return s.HotVal
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetId() *int64 {
	return s.Id
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetIsFk() *bool {
	return s.IsFk
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetIsNotNull() *bool {
	return s.IsNotNull
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetIsPhysical() *bool {
	return s.IsPhysical
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetIsPk() *bool {
	return s.IsPk
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetIsRepeat() *bool {
	return s.IsRepeat
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetIsUnique() *bool {
	return s.IsUnique
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetOwner() *string {
	return s.Owner
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetPartitionSeq() *int32 {
	return s.PartitionSeq
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetRecommend() *bool {
	return s.Recommend
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetRemark() *string {
	return s.Remark
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetStatus() *int32 {
	return s.Status
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetTable() *string {
	return s.Table
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) GetType() *int32 {
	return s.Type
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetAttributeDataType(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.AttributeDataType = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetAttributeIsPartition(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.AttributeIsPartition = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetAttributeLogic(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.AttributeLogic = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetAttributeScope(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.AttributeScope = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetAttributeSeq(v int32) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.AttributeSeq = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetAttributeType(v int32) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.AttributeType = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetBizOwner(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.BizOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetBizOwnerName(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.BizOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetBizProcessId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.BizProcessId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetCn(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetDataOwner(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.DataOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetDataOwnerName(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.DataOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetDes(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Des = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetDimRelationDTOList(v []*GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.DimRelationDTOList = v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetDimensionId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.DimensionId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetGmtCreate(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.GmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetGmtModified(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.GmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetHasChildDependence(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.HasChildDependence = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetHasOnline(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.HasOnline = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetHotVal(v float32) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.HotVal = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Id = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetIsFk(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.IsFk = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetIsNotNull(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.IsNotNull = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetIsPhysical(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.IsPhysical = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetIsPk(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.IsPk = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetIsRepeat(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.IsRepeat = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetIsUnique(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.IsUnique = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetLastModifier(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.LastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetLastModifierName(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.LastModifierName = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetModelId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.ModelId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetName(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetOpsOwner(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.OpsOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetOpsOwnerName(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetOwner(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Owner = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetOwnerName(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.OwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetPartitionSeq(v int32) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.PartitionSeq = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetPartitionType(v int32) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.PartitionType = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetRecommend(v bool) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Recommend = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetRemark(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Remark = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetStatus(v int32) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Status = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetTable(v string) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Table = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetTenantId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) SetType(v int32) *GetDimTableResponseBodyDataChildDimsAttributeList {
	s.Type = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeList) Validate() error {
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

type GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList struct {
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
	// The ID of the associated dimension.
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
	// 买家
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetAttributeDefaultValue() *string {
	return s.AttributeDefaultValue
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetDimId() *int64 {
	return s.DimId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetHaveDenepency() *bool {
	return s.HaveDenepency
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetRefBizObjectId() *int64 {
	return s.RefBizObjectId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetRefDimId() *int64 {
	return s.RefDimId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetRefDimRole() *string {
	return s.RefDimRole
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetRefDimRoleCn() *string {
	return s.RefDimRoleCn
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetRefDimensionPartitionMappingType() *string {
	return s.RefDimensionPartitionMappingType
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetRelationType() *int32 {
	return s.RelationType
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetAttributeDefaultValue(v string) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.AttributeDefaultValue = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetAttributeId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.AttributeId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetDimId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.DimId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetHaveDenepency(v bool) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.HaveDenepency = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetRefBizObjectId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.RefBizObjectId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetRefDimId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.RefDimId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetRefDimRole(v string) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.RefDimRole = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetRefDimRoleCn(v string) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.RefDimRoleCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetRefDimensionPartitionMappingType(v string) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.RefDimensionPartitionMappingType = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetRelationType(v int32) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.RelationType = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) SetTenantId(v int64) *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataChildDimsAttributeListDimRelationDTOList) Validate() error {
	return dara.Validate(s)
}

type GetDimTableResponseBodyDataDimDTO struct {
	// Specifies whether version upgrade is allowed.
	//
	// example:
	//
	// false
	AllowRebuild *bool `json:"AllowRebuild,omitempty" xml:"AllowRebuild,omitempty"`
	// The ID of the asset owner.
	//
	// example:
	//
	// 10001
	AssetOwnerId *string `json:"AssetOwnerId,omitempty" xml:"AssetOwnerId,omitempty"`
	// The name of the asset owner.
	//
	// example:
	//
	// Sample user
	AssetOwnerName *string `json:"AssetOwnerName,omitempty" xml:"AssetOwnerName,omitempty"`
	// The ID of the dimension mapping attribute.
	//
	// example:
	//
	// 223397
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The business object ID.
	//
	// example:
	//
	// 103
	BizObjectId *int64 `json:"BizObjectId,omitempty" xml:"BizObjectId,omitempty"`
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
	// The Chinese name of the business unit.
	//
	// example:
	//
	// 交易
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The ID of the business unit.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The English name of the business unit.
	//
	// example:
	//
	// trade
	BizUnitName *string `json:"BizUnitName,omitempty" xml:"BizUnitName,omitempty"`
	// The list of dimensions.
	BridgeDimIds []*int64 `json:"BridgeDimIds,omitempty" xml:"BridgeDimIds,omitempty" type:"Repeated"`
	// The Chinese name of the dimension table.
	//
	// example:
	//
	// 客户维度
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The type of the mapping column.
	//
	// example:
	//
	// BIGINT
	ColumnDataType *string `json:"ColumnDataType,omitempty" xml:"ColumnDataType,omitempty"`
	// The calculation method of the dimension.
	//
	// example:
	//
	// AUTO
	ComputeType *string `json:"ComputeType,omitempty" xml:"ComputeType,omitempty"`
	// The data domain information.
	DataDomain *GetDimTableResponseBodyDataDimDTODataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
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
	// The partitioning policy for derived metrics.
	//
	// example:
	//
	// bizdate
	DerivedIndexPartition *string `json:"DerivedIndexPartition,omitempty" xml:"DerivedIndexPartition,omitempty"`
	// The description of the dimension table.
	//
	// example:
	//
	// Customer dimension description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The archiving logic.
	//
	// example:
	//
	// ds<\"20260101\"
	DesignArchiveLogic *string `json:"DesignArchiveLogic,omitempty" xml:"DesignArchiveLogic,omitempty"`
	// The design creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	DesignGmtCreate *string `json:"DesignGmtCreate,omitempty" xml:"DesignGmtCreate,omitempty"`
	// The design modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	DesignGmtModified *string `json:"DesignGmtModified,omitempty" xml:"DesignGmtModified,omitempty"`
	// Specifies whether archiving is enabled.
	//
	// example:
	//
	// false
	DesignIsArchive *bool `json:"DesignIsArchive,omitempty" xml:"DesignIsArchive,omitempty"`
	// The ID of the last design modifier.
	//
	// example:
	//
	// 10001
	DesignLastModifier *string `json:"DesignLastModifier,omitempty" xml:"DesignLastModifier,omitempty"`
	// The design lifecycle.
	//
	// example:
	//
	// 365
	DesignLifecycle *int32 `json:"DesignLifecycle,omitempty" xml:"DesignLifecycle,omitempty"`
	// The ID of the design owner.
	//
	// example:
	//
	// 10001
	DesignOwner *string `json:"DesignOwner,omitempty" xml:"DesignOwner,omitempty"`
	// The design status.
	//
	// example:
	//
	// SUBMITTED
	DesignStatus *string `json:"DesignStatus,omitempty" xml:"DesignStatus,omitempty"`
	// The development owner ID.
	//
	// example:
	//
	// 10001
	DevOwnerId *string `json:"DevOwnerId,omitempty" xml:"DevOwnerId,omitempty"`
	// The name of the development owner.
	//
	// example:
	//
	// Sample user
	DevOwnerName *string `json:"DevOwnerName,omitempty" xml:"DevOwnerName,omitempty"`
	// The description of the dimension column.
	//
	// example:
	//
	// Customer identifier
	DimColumnDesc *string `json:"DimColumnDesc,omitempty" xml:"DimColumnDesc,omitempty"`
	// The name of the dimension column.
	//
	// example:
	//
	// customer_id
	DimColumnName *string `json:"DimColumnName,omitempty" xml:"DimColumnName,omitempty"`
	// The name of the dimension primary key.
	//
	// example:
	//
	// c21c3ac0aon_id
	DimensionPk *string `json:"DimensionPk,omitempty" xml:"DimensionPk,omitempty"`
	// The Chinese name of the dimension primary key.
	//
	// example:
	//
	// 客户编号
	DimensionPkCn *string `json:"DimensionPkCn,omitempty" xml:"DimensionPkCn,omitempty"`
	// The data type of the primary key.
	//
	// example:
	//
	// BIGINT
	DimensionPkDataType *string `json:"DimensionPkDataType,omitempty" xml:"DimensionPkDataType,omitempty"`
	// The ID of the primary key attribute.
	//
	// example:
	//
	// 223397
	DimensionPkId *int64 `json:"DimensionPkId,omitempty" xml:"DimensionPkId,omitempty"`
	// The calculation logic of the primary key.
	//
	// example:
	//
	// SELECT src.rpc_id
	DimensionPkLogic *string `json:"DimensionPkLogic,omitempty" xml:"DimensionPkLogic,omitempty"`
	// The source table of the primary key.
	//
	// example:
	//
	// s_res_geo
	DimensionPkSourceTable *string `json:"DimensionPkSourceTable,omitempty" xml:"DimensionPkSourceTable,omitempty"`
	// The type of the dimension.
	//
	// example:
	//
	// NORMAL
	DimensionType *string `json:"DimensionType,omitempty" xml:"DimensionType,omitempty"`
	// The list of dimension enumeration values.
	EnumDimensionValueList []*GetDimTableResponseBodyDataDimDTOEnumDimensionValueList `json:"EnumDimensionValueList,omitempty" xml:"EnumDimensionValueList,omitempty" type:"Repeated"`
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
	// Specifies whether a production dimension already exists.
	//
	// example:
	//
	// true
	HasProdDimTable *bool `json:"HasProdDimTable,omitempty" xml:"HasProdDimTable,omitempty"`
	// The ID of the dimension table.
	//
	// example:
	//
	// 223396
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether it is a composite primary key.
	//
	// example:
	//
	// false
	IsCompositePk *bool `json:"IsCompositePk,omitempty" xml:"IsCompositePk,omitempty"`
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
	// The dimension hierarchy configuration information.
	LevelConfig *GetDimTableResponseBodyDataDimDTOLevelConfig `json:"LevelConfig,omitempty" xml:"LevelConfig,omitempty" type:"Struct"`
	// The main dimension ID.
	//
	// example:
	//
	// 401
	MainDimId *int64 `json:"MainDimId,omitempty" xml:"MainDimId,omitempty"`
	// The English name of the dimension table.
	//
	// example:
	//
	// dim_c21c3ac0an
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether publishing is required.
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
	// The parent dimension ID.
	//
	// example:
	//
	// 405
	ParentDimensionId *int64 `json:"ParentDimensionId,omitempty" xml:"ParentDimensionId,omitempty"`
	// The dimension calculation period.
	//
	// example:
	//
	// DAY
	PeriodType *string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// Specifies whether the physical column exists.
	//
	// example:
	//
	// true
	PhysicalColumnExist *bool `json:"PhysicalColumnExist,omitempty" xml:"PhysicalColumnExist,omitempty"`
	// The Chinese name of the project.
	//
	// example:
	//
	// Transaction development project
	ProjectCn *string `json:"ProjectCn,omitempty" xml:"ProjectCn,omitempty"`
	// The ID of the project.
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
	// The Chinese name of the metric dimension role.
	//
	// example:
	//
	// 买家
	RoleCnForIndex *string `json:"RoleCnForIndex,omitempty" xml:"RoleCnForIndex,omitempty"`
	// The metric dimension role.
	//
	// example:
	//
	// buyer
	RoleForIndex *string `json:"RoleForIndex,omitempty" xml:"RoleForIndex,omitempty"`
	// The development status.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDimTableResponseBodyDataDimDTO) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataDimDTO) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataDimDTO) GetAllowRebuild() *bool {
	return s.AllowRebuild
}

func (s *GetDimTableResponseBodyDataDimDTO) GetAssetOwnerId() *string {
	return s.AssetOwnerId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetAssetOwnerName() *string {
	return s.AssetOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetBizObjectId() *int64 {
	return s.BizObjectId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDimTableResponseBodyDataDimDTO) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetDimTableResponseBodyDataDimDTO) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetBridgeDimIds() []*int64 {
	return s.BridgeDimIds
}

func (s *GetDimTableResponseBodyDataDimDTO) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataDimDTO) GetColumnDataType() *string {
	return s.ColumnDataType
}

func (s *GetDimTableResponseBodyDataDimDTO) GetComputeType() *string {
	return s.ComputeType
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDataDomain() *GetDimTableResponseBodyDataDimDTODataDomain {
	return s.DataDomain
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDerivedIndexPartition() *string {
	return s.DerivedIndexPartition
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDes() *string {
	return s.Des
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignArchiveLogic() *string {
	return s.DesignArchiveLogic
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignGmtCreate() *string {
	return s.DesignGmtCreate
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignGmtModified() *string {
	return s.DesignGmtModified
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignIsArchive() *bool {
	return s.DesignIsArchive
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignLastModifier() *string {
	return s.DesignLastModifier
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignLifecycle() *int32 {
	return s.DesignLifecycle
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignOwner() *string {
	return s.DesignOwner
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDesignStatus() *string {
	return s.DesignStatus
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDevOwnerId() *string {
	return s.DevOwnerId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDevOwnerName() *string {
	return s.DevOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimColumnDesc() *string {
	return s.DimColumnDesc
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimColumnName() *string {
	return s.DimColumnName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimensionPk() *string {
	return s.DimensionPk
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimensionPkCn() *string {
	return s.DimensionPkCn
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimensionPkDataType() *string {
	return s.DimensionPkDataType
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimensionPkId() *int64 {
	return s.DimensionPkId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimensionPkLogic() *string {
	return s.DimensionPkLogic
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimensionPkSourceTable() *string {
	return s.DimensionPkSourceTable
}

func (s *GetDimTableResponseBodyDataDimDTO) GetDimensionType() *string {
	return s.DimensionType
}

func (s *GetDimTableResponseBodyDataDimDTO) GetEnumDimensionValueList() []*GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	return s.EnumDimensionValueList
}

func (s *GetDimTableResponseBodyDataDimDTO) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDimTableResponseBodyDataDimDTO) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDimTableResponseBodyDataDimDTO) GetHasProdDimTable() *bool {
	return s.HasProdDimTable
}

func (s *GetDimTableResponseBodyDataDimDTO) GetId() *int64 {
	return s.Id
}

func (s *GetDimTableResponseBodyDataDimDTO) GetIsCompositePk() *bool {
	return s.IsCompositePk
}

func (s *GetDimTableResponseBodyDataDimDTO) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDimTableResponseBodyDataDimDTO) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetLevelConfig() *GetDimTableResponseBodyDataDimDTOLevelConfig {
	return s.LevelConfig
}

func (s *GetDimTableResponseBodyDataDimDTO) GetMainDimId() *int64 {
	return s.MainDimId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataDimDTO) GetNeedPublish() *bool {
	return s.NeedPublish
}

func (s *GetDimTableResponseBodyDataDimDTO) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDimTableResponseBodyDataDimDTO) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetOwner() *string {
	return s.Owner
}

func (s *GetDimTableResponseBodyDataDimDTO) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetParentDimensionId() *int64 {
	return s.ParentDimensionId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetPeriodType() *string {
	return s.PeriodType
}

func (s *GetDimTableResponseBodyDataDimDTO) GetPhysicalColumnExist() *bool {
	return s.PhysicalColumnExist
}

func (s *GetDimTableResponseBodyDataDimDTO) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *GetDimTableResponseBodyDataDimDTO) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetDimTableResponseBodyDataDimDTO) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetDimTableResponseBodyDataDimDTO) GetRoleCnForIndex() *string {
	return s.RoleCnForIndex
}

func (s *GetDimTableResponseBodyDataDimDTO) GetRoleForIndex() *string {
	return s.RoleForIndex
}

func (s *GetDimTableResponseBodyDataDimDTO) GetStatus() *int32 {
	return s.Status
}

func (s *GetDimTableResponseBodyDataDimDTO) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataDimDTO) SetAllowRebuild(v bool) *GetDimTableResponseBodyDataDimDTO {
	s.AllowRebuild = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetAssetOwnerId(v string) *GetDimTableResponseBodyDataDimDTO {
	s.AssetOwnerId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetAssetOwnerName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.AssetOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetAttributeId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.AttributeId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetBizObjectId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.BizObjectId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetBizOwner(v string) *GetDimTableResponseBodyDataDimDTO {
	s.BizOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetBizOwnerName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.BizOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetBizUnitCn(v string) *GetDimTableResponseBodyDataDimDTO {
	s.BizUnitCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetBizUnitId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.BizUnitId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetBizUnitName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.BizUnitName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetBridgeDimIds(v []*int64) *GetDimTableResponseBodyDataDimDTO {
	s.BridgeDimIds = v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetCn(v string) *GetDimTableResponseBodyDataDimDTO {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetColumnDataType(v string) *GetDimTableResponseBodyDataDimDTO {
	s.ColumnDataType = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetComputeType(v string) *GetDimTableResponseBodyDataDimDTO {
	s.ComputeType = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDataDomain(v *GetDimTableResponseBodyDataDimDTODataDomain) *GetDimTableResponseBodyDataDimDTO {
	s.DataDomain = v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDataOwner(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DataOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDataOwnerName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DataOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDerivedIndexPartition(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DerivedIndexPartition = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDes(v string) *GetDimTableResponseBodyDataDimDTO {
	s.Des = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignArchiveLogic(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DesignArchiveLogic = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignGmtCreate(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DesignGmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignGmtModified(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DesignGmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignIsArchive(v bool) *GetDimTableResponseBodyDataDimDTO {
	s.DesignIsArchive = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignLastModifier(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DesignLastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignLifecycle(v int32) *GetDimTableResponseBodyDataDimDTO {
	s.DesignLifecycle = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignOwner(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DesignOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDesignStatus(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DesignStatus = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDevOwnerId(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DevOwnerId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDevOwnerName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DevOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimColumnDesc(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimColumnDesc = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimColumnName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimColumnName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimensionPk(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimensionPk = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimensionPkCn(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimensionPkCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimensionPkDataType(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimensionPkDataType = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimensionPkId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.DimensionPkId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimensionPkLogic(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimensionPkLogic = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimensionPkSourceTable(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimensionPkSourceTable = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetDimensionType(v string) *GetDimTableResponseBodyDataDimDTO {
	s.DimensionType = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetEnumDimensionValueList(v []*GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) *GetDimTableResponseBodyDataDimDTO {
	s.EnumDimensionValueList = v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetGmtCreate(v string) *GetDimTableResponseBodyDataDimDTO {
	s.GmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetGmtModified(v string) *GetDimTableResponseBodyDataDimDTO {
	s.GmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetHasProdDimTable(v bool) *GetDimTableResponseBodyDataDimDTO {
	s.HasProdDimTable = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.Id = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetIsCompositePk(v bool) *GetDimTableResponseBodyDataDimDTO {
	s.IsCompositePk = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetLastModifier(v string) *GetDimTableResponseBodyDataDimDTO {
	s.LastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetLastModifierName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.LastModifierName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetLevelConfig(v *GetDimTableResponseBodyDataDimDTOLevelConfig) *GetDimTableResponseBodyDataDimDTO {
	s.LevelConfig = v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetMainDimId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.MainDimId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetNeedPublish(v bool) *GetDimTableResponseBodyDataDimDTO {
	s.NeedPublish = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetOpsOwner(v string) *GetDimTableResponseBodyDataDimDTO {
	s.OpsOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetOpsOwnerName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetOwner(v string) *GetDimTableResponseBodyDataDimDTO {
	s.Owner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetOwnerName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.OwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetParentDimensionId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.ParentDimensionId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetPeriodType(v string) *GetDimTableResponseBodyDataDimDTO {
	s.PeriodType = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetPhysicalColumnExist(v bool) *GetDimTableResponseBodyDataDimDTO {
	s.PhysicalColumnExist = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetProjectCn(v string) *GetDimTableResponseBodyDataDimDTO {
	s.ProjectCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetProjectId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.ProjectId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetProjectName(v string) *GetDimTableResponseBodyDataDimDTO {
	s.ProjectName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetRoleCnForIndex(v string) *GetDimTableResponseBodyDataDimDTO {
	s.RoleCnForIndex = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetRoleForIndex(v string) *GetDimTableResponseBodyDataDimDTO {
	s.RoleForIndex = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetStatus(v int32) *GetDimTableResponseBodyDataDimDTO {
	s.Status = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) SetTenantId(v int64) *GetDimTableResponseBodyDataDimDTO {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTO) Validate() error {
	if s.DataDomain != nil {
		if err := s.DataDomain.Validate(); err != nil {
			return err
		}
	}
	if s.EnumDimensionValueList != nil {
		for _, item := range s.EnumDimensionValueList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.LevelConfig != nil {
		if err := s.LevelConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDimTableResponseBodyDataDimDTODataDomain struct {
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
	// The ID of the business unit.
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
	// The description of the data domain.
	//
	// example:
	//
	// Transaction description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The full Chinese name of the data domain.
	//
	// example:
	//
	// 交易/支付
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
	// The ID of the data domain.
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDimTableResponseBodyDataDimDTODataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataDimDTODataDomain) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetDes() *string {
	return s.Des
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetAbbreviation(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetBizOwner(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetBizOwnerName(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetBizUnitId(v int64) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetCn(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetDataOwner(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetDataOwnerName(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetDes(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.Des = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetFullCn(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.FullCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetFullName(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.FullName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetGmtCreate(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetGmtModified(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetId(v int64) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.Id = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetLastModifier(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetLastModifierName(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetName(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetOpsOwner(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetOpsOwnerName(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetOwner(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.Owner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetOwnerName(v string) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetParentDataDomainId(v int64) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) SetTenantId(v int64) *GetDimTableResponseBodyDataDimDTODataDomain {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTODataDomain) Validate() error {
	return dara.Validate(s)
}

type GetDimTableResponseBodyDataDimDTOEnumDimensionValueList struct {
	// The Chinese name of the enumeration member.
	//
	// example:
	//
	// 已支付
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The description of the enumeration member.
	//
	// example:
	//
	// Paid status description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The ID of the dimension.
	//
	// example:
	//
	// 223396
	DimensionId *int64 `json:"DimensionId,omitempty" xml:"DimensionId,omitempty"`
	// The description of the enumeration value.
	//
	// example:
	//
	// Paid
	EnumDesc *string `json:"EnumDesc,omitempty" xml:"EnumDesc,omitempty"`
	// The enumeration code.
	//
	// example:
	//
	// PAID
	EnumValue *string `json:"EnumValue,omitempty" xml:"EnumValue,omitempty"`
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
	// The ID of the enumeration member.
	//
	// example:
	//
	// 630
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
	// The English name of the enumeration member.
	//
	// example:
	//
	// paid
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetDes() *string {
	return s.Des
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetEnumDesc() *string {
	return s.EnumDesc
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetEnumValue() *string {
	return s.EnumValue
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetId() *int64 {
	return s.Id
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetOwner() *string {
	return s.Owner
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetCn(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetDes(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.Des = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetDimensionId(v int64) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.DimensionId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetEnumDesc(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.EnumDesc = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetEnumValue(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.EnumValue = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetGmtCreate(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.GmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetGmtModified(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.GmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetId(v int64) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.Id = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetLastModifier(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.LastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetLastModifierName(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.LastModifierName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetName(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetOwner(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.Owner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetOwnerName(v string) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.OwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) SetTenantId(v int64) *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOEnumDimensionValueList) Validate() error {
	return dara.Validate(s)
}

type GetDimTableResponseBodyDataDimDTOLevelConfig struct {
	// The name of the child node field.
	//
	// example:
	//
	// id
	ChildFieldName *string `json:"ChildFieldName,omitempty" xml:"ChildFieldName,omitempty"`
	// The Chinese name of the hierarchy configuration.
	//
	// example:
	//
	// Region hierarchy
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The description of the hierarchy configuration.
	//
	// example:
	//
	// Region hierarchy description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The list of dimensions.
	DimensionList []*int64 `json:"DimensionList,omitempty" xml:"DimensionList,omitempty" type:"Repeated"`
	// The default value for empty hierarchy levels.
	//
	// example:
	//
	// Uncategorized
	EmptyLevelDefaultValue *string `json:"EmptyLevelDefaultValue,omitempty" xml:"EmptyLevelDefaultValue,omitempty"`
	// The filter condition for the hierarchy.
	//
	// example:
	//
	// level>0
	FilterCondition *string `json:"FilterCondition,omitempty" xml:"FilterCondition,omitempty"`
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
	// Specifies whether the hierarchy includes leaf nodes.
	//
	// example:
	//
	// true
	HasLeaf *bool `json:"HasLeaf,omitempty" xml:"HasLeaf,omitempty"`
	// The ID of the hierarchy configuration.
	//
	// example:
	//
	// 631
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last modifier.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The maximum number of levels.
	//
	// example:
	//
	// 3
	MaxLevel *int32 `json:"MaxLevel,omitempty" xml:"MaxLevel,omitempty"`
	// The name of the intermediate table for the hierarchy.
	//
	// example:
	//
	// dim_geo_mid
	MidTableName *string `json:"MidTableName,omitempty" xml:"MidTableName,omitempty"`
	// The English name of the hierarchy configuration.
	//
	// example:
	//
	// region
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The Chinese name of the naming field.
	//
	// example:
	//
	// Region name
	NamingFieldCn *string `json:"NamingFieldCn,omitempty" xml:"NamingFieldCn,omitempty"`
	// The English name of the naming field.
	//
	// example:
	//
	// name
	NamingFieldName *string `json:"NamingFieldName,omitempty" xml:"NamingFieldName,omitempty"`
	// The ID of the owner.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name of the parent node field.
	//
	// example:
	//
	// parent_id
	ParentFieldName *string `json:"ParentFieldName,omitempty" xml:"ParentFieldName,omitempty"`
	// The ID of the project.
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
	// The condition for the root node.
	//
	// example:
	//
	// parent_id=0
	RootCondition *string `json:"RootCondition,omitempty" xml:"RootCondition,omitempty"`
	// The source primary key field.
	//
	// example:
	//
	// id
	SourcePk *string `json:"SourcePk,omitempty" xml:"SourcePk,omitempty"`
	// The Chinese name of the source primary key.
	//
	// example:
	//
	// Region code
	SourcePkCn *string `json:"SourcePkCn,omitempty" xml:"SourcePkCn,omitempty"`
	// The data type of the source primary key.
	//
	// example:
	//
	// BIGINT
	SourcePkDataType *string `json:"SourcePkDataType,omitempty" xml:"SourcePkDataType,omitempty"`
	// The source table for the hierarchy.
	//
	// example:
	//
	// s_res_geo
	SourceTableName *string `json:"SourceTableName,omitempty" xml:"SourceTableName,omitempty"`
	// The development status.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDimTableResponseBodyDataDimDTOLevelConfig) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataDimDTOLevelConfig) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetChildFieldName() *string {
	return s.ChildFieldName
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetDes() *string {
	return s.Des
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetDimensionList() []*int64 {
	return s.DimensionList
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetEmptyLevelDefaultValue() *string {
	return s.EmptyLevelDefaultValue
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetFilterCondition() *string {
	return s.FilterCondition
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetHasLeaf() *bool {
	return s.HasLeaf
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetId() *int64 {
	return s.Id
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetMaxLevel() *int32 {
	return s.MaxLevel
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetMidTableName() *string {
	return s.MidTableName
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetNamingFieldCn() *string {
	return s.NamingFieldCn
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetNamingFieldName() *string {
	return s.NamingFieldName
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetOwner() *string {
	return s.Owner
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetParentFieldName() *string {
	return s.ParentFieldName
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetRootCondition() *string {
	return s.RootCondition
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetSourcePk() *string {
	return s.SourcePk
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetSourcePkCn() *string {
	return s.SourcePkCn
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetSourcePkDataType() *string {
	return s.SourcePkDataType
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetSourceTableName() *string {
	return s.SourceTableName
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetStatus() *int32 {
	return s.Status
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetChildFieldName(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.ChildFieldName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetCn(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetDes(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.Des = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetDimensionList(v []*int64) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.DimensionList = v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetEmptyLevelDefaultValue(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.EmptyLevelDefaultValue = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetFilterCondition(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.FilterCondition = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetGmtCreate(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.GmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetGmtModified(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.GmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetHasLeaf(v bool) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.HasLeaf = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetId(v int64) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.Id = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetLastModifier(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.LastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetMaxLevel(v int32) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.MaxLevel = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetMidTableName(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.MidTableName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetName(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetNamingFieldCn(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.NamingFieldCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetNamingFieldName(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.NamingFieldName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetOwner(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.Owner = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetParentFieldName(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.ParentFieldName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetProjectId(v int64) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.ProjectId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetProjectName(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.ProjectName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetRootCondition(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.RootCondition = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetSourcePk(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.SourcePk = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetSourcePkCn(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.SourcePkCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetSourcePkDataType(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.SourcePkDataType = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetSourceTableName(v string) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.SourceTableName = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetStatus(v int32) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.Status = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) SetTenantId(v int64) *GetDimTableResponseBodyDataDimDTOLevelConfig {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataDimDTOLevelConfig) Validate() error {
	return dara.Validate(s)
}

type GetDimTableResponseBodyDataParentDim struct {
	// The list of fields of the parent dimension.
	AttributeList []*GetDimTableResponseBodyDataParentDimAttributeList `json:"AttributeList,omitempty" xml:"AttributeList,omitempty" type:"Repeated"`
	// The Chinese name of the parent dimension.
	//
	// example:
	//
	// 省份
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The parent dimension ID.
	//
	// example:
	//
	// 405
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the parent dimension.
	//
	// example:
	//
	// dim_province
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetDimTableResponseBodyDataParentDim) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataParentDim) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataParentDim) GetAttributeList() []*GetDimTableResponseBodyDataParentDimAttributeList {
	return s.AttributeList
}

func (s *GetDimTableResponseBodyDataParentDim) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataParentDim) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDimTableResponseBodyDataParentDim) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataParentDim) SetAttributeList(v []*GetDimTableResponseBodyDataParentDimAttributeList) *GetDimTableResponseBodyDataParentDim {
	s.AttributeList = v
	return s
}

func (s *GetDimTableResponseBodyDataParentDim) SetCn(v string) *GetDimTableResponseBodyDataParentDim {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDim) SetModelId(v int64) *GetDimTableResponseBodyDataParentDim {
	s.ModelId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDim) SetName(v string) *GetDimTableResponseBodyDataParentDim {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDim) Validate() error {
	if s.AttributeList != nil {
		for _, item := range s.AttributeList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDimTableResponseBodyDataParentDimAttributeList struct {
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
	// The ID of the business process to which the event belongs.
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// The Chinese name of the field.
	//
	// example:
	//
	// 客户编号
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
	// Customer ID description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The list of dimension relation information for the parent dimension field.
	DimRelationDTOList []*GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList `json:"DimRelationDTOList,omitempty" xml:"DimRelationDTOList,omitempty" type:"Repeated"`
	// The ID of the dimension.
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
	// 223397
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Indicates whether the field is a foreign key.
	//
	// example:
	//
	// false
	IsFk *bool `json:"IsFk,omitempty" xml:"IsFk,omitempty"`
	// Indicates whether the field has a not null constraint.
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
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the field.
	//
	// example:
	//
	// c21c3ac0aon_id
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
	// The sequence of the partition.
	//
	// example:
	//
	// 1
	PartitionSeq *int32 `json:"PartitionSeq,omitempty" xml:"PartitionSeq,omitempty"`
	// The type of the time partition.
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The type code of the field.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetDimTableResponseBodyDataParentDimAttributeList) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataParentDimAttributeList) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetAttributeDataType() *string {
	return s.AttributeDataType
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetAttributeIsPartition() *bool {
	return s.AttributeIsPartition
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetAttributeLogic() *string {
	return s.AttributeLogic
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetAttributeScope() *string {
	return s.AttributeScope
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetAttributeSeq() *int32 {
	return s.AttributeSeq
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetAttributeType() *int32 {
	return s.AttributeType
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetBizProcessId() *int64 {
	return s.BizProcessId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetCn() *string {
	return s.Cn
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetDes() *string {
	return s.Des
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetDimRelationDTOList() []*GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	return s.DimRelationDTOList
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetHasChildDependence() *bool {
	return s.HasChildDependence
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetHasOnline() *bool {
	return s.HasOnline
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetHotVal() *float32 {
	return s.HotVal
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetId() *int64 {
	return s.Id
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetIsFk() *bool {
	return s.IsFk
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetIsNotNull() *bool {
	return s.IsNotNull
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetIsPhysical() *bool {
	return s.IsPhysical
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetIsPk() *bool {
	return s.IsPk
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetIsRepeat() *bool {
	return s.IsRepeat
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetIsUnique() *bool {
	return s.IsUnique
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetName() *string {
	return s.Name
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetOwner() *string {
	return s.Owner
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetPartitionSeq() *int32 {
	return s.PartitionSeq
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetRecommend() *bool {
	return s.Recommend
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetRemark() *string {
	return s.Remark
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetStatus() *int32 {
	return s.Status
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetTable() *string {
	return s.Table
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) GetType() *int32 {
	return s.Type
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetAttributeDataType(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.AttributeDataType = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetAttributeIsPartition(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.AttributeIsPartition = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetAttributeLogic(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.AttributeLogic = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetAttributeScope(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.AttributeScope = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetAttributeSeq(v int32) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.AttributeSeq = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetAttributeType(v int32) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.AttributeType = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetBizOwner(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.BizOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetBizOwnerName(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.BizOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetBizProcessId(v int64) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.BizProcessId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetCn(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Cn = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetDataOwner(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.DataOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetDataOwnerName(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.DataOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetDes(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Des = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetDimRelationDTOList(v []*GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.DimRelationDTOList = v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetDimensionId(v int64) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.DimensionId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetGmtCreate(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.GmtCreate = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetGmtModified(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.GmtModified = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetHasChildDependence(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.HasChildDependence = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetHasOnline(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.HasOnline = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetHotVal(v float32) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.HotVal = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetId(v int64) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Id = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetIsFk(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.IsFk = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetIsNotNull(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.IsNotNull = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetIsPhysical(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.IsPhysical = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetIsPk(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.IsPk = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetIsRepeat(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.IsRepeat = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetIsUnique(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.IsUnique = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetLastModifier(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.LastModifier = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetLastModifierName(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.LastModifierName = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetModelId(v int64) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.ModelId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetName(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Name = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetOpsOwner(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.OpsOwner = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetOpsOwnerName(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetOwner(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Owner = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetOwnerName(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.OwnerName = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetPartitionSeq(v int32) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.PartitionSeq = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetPartitionType(v int32) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.PartitionType = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetRecommend(v bool) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Recommend = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetRemark(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Remark = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetStatus(v int32) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Status = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetTable(v string) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Table = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetTenantId(v int64) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) SetType(v int32) *GetDimTableResponseBodyDataParentDimAttributeList {
	s.Type = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeList) Validate() error {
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

type GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList struct {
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
	// The ID of the associated dimension.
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
	// 买家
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
	// The ID of the tenant to which the item belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GoString() string {
	return s.String()
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetAttributeDefaultValue() *string {
	return s.AttributeDefaultValue
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetDimId() *int64 {
	return s.DimId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetHaveDenepency() *bool {
	return s.HaveDenepency
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetRefBizObjectId() *int64 {
	return s.RefBizObjectId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetRefDimId() *int64 {
	return s.RefDimId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetRefDimRole() *string {
	return s.RefDimRole
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetRefDimRoleCn() *string {
	return s.RefDimRoleCn
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetRefDimensionPartitionMappingType() *string {
	return s.RefDimensionPartitionMappingType
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetRelationType() *int32 {
	return s.RelationType
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetAttributeDefaultValue(v string) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.AttributeDefaultValue = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetAttributeId(v int64) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.AttributeId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetDimId(v int64) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.DimId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetHaveDenepency(v bool) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.HaveDenepency = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetRefBizObjectId(v int64) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.RefBizObjectId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetRefDimId(v int64) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.RefDimId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetRefDimRole(v string) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.RefDimRole = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetRefDimRoleCn(v string) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.RefDimRoleCn = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetRefDimensionPartitionMappingType(v string) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.RefDimensionPartitionMappingType = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetRelationType(v int32) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.RelationType = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) SetTenantId(v int64) *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList {
	s.TenantId = &v
	return s
}

func (s *GetDimTableResponseBodyDataParentDimAttributeListDimRelationDTOList) Validate() error {
	return dara.Validate(s)
}
