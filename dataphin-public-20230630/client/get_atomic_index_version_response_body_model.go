// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAtomicIndexVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAtomicIndexVersionResponseBody
	GetCode() *string
	SetData(v *GetAtomicIndexVersionResponseBodyData) *GetAtomicIndexVersionResponseBody
	GetData() *GetAtomicIndexVersionResponseBodyData
	SetHttpStatusCode(v int32) *GetAtomicIndexVersionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetAtomicIndexVersionResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAtomicIndexVersionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAtomicIndexVersionResponseBody
	GetSuccess() *bool
}

type GetAtomicIndexVersionResponseBody struct {
	// The error code. A value of OK indicates that the request is normal.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The snapshot and version information of the atomic metric for the specified version. For the version number, see VersionDTO.Version.
	Data *GetAtomicIndexVersionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetAtomicIndexVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionResponseBody) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAtomicIndexVersionResponseBody) GetData() *GetAtomicIndexVersionResponseBodyData {
	return s.Data
}

func (s *GetAtomicIndexVersionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAtomicIndexVersionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAtomicIndexVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAtomicIndexVersionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAtomicIndexVersionResponseBody) SetCode(v string) *GetAtomicIndexVersionResponseBody {
	s.Code = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBody) SetData(v *GetAtomicIndexVersionResponseBodyData) *GetAtomicIndexVersionResponseBody {
	s.Data = v
	return s
}

