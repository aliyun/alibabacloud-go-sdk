// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAtomicIndexResponseBody
	GetCode() *string
	SetData(v *GetAtomicIndexResponseBodyData) *GetAtomicIndexResponseBody
	GetData() *GetAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *GetAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAtomicIndexResponseBody
	GetSuccess() *bool
}

type GetAtomicIndexResponseBody struct {
	// The error code. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The atomic metric details.
	Data *GetAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAtomicIndexResponseBody) GetData() *GetAtomicIndexResponseBodyData {
	return s.Data
}

func (s *GetAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAtomicIndexResponseBody) SetCode(v string) *GetAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *GetAtomicIndexResponseBody) SetData(v *GetAtomicIndexResponseBodyData) *GetAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *GetAtomicIndexResponseBody) SetHttpStatusCode(v int32) *GetAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAtomicIndexResponseBody) SetMessage(v string) *GetAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *GetAtomicIndexResponseBody) SetRequestId(v string) *GetAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAtomicIndexResponseBody) SetSuccess(v bool) *GetAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *GetAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAtomicIndexResponseBodyData struct {
	// The approval ID.
	//
	// example:
	//
	// 123
	ApprovalProcessId *int64 `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status.
	//
	// example:
	//
	// INIT
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The calculation logic of the atomic metric.
	//
	// example:
	//
	// test
	AtomIndexLogic *string `json:"AtomIndexLogic,omitempty" xml:"AtomIndexLogic,omitempty"`
	// The atomic metric type. Valid values: PROTO (atomic metric) and DERIVED (derived atomic metric).
	//
	// example:
	//
	// PROTO
	AtomIndexType *string `json:"AtomIndexType,omitempty" xml:"AtomIndexType,omitempty"`
	// The list of calculation logics for each period of the atomic metric.
	AtomicIndexLogics []*GetAtomicIndexResponseBodyDataAtomicIndexLogics `json:"AtomicIndexLogics,omitempty" xml:"AtomicIndexLogics,omitempty" type:"Repeated"`
	// The business entity to which the atomic metric belongs.
	BizEntity *GetAtomicIndexResponseBodyDataBizEntity `json:"BizEntity,omitempty" xml:"BizEntity,omitempty" type:"Struct"`
	// The ID of the associated business entity.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// The identifier of the business owner.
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
	// The Chinese name of the associated business unit.
	//
	// example:
	//
	// 交易
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The ID of the associated business unit.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The name of the associated business unit.
	//
	// example:
	//
	// trade
	BizUnitName *string `json:"BizUnitName,omitempty" xml:"BizUnitName,omitempty"`
	// The Chinese name of the atomic metric.
	//
	// example:
	//
	// 支付笔数
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The data domain to which the atomic metric belongs.
	DataDomain *GetAtomicIndexResponseBodyDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The identifier of the data owner.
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
	// The data type of the atomic metric.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The description of the atomic metric.
	//
	// example:
	//
	// Description of payment count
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
	// The ID of the atomic metric.
	//
	// example:
	//
	// 223528
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether the atomic metric is accumulative.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// The identifier of the last modifier.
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
	// The compute logic switch.
	//
	// example:
	//
	// true
	LogicSwitch *bool `json:"LogicSwitch,omitempty" xml:"LogicSwitch,omitempty"`
	// The ID of the source model.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The type of the source model.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The name of the atomic metric.
	//
	// example:
	//
	// c21c3ac0aa
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The identifier of the O&M owner.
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
	// The identifier of the owner.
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
	// The list of parent atomic metric IDs.
	ParentIds []*int64 `json:"ParentIds,omitempty" xml:"ParentIds,omitempty" type:"Repeated"`
	// The list of period type codes for the atomic metric.
	PeriodTypes []*int32 `json:"PeriodTypes,omitempty" xml:"PeriodTypes,omitempty" type:"Repeated"`
	// The Chinese name of the associated project.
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
	// The name of the associated project.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The ID of the project to which the source model belongs.
	//
	// example:
	//
	// 7308813864180736
	SourceModelProjectId *int64 `json:"SourceModelProjectId,omitempty" xml:"SourceModelProjectId,omitempty"`
	// The source attribute path.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// The status code of the atomic metric.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the tenant.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The attribute ID of the time column.
	//
	// example:
	//
	// 302
	TimeColAttributeId *int64 `json:"TimeColAttributeId,omitempty" xml:"TimeColAttributeId,omitempty"`
	// The format of the time column.
	//
	// example:
	//
	// yyyyMMdd
	TimeColFormat *string `json:"TimeColFormat,omitempty" xml:"TimeColFormat,omitempty"`
	// The ID of the measurement unit.
	//
	// example:
	//
	// 8010
	UnitId *int64 `json:"UnitId,omitempty" xml:"UnitId,omitempty"`
	// The name of the measurement unit.
	//
	// example:
	//
	// Yuan
	UnitName *string `json:"UnitName,omitempty" xml:"UnitName,omitempty"`
	// The measurement unit type code.
	//
	// example:
	//
	// 0
	UnitType *int64 `json:"UnitType,omitempty" xml:"UnitType,omitempty"`
	// The list of attributes used by the atomic metric.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of fields used by the atomic metric.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s GetAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexResponseBodyData) GetApprovalProcessId() *int64 {
	return s.ApprovalProcessId
}

func (s *GetAtomicIndexResponseBodyData) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetAtomicIndexResponseBodyData) GetAtomIndexLogic() *string {
	return s.AtomIndexLogic
}

func (s *GetAtomicIndexResponseBodyData) GetAtomIndexType() *string {
	return s.AtomIndexType
}

func (s *GetAtomicIndexResponseBodyData) GetAtomicIndexLogics() []*GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	return s.AtomicIndexLogics
}

func (s *GetAtomicIndexResponseBodyData) GetBizEntity() *GetAtomicIndexResponseBodyDataBizEntity {
	return s.BizEntity
}

func (s *GetAtomicIndexResponseBodyData) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *GetAtomicIndexResponseBodyData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetAtomicIndexResponseBodyData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetAtomicIndexResponseBodyData) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetAtomicIndexResponseBodyData) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetAtomicIndexResponseBodyData) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *GetAtomicIndexResponseBodyData) GetCn() *string {
	return s.Cn
}

func (s *GetAtomicIndexResponseBodyData) GetDataDomain() *GetAtomicIndexResponseBodyDataDataDomain {
	return s.DataDomain
}

func (s *GetAtomicIndexResponseBodyData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetAtomicIndexResponseBodyData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetAtomicIndexResponseBodyData) GetDataType() *string {
	return s.DataType
}

func (s *GetAtomicIndexResponseBodyData) GetDes() *string {
	return s.Des
}

func (s *GetAtomicIndexResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAtomicIndexResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAtomicIndexResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexResponseBodyData) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *GetAtomicIndexResponseBodyData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetAtomicIndexResponseBodyData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetAtomicIndexResponseBodyData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetAtomicIndexResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetAtomicIndexResponseBodyData) GetModelType() *string {
	return s.ModelType
}

func (s *GetAtomicIndexResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetAtomicIndexResponseBodyData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetAtomicIndexResponseBodyData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetAtomicIndexResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetAtomicIndexResponseBodyData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetAtomicIndexResponseBodyData) GetParentIds() []*int64 {
	return s.ParentIds
}

func (s *GetAtomicIndexResponseBodyData) GetPeriodTypes() []*int32 {
	return s.PeriodTypes
}

func (s *GetAtomicIndexResponseBodyData) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *GetAtomicIndexResponseBodyData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetAtomicIndexResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetAtomicIndexResponseBodyData) GetSourceModelProjectId() *int64 {
	return s.SourceModelProjectId
}

func (s *GetAtomicIndexResponseBodyData) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetAtomicIndexResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *GetAtomicIndexResponseBodyData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetAtomicIndexResponseBodyData) GetTimeColAttributeId() *int64 {
	return s.TimeColAttributeId
}

func (s *GetAtomicIndexResponseBodyData) GetTimeColFormat() *string {
	return s.TimeColFormat
}

func (s *GetAtomicIndexResponseBodyData) GetUnitId() *int64 {
	return s.UnitId
}

func (s *GetAtomicIndexResponseBodyData) GetUnitName() *string {
	return s.UnitName
}

func (s *GetAtomicIndexResponseBodyData) GetUnitType() *int64 {
	return s.UnitType
}

func (s *GetAtomicIndexResponseBodyData) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetAtomicIndexResponseBodyData) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetAtomicIndexResponseBodyData) SetApprovalProcessId(v int64) *GetAtomicIndexResponseBodyData {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetApprovalStatus(v string) *GetAtomicIndexResponseBodyData {
	s.ApprovalStatus = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetAtomIndexLogic(v string) *GetAtomicIndexResponseBodyData {
	s.AtomIndexLogic = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetAtomIndexType(v string) *GetAtomicIndexResponseBodyData {
	s.AtomIndexType = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetAtomicIndexLogics(v []*GetAtomicIndexResponseBodyDataAtomicIndexLogics) *GetAtomicIndexResponseBodyData {
	s.AtomicIndexLogics = v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetBizEntity(v *GetAtomicIndexResponseBodyDataBizEntity) *GetAtomicIndexResponseBodyData {
	s.BizEntity = v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetBizEntityId(v int64) *GetAtomicIndexResponseBodyData {
	s.BizEntityId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetBizOwner(v string) *GetAtomicIndexResponseBodyData {
	s.BizOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetBizOwnerName(v string) *GetAtomicIndexResponseBodyData {
	s.BizOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetBizUnitCn(v string) *GetAtomicIndexResponseBodyData {
	s.BizUnitCn = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetBizUnitId(v int64) *GetAtomicIndexResponseBodyData {
	s.BizUnitId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetBizUnitName(v string) *GetAtomicIndexResponseBodyData {
	s.BizUnitName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetCn(v string) *GetAtomicIndexResponseBodyData {
	s.Cn = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetDataDomain(v *GetAtomicIndexResponseBodyDataDataDomain) *GetAtomicIndexResponseBodyData {
	s.DataDomain = v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetDataOwner(v string) *GetAtomicIndexResponseBodyData {
	s.DataOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetDataOwnerName(v string) *GetAtomicIndexResponseBodyData {
	s.DataOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetDataType(v string) *GetAtomicIndexResponseBodyData {
	s.DataType = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetDes(v string) *GetAtomicIndexResponseBodyData {
	s.Des = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetGmtCreate(v string) *GetAtomicIndexResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetGmtModified(v string) *GetAtomicIndexResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetId(v int64) *GetAtomicIndexResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetIsAccSum(v bool) *GetAtomicIndexResponseBodyData {
	s.IsAccSum = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetLastModifier(v string) *GetAtomicIndexResponseBodyData {
	s.LastModifier = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetLastModifierName(v string) *GetAtomicIndexResponseBodyData {
	s.LastModifierName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetLogicSwitch(v bool) *GetAtomicIndexResponseBodyData {
	s.LogicSwitch = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetModelId(v int64) *GetAtomicIndexResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetModelType(v string) *GetAtomicIndexResponseBodyData {
	s.ModelType = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetName(v string) *GetAtomicIndexResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetOpsOwner(v string) *GetAtomicIndexResponseBodyData {
	s.OpsOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetOpsOwnerName(v string) *GetAtomicIndexResponseBodyData {
	s.OpsOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetOwner(v string) *GetAtomicIndexResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetOwnerName(v string) *GetAtomicIndexResponseBodyData {
	s.OwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetParentIds(v []*int64) *GetAtomicIndexResponseBodyData {
	s.ParentIds = v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetPeriodTypes(v []*int32) *GetAtomicIndexResponseBodyData {
	s.PeriodTypes = v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetProjectCn(v string) *GetAtomicIndexResponseBodyData {
	s.ProjectCn = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetProjectId(v int64) *GetAtomicIndexResponseBodyData {
	s.ProjectId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetProjectName(v string) *GetAtomicIndexResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetSourceModelProjectId(v int64) *GetAtomicIndexResponseBodyData {
	s.SourceModelProjectId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetSourcePathAttribute(v string) *GetAtomicIndexResponseBodyData {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetStatus(v int32) *GetAtomicIndexResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetTenantId(v int64) *GetAtomicIndexResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetTimeColAttributeId(v int64) *GetAtomicIndexResponseBodyData {
	s.TimeColAttributeId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetTimeColFormat(v string) *GetAtomicIndexResponseBodyData {
	s.TimeColFormat = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetUnitId(v int64) *GetAtomicIndexResponseBodyData {
	s.UnitId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetUnitName(v string) *GetAtomicIndexResponseBodyData {
	s.UnitName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetUnitType(v int64) *GetAtomicIndexResponseBodyData {
	s.UnitType = &v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetUsedAttributes(v []*string) *GetAtomicIndexResponseBodyData {
	s.UsedAttributes = v
	return s
}

func (s *GetAtomicIndexResponseBodyData) SetUsedFields(v []*string) *GetAtomicIndexResponseBodyData {
	s.UsedFields = v
	return s
}

func (s *GetAtomicIndexResponseBodyData) Validate() error {
	if s.AtomicIndexLogics != nil {
		for _, item := range s.AtomicIndexLogics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.BizEntity != nil {
		if err := s.BizEntity.Validate(); err != nil {
			return err
		}
	}
	if s.DataDomain != nil {
		if err := s.DataDomain.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAtomicIndexResponseBodyDataAtomicIndexLogics struct {
	// The ID of the associated atomic metric.
	//
	// example:
	//
	// 123
	AtomIndexId *int64 `json:"AtomIndexId,omitempty" xml:"AtomIndexId,omitempty"`
	// The calculation logic of the atomic metric.
	//
	// example:
	//
	// test
	AtomIndexLogic *string `json:"AtomIndexLogic,omitempty" xml:"AtomIndexLogic,omitempty"`
	// The calculation logic of the atomic metric represented by the business unit and name.
	//
	// example:
	//
	// test
	AtomIndexLogicByBizUnitAndName *string `json:"AtomIndexLogicByBizUnitAndName,omitempty" xml:"AtomIndexLogicByBizUnitAndName,omitempty"`
	// The calculation logic of the atomic metric represented by the name.
	//
	// example:
	//
	// test
	AtomIndexLogicByName *string `json:"AtomIndexLogicByName,omitempty" xml:"AtomIndexLogicByName,omitempty"`
	// The name of the time column for the business process.
	//
	// example:
	//
	// col01
	BizProcessTimeColumnName *string `json:"BizProcessTimeColumnName,omitempty" xml:"BizProcessTimeColumnName,omitempty"`
	// The ID of the calculation logic.
	//
	// example:
	//
	// 12791683
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether the calculation logic is accumulative.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// The list of source IDs for the calculation logic.
	LogicSourceIds []*int64 `json:"LogicSourceIds,omitempty" xml:"LogicSourceIds,omitempty" type:"Repeated"`
	// The ID of the source model for the calculation logic.
	//
	// example:
	//
	// 1978
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The name of the source model for the calculation logic.
	//
	// example:
	//
	// tf-testacc-name82671
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The ID of the project to which the source model of the calculation logic belongs.
	//
	// example:
	//
	// 2928938
	ModelProjectId *int64 `json:"ModelProjectId,omitempty" xml:"ModelProjectId,omitempty"`
	// The type of the source model for the calculation logic.
	//
	// example:
	//
	// 55
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The list of parent atomic metric IDs.
	ParentAtomicIndexIds []*int64 `json:"ParentAtomicIndexIds,omitempty" xml:"ParentAtomicIndexIds,omitempty" type:"Repeated"`
	// The code of the period type corresponding to the calculation logic.
	//
	// example:
	//
	// 1
	PeriodType *int32 `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// The source attribute path of the calculation logic.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// The ID of the time column for the calculation logic.
	//
	// example:
	//
	// 302
	TimeColumn *int64 `json:"TimeColumn,omitempty" xml:"TimeColumn,omitempty"`
	// The name of the time column for the calculation logic.
	//
	// example:
	//
	// pay_time
	TimeColumnName *string `json:"TimeColumnName,omitempty" xml:"TimeColumnName,omitempty"`
	// The format of the time column for the calculation logic.
	//
	// example:
	//
	// yyyyMMdd
	TimeFormat *string `json:"TimeFormat,omitempty" xml:"TimeFormat,omitempty"`
	// The list of attributes used by the calculation logic.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of fields used by the calculation logic.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s GetAtomicIndexResponseBodyDataAtomicIndexLogics) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexResponseBodyDataAtomicIndexLogics) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetAtomIndexId() *int64 {
	return s.AtomIndexId
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetAtomIndexLogic() *string {
	return s.AtomIndexLogic
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetAtomIndexLogicByBizUnitAndName() *string {
	return s.AtomIndexLogicByBizUnitAndName
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetAtomIndexLogicByName() *string {
	return s.AtomIndexLogicByName
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetBizProcessTimeColumnName() *string {
	return s.BizProcessTimeColumnName
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetLogicSourceIds() []*int64 {
	return s.LogicSourceIds
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetModelName() *string {
	return s.ModelName
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetModelProjectId() *int64 {
	return s.ModelProjectId
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetModelType() *string {
	return s.ModelType
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetParentAtomicIndexIds() []*int64 {
	return s.ParentAtomicIndexIds
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetTimeColumn() *int64 {
	return s.TimeColumn
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetTimeColumnName() *string {
	return s.TimeColumnName
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetTimeFormat() *string {
	return s.TimeFormat
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetAtomIndexId(v int64) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.AtomIndexId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetAtomIndexLogic(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.AtomIndexLogic = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetAtomIndexLogicByBizUnitAndName(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.AtomIndexLogicByBizUnitAndName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetAtomIndexLogicByName(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.AtomIndexLogicByName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetBizProcessTimeColumnName(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.BizProcessTimeColumnName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetId(v int64) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetIsAccSum(v bool) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.IsAccSum = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetLogicSourceIds(v []*int64) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.LogicSourceIds = v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetModelId(v int64) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.ModelId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetModelName(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.ModelName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetModelProjectId(v int64) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.ModelProjectId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetModelType(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.ModelType = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetParentAtomicIndexIds(v []*int64) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.ParentAtomicIndexIds = v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetPeriodType(v int32) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.PeriodType = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetSourcePathAttribute(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetTimeColumn(v int64) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.TimeColumn = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetTimeColumnName(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.TimeColumnName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetTimeFormat(v string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.TimeFormat = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetUsedAttributes(v []*string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.UsedAttributes = v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) SetUsedFields(v []*string) *GetAtomicIndexResponseBodyDataAtomicIndexLogics {
	s.UsedFields = v
	return s
}

func (s *GetAtomicIndexResponseBodyDataAtomicIndexLogics) Validate() error {
	return dara.Validate(s)
}

type GetAtomicIndexResponseBodyDataBizEntity struct {
	// The approval process ID.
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
	// The identifier of the business owner.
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
	// The ID of the associated business unit.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the business entity.
	//
	// example:
	//
	// 支付事件
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The ID of the data domain to which the business entity belongs.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// The identifier of the data owner.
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
	// The description of the business entity.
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
	// The ID of the business entity.
	//
	// example:
	//
	// 223386
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The identifier of the last modifier.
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
	// The name of the business entity.
	//
	// example:
	//
	// c21c3ac0aof
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The online status of the business entity.
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The identifier of the O&M owner.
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
	// The identifier of the owner.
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
	// The status code of the business entity.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subdivided type of the business entity.
	//
	// example:
	//
	// BIZ_EVENT
	SubdividedType *string `json:"SubdividedType,omitempty" xml:"SubdividedType,omitempty"`
	// The ID of the tenant.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The type of the business entity.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetAtomicIndexResponseBodyDataBizEntity) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexResponseBodyDataBizEntity) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetCn() *string {
	return s.Cn
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetDes() *string {
	return s.Des
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetName() *string {
	return s.Name
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetOwner() *string {
	return s.Owner
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetStatus() *int32 {
	return s.Status
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) GetType() *string {
	return s.Type
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetApprovalProcessId(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetApprovalStatus(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.ApprovalStatus = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetBizOwner(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.BizOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetBizOwnerName(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.BizOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetBizUnitId(v int64) *GetAtomicIndexResponseBodyDataBizEntity {
	s.BizUnitId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetCn(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.Cn = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetDataDomainId(v int64) *GetAtomicIndexResponseBodyDataBizEntity {
	s.DataDomainId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetDataOwner(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.DataOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetDataOwnerName(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.DataOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetDes(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.Des = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetGmtCreate(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.GmtCreate = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetGmtModified(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.GmtModified = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetId(v int64) *GetAtomicIndexResponseBodyDataBizEntity {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetLastModifier(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.LastModifier = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetLastModifierName(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.LastModifierName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetName(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.Name = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetOnlineStatus(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.OnlineStatus = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetOpsOwner(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.OpsOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetOpsOwnerName(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.OpsOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetOwner(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.Owner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetOwnerName(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.OwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetStatus(v int32) *GetAtomicIndexResponseBodyDataBizEntity {
	s.Status = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetSubdividedType(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.SubdividedType = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetTenantId(v int64) *GetAtomicIndexResponseBodyDataBizEntity {
	s.TenantId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) SetType(v string) *GetAtomicIndexResponseBodyDataBizEntity {
	s.Type = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataBizEntity) Validate() error {
	return dara.Validate(s)
}

type GetAtomicIndexResponseBodyDataDataDomain struct {
	// The abbreviation of the data domain.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The identifier of the business owner.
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
	// The ID of the associated business unit.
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
	// The identifier of the data owner.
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
	// The full name of the data domain.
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
	// The identifier of the last modifier.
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
	// The name of the data endpoint.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The identifier of the O&M owner.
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
	// The identifier of the owner.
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
	// The ID of the tenant.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetAtomicIndexResponseBodyDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexResponseBodyDataDataDomain) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetName() *string {
	return s.Name
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetAbbreviation(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetBizOwner(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetBizOwnerName(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetBizUnitId(v int64) *GetAtomicIndexResponseBodyDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetCn(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.Cn = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetDataOwner(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetDataOwnerName(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetDes(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.Des = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetFullCn(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetFullName(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.FullName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetGmtCreate(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetGmtModified(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetId(v int64) *GetAtomicIndexResponseBodyDataDataDomain {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetLastModifier(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetLastModifierName(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetName(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.Name = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetOpsOwner(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetOpsOwnerName(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetOwner(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.Owner = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetOwnerName(v string) *GetAtomicIndexResponseBodyDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetParentDataDomainId(v int64) *GetAtomicIndexResponseBodyDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) SetTenantId(v int64) *GetAtomicIndexResponseBodyDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *GetAtomicIndexResponseBodyDataDataDomain) Validate() error {
	return dara.Validate(s)
}