func (s *GetAtomicIndexVersionResponseBody) SetHttpStatusCode(v int32) *GetAtomicIndexVersionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBody) SetMessage(v string) *GetAtomicIndexVersionResponseBody {
	s.Message = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBody) SetRequestId(v string) *GetAtomicIndexVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBody) SetSuccess(v bool) *GetAtomicIndexVersionResponseBody {
	s.Success = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAtomicIndexVersionResponseBodyData struct {
	// The flow instance identity associated upon entering the approval process. This parameter can be empty if no approval is initiated.
	//
	// example:
	//
	// 901
	ApprovalProcessId *int64 `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status. This parameter is returned when an approval record exists. Valid values:
	//
	// - INIT: Initial.
	//
	// - APPROVING: Approving.
	//
	// - AGREE: Approved.
	//
	// - REJECT: Rejected.
	//
	// - FAILED: Failed.
	//
	// - REVOKE: Revoked.
	//
	// example:
	//
	// INIT
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The aggregation or derived calculation method. If multiple calculation logics exist, view them by item in AtomicIndexLogics.
	//
	// example:
	//
	// COUNT(fct_c21c3ac0af.rpc_amount)
	AtomIndexLogic *string `json:"AtomIndexLogic,omitempty" xml:"AtomIndexLogic,omitempty"`
	// The type of the atomic metric. Valid values:
	//
	// - PROTO: Common atomic metric.
	//
	// - DERIVED: Derived atomic metric.
	//
	// example:
	//
	// PROTO
	AtomIndexType *string `json:"AtomIndexType,omitempty" xml:"AtomIndexType,omitempty"`
	// The calculation logic of the atomic metric for each period. Select the corresponding item based on PeriodType. For common metrics, view the source table. For derived atomic metrics, view the referenced parent metrics.
	AtomicIndexLogics []*GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics `json:"AtomicIndexLogics,omitempty" xml:"AtomicIndexLogics,omitempty" type:"Repeated"`
	// The information about the associated business entity. Type distinguishes between business objects and business activities, and SubdividedType provides the subdivided type.
	BizEntity *GetAtomicIndexVersionResponseBodyDataBizEntity `json:"BizEntity,omitempty" xml:"BizEntity,omitempty" type:"Struct"`
	// The identifier of the associated business object or business activity. For entity categories, refer to BizEntity.Type.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// The entity category code in legacy records. This field may be empty. To distinguish between business objects and business activities, use BizEntity.Type.
	//
	// example:
	//
	// 1
	BizEntityType *int64 `json:"BizEntityType,omitempty" xml:"BizEntityType,omitempty"`
	// The identifier of the user responsible for the business definition.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The display name of the business owner for this record. Use BizOwner to identify the user.
	//
	// example:
	//
	// Sample user
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The Chinese name used to display the business unit. Use BizUnitId for queries.
	//
	// example:
	//
	// 交易
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The identifier of the business unit to which the entity belongs. This can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The English name that identifies the business unit to which the object belongs. This may differ from the project name.
	//
	// example:
	//
	// trade
	BizUnitName *string `json:"BizUnitName,omitempty" xml:"BizUnitName,omitempty"`
	// The Chinese name used to display the atomic metric in the console. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// 支付笔数
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The information about the data domain to which the entity belongs, including the current level identifier, name, and parent data domain identifier. This can be used to locate business ownership.
	DataDomain *GetAtomicIndexVersionResponseBodyDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The identifier of the user responsible for data management.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The display name of the data owner for this record. Use DataOwner to identify the user.
	//
	// example:
	//
	// Sample user
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The data type of the calculation result, such as BIGINT, DOUBLE, or STRING. The specific data type is determined by the metric definition and the computing engine.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The business meaning or usage instructions of the atomic metric. This field can be empty if not specified.
	//
	// example:
	//
	// Description of the number of payments
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The time when the record was first created. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time when the record was last updated. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The object ID used to query the details of the atomic metric. Pass this value to the Id parameter of GetAtomicIndex.
	//
	// example:
	//
	// 223528
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether the calculation method supports accumulation. A value of true indicates that accumulation is supported. A value of false indicates that the calculation results cannot be directly accumulated.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// The identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the user who last modified this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// Specifies whether compute logic is configured. If the value is true, view the itemized logic by period. If the value is false, queries from the same source may not have available groups.
	//
	// example:
	//
	// true
	LogicSwitch *bool `json:"LogicSwitch,omitempty" xml:"LogicSwitch,omitempty"`
	// The ID of the source logical table. Select GetDimTable or GetFactTable based on ModelType and pass this value as ModelId. Composite logic may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The type of the source logical table. Valid values:
	//
	// - DIM: Dimension table.
	//
	// - DWD: Fact table.
	//
	// This is used to select the source details API operation.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The English name of the atomic metric. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0aa
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The identifier of the user responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user ID of the current owner. This may differ from the creator after personnel changes.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for this record. Use Owner to identify the user.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The list of parent atomic metric IDs associated with the derived atomic metric. This field can be empty for common metrics. For period-based dependencies, refer to AtomicIndexLogics.
	ParentIds []*int64 `json:"ParentIds,omitempty" xml:"ParentIds,omitempty" type:"Repeated"`
	// The list of available calculation period types for the metric, such as 1 day, 2 hours, or 3 minutes. The specific logic is distinguished by the PeriodType in AtomicIndexLogics.
	PeriodTypes []*int32 `json:"PeriodTypes,omitempty" xml:"PeriodTypes,omitempty" type:"Repeated"`
	// The display name of the project to which the object belongs.
	//
	// example:
	//
	// 交易开发项目
	ProjectCn *string `json:"ProjectCn,omitempty" xml:"ProjectCn,omitempty"`
	// The identifier of the project to which the object belongs. Pass this value together with Env when querying the object.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The name of the project to which the object belongs. Use the corresponding project ID when you call the details API operation.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The project to which the source logical table belongs. Use this parameter together with ModelId when you query the source table.
	//
	// example:
	//
	// 7308813864180736
	SourceModelProjectId *int64 `json:"SourceModelProjectId,omitempty" xml:"SourceModelProjectId,omitempty"`
	// The source path and attribute name referenced by the logic. This parameter can be empty if no path is involved.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// The development status. Valid values: 0 (draft), 1 (submitting), 2 (submitted), and 100 (developing). Objects submitted in the development environment must be separately published to the production environment.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The ID of the attribute used as the business time in the source logical table. This corresponds to the Id field in AttributeList.
	//
	// example:
	//
	// 302
	TimeColAttributeId *int64 `json:"TimeColAttributeId,omitempty" xml:"TimeColAttributeId,omitempty"`
	// The date and time format used when the business time field is read.
	//
	// example:
	//
	// yyyyMMdd
	TimeColFormat *string `json:"TimeColFormat,omitempty" xml:"TimeColFormat,omitempty"`
	// The identifier of the unit of measurement configured for the metric. This field may be empty if no unit is configured.
	//
	// example:
	//
	// 8010
	UnitId *int64 `json:"UnitId,omitempty" xml:"UnitId,omitempty"`
	// The display unit used for result values. This field may be empty if no unit is configured.
	//
	// example:
	//
	// CNY
	UnitName *string `json:"UnitName,omitempty" xml:"UnitName,omitempty"`
	// The current modeling creation process uses 0 by default. For specific units, refer to UnitId and UnitName.
	//
	// example:
	//
	// 0
	UnitType *int64 `json:"UnitType,omitempty" xml:"UnitType,omitempty"`
	// The list of attributes referenced by the calculation expression. This is used to verify the logical attribute dependencies.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of field names referenced by the calculation expression. The field names may include the source table prefix, such as fct_c21c3ac0af.rpc_amount.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
	// The version record selected for this query. Version is the submitted version number, and ModelId is the ID of the modeling object.
	VersionDTO *GetAtomicIndexVersionResponseBodyDataVersionDTO `json:"VersionDTO,omitempty" xml:"VersionDTO,omitempty" type:"Struct"`
}

func (s GetAtomicIndexVersionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionResponseBodyData) GetApprovalProcessId() *int64 {
	return s.ApprovalProcessId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetAtomicIndexVersionResponseBodyData) GetAtomIndexLogic() *string {
	return s.AtomIndexLogic
}

func (s *GetAtomicIndexVersionResponseBodyData) GetAtomIndexType() *string {
	return s.AtomIndexType
}

func (s *GetAtomicIndexVersionResponseBodyData) GetAtomicIndexLogics() []*GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	return s.AtomicIndexLogics
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizEntity() *GetAtomicIndexVersionResponseBodyDataBizEntity {
	return s.BizEntity
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizEntityType() *int64 {
	return s.BizEntityType
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetCn() *string {
	return s.Cn
}

func (s *GetAtomicIndexVersionResponseBodyData) GetDataDomain() *GetAtomicIndexVersionResponseBodyDataDataDomain {
	return s.DataDomain
}

func (s *GetAtomicIndexVersionResponseBodyData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetAtomicIndexVersionResponseBodyData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetDataType() *string {
	return s.DataType
}

func (s *GetAtomicIndexVersionResponseBodyData) GetDes() *string {
	return s.Des
}

func (s *GetAtomicIndexVersionResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAtomicIndexVersionResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAtomicIndexVersionResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexVersionResponseBodyData) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *GetAtomicIndexVersionResponseBodyData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetAtomicIndexVersionResponseBodyData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetAtomicIndexVersionResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetModelType() *string {
	return s.ModelType
}

func (s *GetAtomicIndexVersionResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetAtomicIndexVersionResponseBodyData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetAtomicIndexVersionResponseBodyData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetAtomicIndexVersionResponseBodyData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetParentIds() []*int64 {
	return s.ParentIds
}

func (s *GetAtomicIndexVersionResponseBodyData) GetPeriodTypes() []*int32 {
	return s.PeriodTypes
}

func (s *GetAtomicIndexVersionResponseBodyData) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *GetAtomicIndexVersionResponseBodyData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetSourceModelProjectId() *int64 {
	return s.SourceModelProjectId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetAtomicIndexVersionResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *GetAtomicIndexVersionResponseBodyData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetTimeColAttributeId() *int64 {
	return s.TimeColAttributeId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetTimeColFormat() *string {
	return s.TimeColFormat
}

func (s *GetAtomicIndexVersionResponseBodyData) GetUnitId() *int64 {
	return s.UnitId
}

func (s *GetAtomicIndexVersionResponseBodyData) GetUnitName() *string {
	return s.UnitName
}

func (s *GetAtomicIndexVersionResponseBodyData) GetUnitType() *int64 {
	return s.UnitType
}

func (s *GetAtomicIndexVersionResponseBodyData) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetAtomicIndexVersionResponseBodyData) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetAtomicIndexVersionResponseBodyData) GetVersionDTO() *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	return s.VersionDTO
}

func (s *GetAtomicIndexVersionResponseBodyData) SetApprovalProcessId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetApprovalStatus(v string) *GetAtomicIndexVersionResponseBodyData {
	s.ApprovalStatus = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetAtomIndexLogic(v string) *GetAtomicIndexVersionResponseBodyData {
	s.AtomIndexLogic = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetAtomIndexType(v string) *GetAtomicIndexVersionResponseBodyData {
	s.AtomIndexType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetAtomicIndexLogics(v []*GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) *GetAtomicIndexVersionResponseBodyData {
	s.AtomicIndexLogics = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizEntity(v *GetAtomicIndexVersionResponseBodyDataBizEntity) *GetAtomicIndexVersionResponseBodyData {
	s.BizEntity = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizEntityId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.BizEntityId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizEntityType(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.BizEntityType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizOwner(v string) *GetAtomicIndexVersionResponseBodyData {
	s.BizOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizOwnerName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.BizOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizUnitCn(v string) *GetAtomicIndexVersionResponseBodyData {
	s.BizUnitCn = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizUnitId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.BizUnitId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetBizUnitName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.BizUnitName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetCn(v string) *GetAtomicIndexVersionResponseBodyData {
	s.Cn = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetDataDomain(v *GetAtomicIndexVersionResponseBodyDataDataDomain) *GetAtomicIndexVersionResponseBodyData {
	s.DataDomain = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetDataOwner(v string) *GetAtomicIndexVersionResponseBodyData {
	s.DataOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetDataOwnerName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.DataOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetDataType(v string) *GetAtomicIndexVersionResponseBodyData {
	s.DataType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetDes(v string) *GetAtomicIndexVersionResponseBodyData {
	s.Des = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetGmtCreate(v string) *GetAtomicIndexVersionResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetGmtModified(v string) *GetAtomicIndexVersionResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetIsAccSum(v bool) *GetAtomicIndexVersionResponseBodyData {
	s.IsAccSum = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetLastModifier(v string) *GetAtomicIndexVersionResponseBodyData {
	s.LastModifier = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetLastModifierName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.LastModifierName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetLogicSwitch(v bool) *GetAtomicIndexVersionResponseBodyData {
	s.LogicSwitch = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetModelId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetModelType(v string) *GetAtomicIndexVersionResponseBodyData {
	s.ModelType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetOpsOwner(v string) *GetAtomicIndexVersionResponseBodyData {
	s.OpsOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetOpsOwnerName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.OpsOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetOwner(v string) *GetAtomicIndexVersionResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetOwnerName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.OwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetParentIds(v []*int64) *GetAtomicIndexVersionResponseBodyData {
	s.ParentIds = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetPeriodTypes(v []*int32) *GetAtomicIndexVersionResponseBodyData {
	s.PeriodTypes = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetProjectCn(v string) *GetAtomicIndexVersionResponseBodyData {
	s.ProjectCn = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetProjectId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.ProjectId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetProjectName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetSourceModelProjectId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.SourceModelProjectId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetSourcePathAttribute(v string) *GetAtomicIndexVersionResponseBodyData {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetStatus(v int32) *GetAtomicIndexVersionResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetTenantId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetTimeColAttributeId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.TimeColAttributeId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetTimeColFormat(v string) *GetAtomicIndexVersionResponseBodyData {
	s.TimeColFormat = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetUnitId(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.UnitId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetUnitName(v string) *GetAtomicIndexVersionResponseBodyData {
	s.UnitName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetUnitType(v int64) *GetAtomicIndexVersionResponseBodyData {
	s.UnitType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetUsedAttributes(v []*string) *GetAtomicIndexVersionResponseBodyData {
	s.UsedAttributes = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetUsedFields(v []*string) *GetAtomicIndexVersionResponseBodyData {
	s.UsedFields = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) SetVersionDTO(v *GetAtomicIndexVersionResponseBodyDataVersionDTO) *GetAtomicIndexVersionResponseBodyData {
	s.VersionDTO = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyData) Validate() error {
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
	if s.VersionDTO != nil {
		if err := s.VersionDTO.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics struct {
	// The ID of the associated atomic metric. You can pass this value to the Id parameter of GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomIndexId *int64 `json:"AtomIndexId,omitempty" xml:"AtomIndexId,omitempty"`
	// The aggregation or derived calculation method. If multiple calculation logics exist, view them by item in AtomicIndexLogics.
	//
	// example:
	//
	// COUNT(fct_c21c3ac0af.rpc_amount)
	AtomIndexLogic *string `json:"AtomIndexLogic,omitempty" xml:"AtomIndexLogic,omitempty"`
	// The referenced metric represented by the business unit and atomic metric name. This can be used to distinguish references with the same name across business units.
	//
	// example:
	//
	// LD_odps_vvp_dev.c21c3ac0aa / 10
	AtomIndexLogicByBizUnitAndName *string `json:"AtomIndexLogicByBizUnitAndName,omitempty" xml:"AtomIndexLogicByBizUnitAndName,omitempty"`
	// The referenced atomic metric displayed by name to help understand the derived calculation method.
	//
	// example:
	//
	// c21c3ac0aa / 10
	AtomIndexLogicByName *string `json:"AtomIndexLogicByName,omitempty" xml:"AtomIndexLogicByName,omitempty"`
	// The time column configured for the associated business activity. This may differ from the time column specified for the metric.
	//
	// example:
	//
	// pay_time
	BizProcessTimeColumnName *string `json:"BizProcessTimeColumnName,omitempty" xml:"BizProcessTimeColumnName,omitempty"`
	// The ID used to distinguish multiple calculation logics for the same object. This cannot be used as the ID of the object itself.
	//
	// example:
	//
	// 223530
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether the calculation method supports accumulation. A value of true indicates that accumulation is supported. A value of false indicates that the calculation results cannot be directly accumulated.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// The list of atomic metric IDs directly referenced by the calculation logic. You can query each item by using GetAtomicIndex.
	LogicSourceIds []*int64 `json:"LogicSourceIds,omitempty" xml:"LogicSourceIds,omitempty" type:"Repeated"`
	// The ID of the source logical table. Select GetDimTable or GetFactTable based on ModelType and pass this value as ModelId. Composite logic may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The name of the source table used by the current calculation logic. For cross-project scenarios, use this in combination with ModelProjectId for positioning.
	//
	// example:
	//
	// fct_c21c3ac0af
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The project ID used to query the table referenced by this logic. This may differ from the project to which the metric or qualifier belongs.
	//
	// example:
	//
	// 7308813864180736
	ModelProjectId *int64 `json:"ModelProjectId,omitempty" xml:"ModelProjectId,omitempty"`
	// The type of the source logical table. Valid values:
	//
	// - DIM: Dimension table.
	//
	// - DWD: Fact table.
	//
	// This is used to select the source details API operation.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The list of parent atomic metric IDs referenced by this logic. You can call GetAtomicIndex for each item to view the upstream calculation method.
	ParentAtomicIndexIds []*int64 `json:"ParentAtomicIndexIds,omitempty" xml:"ParentAtomicIndexIds,omitempty" type:"Repeated"`
	// The type of the calculation period. Valid values:
	//
	// - 1: Day.
	//
	// - 2: Hour.
	//
	// - 3: Minute.
	//
	// Select the corresponding calculation logic based on the period.
	//
	// example:
	//
	// 1
	PeriodType *int32 `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// The source path and attribute name referenced by the logic. This parameter can be empty if no path is involved.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// The identifier of the time field for the current logic, which corresponds to the attribute ID of the source table.
	//
	// example:
	//
	// 302
	TimeColumn *int64 `json:"TimeColumn,omitempty" xml:"TimeColumn,omitempty"`
	// The English name of the source field used by the current logic to divide the statistical time.
	//
	// example:
	//
	// pay_time
	TimeColumnName *string `json:"TimeColumnName,omitempty" xml:"TimeColumnName,omitempty"`
	// The format used to interpret the values of the time field for this logic.
	//
	// example:
	//
	// yyyyMMdd
	TimeFormat *string `json:"TimeFormat,omitempty" xml:"TimeFormat,omitempty"`
	// The list of attributes referenced by the calculation expression. This is used to verify the logical attribute dependencies.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of field names referenced by the calculation expression. The field names may include the source table prefix, such as fct_c21c3ac0af.rpc_amount.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetAtomIndexId() *int64 {
	return s.AtomIndexId
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetAtomIndexLogic() *string {
	return s.AtomIndexLogic
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetAtomIndexLogicByBizUnitAndName() *string {
	return s.AtomIndexLogicByBizUnitAndName
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetAtomIndexLogicByName() *string {
	return s.AtomIndexLogicByName
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetBizProcessTimeColumnName() *string {
	return s.BizProcessTimeColumnName
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetLogicSourceIds() []*int64 {
	return s.LogicSourceIds
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetModelName() *string {
	return s.ModelName
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetModelProjectId() *int64 {
	return s.ModelProjectId
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetModelType() *string {
	return s.ModelType
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetParentAtomicIndexIds() []*int64 {
	return s.ParentAtomicIndexIds
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetTimeColumn() *int64 {
	return s.TimeColumn
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetTimeColumnName() *string {
	return s.TimeColumnName
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetTimeFormat() *string {
	return s.TimeFormat
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetAtomIndexId(v int64) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.AtomIndexId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetAtomIndexLogic(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.AtomIndexLogic = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetAtomIndexLogicByBizUnitAndName(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.AtomIndexLogicByBizUnitAndName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetAtomIndexLogicByName(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.AtomIndexLogicByName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetBizProcessTimeColumnName(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.BizProcessTimeColumnName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetId(v int64) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetIsAccSum(v bool) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.IsAccSum = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetLogicSourceIds(v []*int64) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.LogicSourceIds = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetModelId(v int64) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.ModelId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetModelName(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.ModelName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetModelProjectId(v int64) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.ModelProjectId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetModelType(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.ModelType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetParentAtomicIndexIds(v []*int64) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.ParentAtomicIndexIds = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetPeriodType(v int32) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.PeriodType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetSourcePathAttribute(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetTimeColumn(v int64) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.TimeColumn = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetTimeColumnName(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.TimeColumnName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetTimeFormat(v string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.TimeFormat = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetUsedAttributes(v []*string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.UsedAttributes = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) SetUsedFields(v []*string) *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics {
	s.UsedFields = v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataAtomicIndexLogics) Validate() error {
	return dara.Validate(s)
}

type GetAtomicIndexVersionResponseBodyDataBizEntity struct {
	// The flow instance identity associated upon entering the approval process. This parameter can be empty if no approval is initiated.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status. This parameter is returned when an approval record exists. Valid values:
	//
	// - INIT: Initial.
	//
	// - APPROVING: Approving.
	//
	// - AGREE: Approved.
	//
	// - REJECT: Rejected.
	//
	// - FAILED: Failed.
	//
	// - REVOKE: Revoked.
	//
	// example:
	//
	// INIT
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The identifier of the user responsible for the business definition.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The display name of the business owner for this record. Use BizOwner to identify the user.
	//
	// example:
	//
	// Sample user
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The identifier of the business unit to which the entity belongs. This can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the business entity displayed in the console. For the corresponding English name, see Name.
	//
	// example:
	//
	// 支付事件
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The identifier of the data domain to which the entity belongs. This is used separately from the business unit ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// The identifier of the user responsible for data management.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The display name of the data owner for this record. Use DataOwner to identify the user.
	//
	// example:
	//
	// Sample user
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The business meaning or usage instructions of the business entity. This field can be empty if not specified.
	//
	// example:
	//
	// Payment event description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The time when the record was first created. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time when the record was last updated. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The unique identifier of the business entity within its scope.
	//
	// example:
	//
	// 223386
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the user who last modified this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name that identifies the business entity. To display the Chinese name, use Cn.
	//
	// example:
	//
	// c21c3ac0aof
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Valid values:
	//
	// - SUBMITTED: submitted
	//
	// - APPROVING: under approval
	//
	// - PUBLISHED: published
	//
	// - REJECT: rejected
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The identifier of the user responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user ID of the current owner. This may differ from the creator after personnel changes.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for this record. Use Owner to identify the user.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// Valid values:
	//
	// - 0: draft
	//
	// - 1: submitting
	//
	// - 2: submitted
	//
	// - 100: developing
	//
	// - 200: publishing
	//
	// - 201: published
	//
	// For the online status, refer to OnlineStatus.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// For business objects, valid values include NORMAL (normal), ENUM (enumeration), VIRTUAL (virtual), and HIERARCHY (hierarchy). For business activities, valid values include BIZ_EVENT (event), BIZ_SNAPSHOT (snapshot), and BIZ_PROCESS (process).
	//
	// example:
	//
	// BIZ_EVENT
	SubdividedType *string `json:"SubdividedType,omitempty" xml:"SubdividedType,omitempty"`
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// Valid values:
	//
	// - BIZ_OBJECT: business object
	//
	// - BIZ_PROCESS: business activity
	//
	// For specific subtypes, refer to SubdividedType.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetAtomicIndexVersionResponseBodyDataBizEntity) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionResponseBodyDataBizEntity) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetCn() *string {
	return s.Cn
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetDes() *string {
	return s.Des
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetName() *string {
	return s.Name
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetOwner() *string {
	return s.Owner
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetStatus() *int32 {
	return s.Status
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) GetType() *string {
	return s.Type
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetApprovalProcessId(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetApprovalStatus(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.ApprovalStatus = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetBizOwner(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.BizOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetBizOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.BizOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetBizUnitId(v int64) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.BizUnitId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetCn(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.Cn = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetDataDomainId(v int64) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.DataDomainId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetDataOwner(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.DataOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetDataOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.DataOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetDes(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.Des = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetGmtCreate(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.GmtCreate = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetGmtModified(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.GmtModified = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetId(v int64) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetLastModifier(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.LastModifier = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetLastModifierName(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.LastModifierName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetName(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.Name = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetOnlineStatus(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.OnlineStatus = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetOpsOwner(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.OpsOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetOpsOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.OpsOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetOwner(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.Owner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.OwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetStatus(v int32) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.Status = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetSubdividedType(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.SubdividedType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetTenantId(v int64) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.TenantId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) SetType(v string) *GetAtomicIndexVersionResponseBodyDataBizEntity {
	s.Type = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataBizEntity) Validate() error {
	return dara.Validate(s)
}

type GetAtomicIndexVersionResponseBodyDataDataDomain struct {
	// The English abbreviation configured for the data domain. This can be used to identify the data domain part in naming.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The identifier of the user responsible for the business definition.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The display name of the business owner for this record. Use BizOwner to identify the user.
	//
	// example:
	//
	// Sample user
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The identifier of the business unit to which the entity belongs. This can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name used to display the data domain in the console. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// 交易
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The identifier of the user responsible for data management.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The display name of the data owner for this record. Use DataOwner to identify the user.
	//
	// example:
	//
	// Sample user
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The business meaning or usage instructions of the data domain. This field can be empty if not specified.
	//
	// example:
	//
	// Transaction description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The Chinese path that includes the names of parent data domains.
	//
	// example:
	//
	// 交易/支付
	FullCn *string `json:"FullCn,omitempty" xml:"FullCn,omitempty"`
	// The English path that includes the names of parent data domains.
	//
	// example:
	//
	// trade/payment
	FullName *string `json:"FullName,omitempty" xml:"FullName,omitempty"`
	// The time when the record was first created. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time when the record was last updated. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The unique identifier of the data domain within its scope.
	//
	// example:
	//
	// 214510
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the user who last modified this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the data domain. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The identifier of the user responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user ID of the current owner. This may differ from the creator after personnel changes.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for this record. Use Owner to identify the user.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The direct parent data domain used to build the data domain hierarchy. Top-level data domains may not have a parent.
	//
	// example:
	//
	// 102
	ParentDataDomainId *int64 `json:"ParentDataDomainId,omitempty" xml:"ParentDataDomainId,omitempty"`
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetAtomicIndexVersionResponseBodyDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionResponseBodyDataDataDomain) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetName() *string {
	return s.Name
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetAbbreviation(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetBizOwner(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetBizOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetBizUnitId(v int64) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetCn(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.Cn = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetDataOwner(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetDataOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetDes(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.Des = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetFullCn(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetFullName(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.FullName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetGmtCreate(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetGmtModified(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetId(v int64) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetLastModifier(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetLastModifierName(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetName(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.Name = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetOpsOwner(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetOpsOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetOwner(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.Owner = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetOwnerName(v string) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetParentDataDomainId(v int64) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) SetTenantId(v int64) *GetAtomicIndexVersionResponseBodyDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataDataDomain) Validate() error {
	return dara.Validate(s)
}

type GetAtomicIndexVersionResponseBodyDataVersionDTO struct {
	// The change description provided when this version was submitted.
	//
	// example:
	//
	// Supplement payment definition
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// Indicates whether this version has a publish record. You must still specify the version number to view the version content.
	//
	// example:
	//
	// true
	ExistPublished *bool `json:"ExistPublished,omitempty" xml:"ExistPublished,omitempty"`
	// The time when the record was first created. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time when the record was last updated. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The identifier of this version record. Use ModelId and Version when you query version details.
	//
	// example:
	//
	// 902
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The identifier of the modeling object corresponding to the current version. Pass this value as Id when you query the details of this version.
	//
	// example:
	//
	// 223528
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The value is ATOM_INDEX, which indicates that this version belongs to an atomic metric.
	//
	// example:
	//
	// ATOM_INDEX
	OneDataType *string `json:"OneDataType,omitempty" xml:"OneDataType,omitempty"`
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The identifier of the user who generated this version.
	//
	// example:
	//
	// 10001
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The display name of the user who generated this version.
	//
	// example:
	//
	// Sample user
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
	// After you select this version, pass the field value as a string to the ModelVersion parameter of the corresponding version details API operation.
	//
	// example:
	//
	// 1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetAtomicIndexVersionResponseBodyDataVersionDTO) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionResponseBodyDataVersionDTO) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetComment() *string {
	return s.Comment
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetExistPublished() *bool {
	return s.ExistPublished
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetOneDataType() *string {
	return s.OneDataType
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetUserId() *string {
	return s.UserId
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetUserName() *string {
	return s.UserName
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) GetVersion() *string {
	return s.Version
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetComment(v string) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.Comment = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetExistPublished(v bool) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.ExistPublished = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetGmtCreate(v string) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.GmtCreate = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetGmtModified(v string) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.GmtModified = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetId(v int64) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetModelId(v int64) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.ModelId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetOneDataType(v string) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.OneDataType = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetTenantId(v int64) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.TenantId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetUserId(v string) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.UserId = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetUserName(v string) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.UserName = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) SetVersion(v string) *GetAtomicIndexVersionResponseBodyDataVersionDTO {
	s.Version = &v
	return s
}

func (s *GetAtomicIndexVersionResponseBodyDataVersionDTO) Validate() error {
	return dara.Validate(s)
}
