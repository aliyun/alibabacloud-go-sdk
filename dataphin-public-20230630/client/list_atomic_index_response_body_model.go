// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListAtomicIndexResponseBody
	GetCode() *string
	SetData(v *ListAtomicIndexResponseBodyData) *ListAtomicIndexResponseBody
	GetData() *ListAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *ListAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAtomicIndexResponseBody
	GetSuccess() *bool
}

type ListAtomicIndexResponseBody struct {
	// The error code. A value of OK indicates that the request is normal.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated results of atomic metrics. The record list is in Data.Data, and the total count is in Data.TotalCount.
	Data *ListAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s ListAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListAtomicIndexResponseBody) GetData() *ListAtomicIndexResponseBodyData {
	return s.Data
}

func (s *ListAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAtomicIndexResponseBody) SetCode(v string) *ListAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *ListAtomicIndexResponseBody) SetData(v *ListAtomicIndexResponseBodyData) *ListAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *ListAtomicIndexResponseBody) SetHttpStatusCode(v int32) *ListAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListAtomicIndexResponseBody) SetMessage(v string) *ListAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *ListAtomicIndexResponseBody) SetRequestId(v string) *ListAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAtomicIndexResponseBody) SetSuccess(v bool) *ListAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *ListAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAtomicIndexResponseBodyData struct {
	// The atomic metric records on the current page. The Id of each item can be used to query details. The last page may contain fewer records than the PageSize value.
	Data []*ListAtomicIndexResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The total number of records that meet the conditions. If DoNotCount is set to true, this value is not used to determine the last page.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexResponseBodyData) GetData() []*ListAtomicIndexResponseBodyDataData {
	return s.Data
}

func (s *ListAtomicIndexResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAtomicIndexResponseBodyData) SetData(v []*ListAtomicIndexResponseBodyDataData) *ListAtomicIndexResponseBodyData {
	s.Data = v
	return s
}

func (s *ListAtomicIndexResponseBodyData) SetTotalCount(v int32) *ListAtomicIndexResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAtomicIndexResponseBodyData) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAtomicIndexResponseBodyDataData struct {
	// The flow instance identity associated after entering the approval flow. This parameter can be empty if no approval is initiated.
	//
	// example:
	//
	// 901
	ApprovalProcessId *int64 `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// Returned when an approval record exists. Valid values:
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
	// Describes the aggregation or derivation calculation method. If multiple calculation logics exist, refer to the items in AtomicIndexLogics.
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
	// The calculation logics of the atomic metric for each period. Select the corresponding item based on PeriodType. For common metrics, view the source table. For derived atomic metrics, view the referenced parent metrics.
	AtomicIndexLogics []*ListAtomicIndexResponseBodyDataDataAtomicIndexLogics `json:"AtomicIndexLogics,omitempty" xml:"AtomicIndexLogics,omitempty" type:"Repeated"`
	// The information about the associated business entity. Type distinguishes between business objects and business processes, and SubdividedType provides the subdivided type.
	BizEntity *ListAtomicIndexResponseBodyDataDataBizEntity `json:"BizEntity,omitempty" xml:"BizEntity,omitempty" type:"Struct"`
	// The identifier of the associated business object or business activity. For entity categories, refer to BizEntity.Type.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// The user ID of the business owner responsible for the business logic.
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
	// The Chinese name of the business unit used for display purposes. Use BizUnitId for queries.
	//
	// example:
	//
	// Transaction
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The ID of the business unit to which the entity belongs. This can be used to restrict the list query scope.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The English name of the business unit to which the object belongs. This may differ from the project name.
	//
	// example:
	//
	// trade
	BizUnitName *string `json:"BizUnitName,omitempty" xml:"BizUnitName,omitempty"`
	// The Chinese name of the atomic metric used for UI display. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// Number of payments
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The information about the data domain to which the entity belongs, including the ID and name of the current level and the ID of the parent data domain. This can be used to determine business ownership.
	DataDomain *ListAtomicIndexResponseBodyDataDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The user ID of the data owner responsible for data management.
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
	// The data type of the calculation result, such as BIGINT, DOUBLE, or STRING. The specific type is determined by the metric definition and the computing engine.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The business meaning or usage instructions of the atomic metric. This field can be empty if not specified.
	//
	// example:
	//
	// Description of payment count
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
	// Specifies whether this calculation logic supports accumulation. A value of true indicates that accumulation is supported. A value of false indicates that the calculation results cannot be directly accumulated.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// The ID of the user who last modified this record.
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
	// Specifies whether calculation logic is configured. If the value is true, view the itemized logic by period. If the value is false, queries from the same source may not have available groups.
	//
	// example:
	//
	// true
	LogicSwitch *bool `json:"LogicSwitch,omitempty" xml:"LogicSwitch,omitempty"`
	// Select GetDimTable or GetFactTable based on ModelType, and pass this value as ModelId. Composite logics may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The type of the source logical table. Used to select the source details API operation. Valid values:
	//
	// - DIM: Dimension table.
	//
	// - DWD: Fact table.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The English name that identifies the atomic metric. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0aa
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the O&M owner responsible for daily operations and maintenance.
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
	// The list of parent atomic metric IDs associated with a derived atomic metric. This field can be empty for regular metrics. For period-based dependencies, refer to AtomicIndexLogics.
	ParentIds []*int64 `json:"ParentIds,omitempty" xml:"ParentIds,omitempty" type:"Repeated"`
	// The list of available calculation period types for the metric, such as 1 day, 2 hours, or 3 minutes. The specific logic is distinguished by PeriodType in AtomicIndexLogics.
	PeriodTypes []*int32 `json:"PeriodTypes,omitempty" xml:"PeriodTypes,omitempty" type:"Repeated"`
	// The display name of the project to which the object belongs.
	//
	// example:
	//
	// Transaction development project
	ProjectCn *string `json:"ProjectCn,omitempty" xml:"ProjectCn,omitempty"`
	// The identifier of the project to which the object belongs. Pass this value together with Env when querying the object.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The name of the project to which the object belongs. Use the corresponding project ID when calling the details API operation.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The project to which the source logical table belongs. It is used together with ModelId when querying source tables.
	//
	// example:
	//
	// 7308813864180736
	SourceModelProjectId *int64 `json:"SourceModelProjectId,omitempty" xml:"SourceModelProjectId,omitempty"`
	// Identifies the source path and attribute name referenced by the logic. This can be empty if no path is involved.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// The development status. Valid values: 0: Draft. 1: Submitting. 2: Submitted. 100: In development. After a task is submitted in the development environment, it must be separately published to the production environment.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The ID of the attribute used as the business time in the source logical table. It corresponds to Id in AttributeList.
	//
	// example:
	//
	// 302
	TimeColAttributeId *int64 `json:"TimeColAttributeId,omitempty" xml:"TimeColAttributeId,omitempty"`
	// The date and time format used when reading the business time field.
	//
	// example:
	//
	// yyyyMMdd
	TimeColFormat *string `json:"TimeColFormat,omitempty" xml:"TimeColFormat,omitempty"`
	// The identifier of the measurement unit configured for the metric. It may be empty if no unit is configured.
	//
	// example:
	//
	// 8010
	UnitId *int64 `json:"UnitId,omitempty" xml:"UnitId,omitempty"`
	// The display unit used for result values. It may be empty if no unit is configured.
	//
	// example:
	//
	// Yuan
	UnitName *string `json:"UnitName,omitempty" xml:"UnitName,omitempty"`
	// The default value in the current modeling creation process is 0. For the specific unit, refer to UnitId and UnitName.
	//
	// example:
	//
	// 0
	UnitType *int64 `json:"UnitType,omitempty" xml:"UnitType,omitempty"`
	// The list of attributes referenced by the calculation expression. This is used to verify the logical attribute dependencies.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of field names referenced by the calculation expression. The field names may include the source table prefix, such as fct_c21c3ac0af.rpc_amount.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s ListAtomicIndexResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexResponseBodyDataData) GetApprovalProcessId() *int64 {
	return s.ApprovalProcessId
}

func (s *ListAtomicIndexResponseBodyDataData) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *ListAtomicIndexResponseBodyDataData) GetAtomIndexLogic() *string {
	return s.AtomIndexLogic
}

func (s *ListAtomicIndexResponseBodyDataData) GetAtomIndexType() *string {
	return s.AtomIndexType
}

func (s *ListAtomicIndexResponseBodyDataData) GetAtomicIndexLogics() []*ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	return s.AtomicIndexLogics
}

func (s *ListAtomicIndexResponseBodyDataData) GetBizEntity() *ListAtomicIndexResponseBodyDataDataBizEntity {
	return s.BizEntity
}

func (s *ListAtomicIndexResponseBodyDataData) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *ListAtomicIndexResponseBodyDataData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListAtomicIndexResponseBodyDataData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListAtomicIndexResponseBodyDataData) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *ListAtomicIndexResponseBodyDataData) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListAtomicIndexResponseBodyDataData) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *ListAtomicIndexResponseBodyDataData) GetCn() *string {
	return s.Cn
}

func (s *ListAtomicIndexResponseBodyDataData) GetDataDomain() *ListAtomicIndexResponseBodyDataDataDataDomain {
	return s.DataDomain
}

func (s *ListAtomicIndexResponseBodyDataData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListAtomicIndexResponseBodyDataData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListAtomicIndexResponseBodyDataData) GetDataType() *string {
	return s.DataType
}

func (s *ListAtomicIndexResponseBodyDataData) GetDes() *string {
	return s.Des
}

func (s *ListAtomicIndexResponseBodyDataData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListAtomicIndexResponseBodyDataData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListAtomicIndexResponseBodyDataData) GetId() *int64 {
	return s.Id
}

func (s *ListAtomicIndexResponseBodyDataData) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *ListAtomicIndexResponseBodyDataData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListAtomicIndexResponseBodyDataData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListAtomicIndexResponseBodyDataData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *ListAtomicIndexResponseBodyDataData) GetModelId() *int64 {
	return s.ModelId
}

func (s *ListAtomicIndexResponseBodyDataData) GetModelType() *string {
	return s.ModelType
}

func (s *ListAtomicIndexResponseBodyDataData) GetName() *string {
	return s.Name
}

func (s *ListAtomicIndexResponseBodyDataData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListAtomicIndexResponseBodyDataData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListAtomicIndexResponseBodyDataData) GetOwner() *string {
	return s.Owner
}

func (s *ListAtomicIndexResponseBodyDataData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListAtomicIndexResponseBodyDataData) GetParentIds() []*int64 {
	return s.ParentIds
}

func (s *ListAtomicIndexResponseBodyDataData) GetPeriodTypes() []*int32 {
	return s.PeriodTypes
}

func (s *ListAtomicIndexResponseBodyDataData) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *ListAtomicIndexResponseBodyDataData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListAtomicIndexResponseBodyDataData) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListAtomicIndexResponseBodyDataData) GetSourceModelProjectId() *int64 {
	return s.SourceModelProjectId
}

func (s *ListAtomicIndexResponseBodyDataData) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *ListAtomicIndexResponseBodyDataData) GetStatus() *int32 {
	return s.Status
}

func (s *ListAtomicIndexResponseBodyDataData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListAtomicIndexResponseBodyDataData) GetTimeColAttributeId() *int64 {
	return s.TimeColAttributeId
}

func (s *ListAtomicIndexResponseBodyDataData) GetTimeColFormat() *string {
	return s.TimeColFormat
}

func (s *ListAtomicIndexResponseBodyDataData) GetUnitId() *int64 {
	return s.UnitId
}

func (s *ListAtomicIndexResponseBodyDataData) GetUnitName() *string {
	return s.UnitName
}

func (s *ListAtomicIndexResponseBodyDataData) GetUnitType() *int64 {
	return s.UnitType
}

func (s *ListAtomicIndexResponseBodyDataData) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *ListAtomicIndexResponseBodyDataData) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *ListAtomicIndexResponseBodyDataData) SetApprovalProcessId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.ApprovalProcessId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetApprovalStatus(v string) *ListAtomicIndexResponseBodyDataData {
	s.ApprovalStatus = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetAtomIndexLogic(v string) *ListAtomicIndexResponseBodyDataData {
	s.AtomIndexLogic = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetAtomIndexType(v string) *ListAtomicIndexResponseBodyDataData {
	s.AtomIndexType = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetAtomicIndexLogics(v []*ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) *ListAtomicIndexResponseBodyDataData {
	s.AtomicIndexLogics = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetBizEntity(v *ListAtomicIndexResponseBodyDataDataBizEntity) *ListAtomicIndexResponseBodyDataData {
	s.BizEntity = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetBizEntityId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.BizEntityId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetBizOwner(v string) *ListAtomicIndexResponseBodyDataData {
	s.BizOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetBizOwnerName(v string) *ListAtomicIndexResponseBodyDataData {
	s.BizOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetBizUnitCn(v string) *ListAtomicIndexResponseBodyDataData {
	s.BizUnitCn = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetBizUnitId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.BizUnitId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetBizUnitName(v string) *ListAtomicIndexResponseBodyDataData {
	s.BizUnitName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetCn(v string) *ListAtomicIndexResponseBodyDataData {
	s.Cn = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetDataDomain(v *ListAtomicIndexResponseBodyDataDataDataDomain) *ListAtomicIndexResponseBodyDataData {
	s.DataDomain = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetDataOwner(v string) *ListAtomicIndexResponseBodyDataData {
	s.DataOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetDataOwnerName(v string) *ListAtomicIndexResponseBodyDataData {
	s.DataOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetDataType(v string) *ListAtomicIndexResponseBodyDataData {
	s.DataType = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetDes(v string) *ListAtomicIndexResponseBodyDataData {
	s.Des = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetGmtCreate(v string) *ListAtomicIndexResponseBodyDataData {
	s.GmtCreate = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetGmtModified(v string) *ListAtomicIndexResponseBodyDataData {
	s.GmtModified = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.Id = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetIsAccSum(v bool) *ListAtomicIndexResponseBodyDataData {
	s.IsAccSum = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetLastModifier(v string) *ListAtomicIndexResponseBodyDataData {
	s.LastModifier = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetLastModifierName(v string) *ListAtomicIndexResponseBodyDataData {
	s.LastModifierName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetLogicSwitch(v bool) *ListAtomicIndexResponseBodyDataData {
	s.LogicSwitch = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetModelId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.ModelId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetModelType(v string) *ListAtomicIndexResponseBodyDataData {
	s.ModelType = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetName(v string) *ListAtomicIndexResponseBodyDataData {
	s.Name = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetOpsOwner(v string) *ListAtomicIndexResponseBodyDataData {
	s.OpsOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetOpsOwnerName(v string) *ListAtomicIndexResponseBodyDataData {
	s.OpsOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetOwner(v string) *ListAtomicIndexResponseBodyDataData {
	s.Owner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetOwnerName(v string) *ListAtomicIndexResponseBodyDataData {
	s.OwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetParentIds(v []*int64) *ListAtomicIndexResponseBodyDataData {
	s.ParentIds = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetPeriodTypes(v []*int32) *ListAtomicIndexResponseBodyDataData {
	s.PeriodTypes = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetProjectCn(v string) *ListAtomicIndexResponseBodyDataData {
	s.ProjectCn = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetProjectId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.ProjectId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetProjectName(v string) *ListAtomicIndexResponseBodyDataData {
	s.ProjectName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetSourceModelProjectId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.SourceModelProjectId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetSourcePathAttribute(v string) *ListAtomicIndexResponseBodyDataData {
	s.SourcePathAttribute = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetStatus(v int32) *ListAtomicIndexResponseBodyDataData {
	s.Status = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetTenantId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.TenantId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetTimeColAttributeId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.TimeColAttributeId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetTimeColFormat(v string) *ListAtomicIndexResponseBodyDataData {
	s.TimeColFormat = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetUnitId(v int64) *ListAtomicIndexResponseBodyDataData {
	s.UnitId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetUnitName(v string) *ListAtomicIndexResponseBodyDataData {
	s.UnitName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetUnitType(v int64) *ListAtomicIndexResponseBodyDataData {
	s.UnitType = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetUsedAttributes(v []*string) *ListAtomicIndexResponseBodyDataData {
	s.UsedAttributes = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) SetUsedFields(v []*string) *ListAtomicIndexResponseBodyDataData {
	s.UsedFields = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataData) Validate() error {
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

type ListAtomicIndexResponseBodyDataDataAtomicIndexLogics struct {
	// The ID of the associated atomic metric. You can pass this value to the Id parameter of GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomIndexId *int64 `json:"AtomIndexId,omitempty" xml:"AtomIndexId,omitempty"`
	// Describes the aggregation or derivation calculation method. If multiple calculation logics exist, refer to the items in AtomicIndexLogics.
	//
	// example:
	//
	// COUNT(fct_c21c3ac0af.rpc_amount)
	AtomIndexLogic *string `json:"AtomIndexLogic,omitempty" xml:"AtomIndexLogic,omitempty"`
	// Represents the referenced metric by using the business unit and atomic metric names. This can be used to distinguish references with the same name across different business units.
	//
	// example:
	//
	// LD_odps_vvp_dev.c21c3ac0aa / 10
	AtomIndexLogicByBizUnitAndName *string `json:"AtomIndexLogicByBizUnitAndName,omitempty" xml:"AtomIndexLogicByBizUnitAndName,omitempty"`
	// Displays the referenced atomic metrics by name to facilitate the understanding of the derivation calculation logic.
	//
	// example:
	//
	// c21c3ac0aa / 10
	AtomIndexLogicByName *string `json:"AtomIndexLogicByName,omitempty" xml:"AtomIndexLogicByName,omitempty"`
	// The time column configured for the associated business process. This may differ from the time column specified for the metric.
	//
	// example:
	//
	// pay_time
	BizProcessTimeColumnName *string `json:"BizProcessTimeColumnName,omitempty" xml:"BizProcessTimeColumnName,omitempty"`
	// Distinguishes multiple calculation logics for the same object. This cannot be used as the ID of the object itself.
	//
	// example:
	//
	// 223530
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether this calculation logic supports accumulation. A value of true indicates that accumulation is supported. A value of false indicates that the calculation results cannot be directly accumulated.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// The list of atomic metric IDs directly referenced by the calculation logic. You can use GetAtomicIndex to query each item.
	LogicSourceIds []*int64 `json:"LogicSourceIds,omitempty" xml:"LogicSourceIds,omitempty" type:"Repeated"`
	// Select GetDimTable or GetFactTable based on ModelType, and pass this value as ModelId. Composite logics may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The name of the source table used by the current calculation logic. When crossing projects, use this in combination with ModelProjectId for positioning.
	//
	// example:
	//
	// fct_c21c3ac0af
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The project ID used when querying the table referenced by this logic. This may differ from the project to which the metric or restriction belongs.
	//
	// example:
	//
	// 7308813864180736
	ModelProjectId *int64 `json:"ModelProjectId,omitempty" xml:"ModelProjectId,omitempty"`
	// The type of the source logical table. Used to select the source details API operation. Valid values:
	//
	// - DIM: Dimension table.
	//
	// - DWD: Fact table.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The list of parent atomic metric IDs referenced by this logic. You can call GetAtomicIndex for each item to view the upstream calculation logic.
	ParentAtomicIndexIds []*int64 `json:"ParentAtomicIndexIds,omitempty" xml:"ParentAtomicIndexIds,omitempty" type:"Repeated"`
	// The calculation period type. Select the corresponding calculation logic based on the period. Valid values:
	//
	// - 1: Day.
	//
	// - 2: Hour.
	//
	// - 3: Minute.
	//
	// example:
	//
	// 1
	PeriodType *int32 `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// Identifies the source path and attribute name referenced by the logic. This can be empty if no path is involved.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// The time field identifier for the current logic, which corresponds to the attribute ID of the source table.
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
	// The format used when interpreting the values of the time field for this logic.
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

func (s ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetAtomIndexId() *int64 {
	return s.AtomIndexId
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetAtomIndexLogic() *string {
	return s.AtomIndexLogic
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetAtomIndexLogicByBizUnitAndName() *string {
	return s.AtomIndexLogicByBizUnitAndName
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetAtomIndexLogicByName() *string {
	return s.AtomIndexLogicByName
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetBizProcessTimeColumnName() *string {
	return s.BizProcessTimeColumnName
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetId() *int64 {
	return s.Id
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetLogicSourceIds() []*int64 {
	return s.LogicSourceIds
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetModelName() *string {
	return s.ModelName
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetModelProjectId() *int64 {
	return s.ModelProjectId
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetModelType() *string {
	return s.ModelType
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetParentAtomicIndexIds() []*int64 {
	return s.ParentAtomicIndexIds
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetTimeColumn() *int64 {
	return s.TimeColumn
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetTimeColumnName() *string {
	return s.TimeColumnName
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetTimeFormat() *string {
	return s.TimeFormat
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetAtomIndexId(v int64) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.AtomIndexId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetAtomIndexLogic(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.AtomIndexLogic = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetAtomIndexLogicByBizUnitAndName(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.AtomIndexLogicByBizUnitAndName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetAtomIndexLogicByName(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.AtomIndexLogicByName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetBizProcessTimeColumnName(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.BizProcessTimeColumnName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetId(v int64) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.Id = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetIsAccSum(v bool) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.IsAccSum = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetLogicSourceIds(v []*int64) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.LogicSourceIds = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetModelId(v int64) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.ModelId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetModelName(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.ModelName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetModelProjectId(v int64) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.ModelProjectId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetModelType(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.ModelType = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetParentAtomicIndexIds(v []*int64) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.ParentAtomicIndexIds = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetPeriodType(v int32) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.PeriodType = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetSourcePathAttribute(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.SourcePathAttribute = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetTimeColumn(v int64) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.TimeColumn = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetTimeColumnName(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.TimeColumnName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetTimeFormat(v string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.TimeFormat = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetUsedAttributes(v []*string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.UsedAttributes = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) SetUsedFields(v []*string) *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics {
	s.UsedFields = v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataAtomicIndexLogics) Validate() error {
	return dara.Validate(s)
}

type ListAtomicIndexResponseBodyDataDataBizEntity struct {
	// The flow instance identity associated after entering the approval flow. This parameter can be empty if no approval is initiated.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// Returned when an approval record exists. Valid values:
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
	// The user ID of the business owner responsible for the business logic.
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
	// The ID of the business unit to which the entity belongs. This can be used to restrict the list query scope.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the business entity displayed in the console. For the English name, see Name.
	//
	// example:
	//
	// 支付事件
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The ID of the data domain to which the entity belongs. This field is used separately from the business unit ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// The user ID of the data owner responsible for data management.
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
	// The ID of the user who last modified this record.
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
	// The English name of the business entity. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0aof
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Valid values:
	//
	// - SUBMITTED: Submitted.
	//
	// - APPROVING: Under approval.
	//
	// - PUBLISHED: Published.
	//
	// - REJECT: Rejected.
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The user ID of the O&M owner responsible for daily operations and maintenance.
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
	// - 0: Draft.
	//
	// - 1: Submitting.
	//
	// - 2: Submitted.
	//
	// - 100: Developing.
	//
	// - 200: Publishing.
	//
	// - 201: Published.
	//
	// For the online status, refer to OnlineStatus.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// Valid values for business objects:
	//
	// - NORMAL: Normal.
	//
	// - ENUM: Enumeration.
	//
	// - VIRTUAL: Virtual.
	//
	// - HIERARCHY: Hierarchy.
	//
	// Valid values for business activities:
	//
	// - BIZ_EVENT: Event.
	//
	// - BIZ_SNAPSHOT: Snapshot.
	//
	// - BIZ_PROCESS: Process.
	//
	// example:
	//
	// BIZ_EVENT
	SubdividedType *string `json:"SubdividedType,omitempty" xml:"SubdividedType,omitempty"`
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// Valid values:
	//
	// - BIZ_OBJECT: Business object.
	//
	// - BIZ_PROCESS: Business activity.
	//
	// For specific subtypes, refer to SubdividedType.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAtomicIndexResponseBodyDataDataBizEntity) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexResponseBodyDataDataBizEntity) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetCn() *string {
	return s.Cn
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetDes() *string {
	return s.Des
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetId() *int64 {
	return s.Id
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetName() *string {
	return s.Name
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetOwner() *string {
	return s.Owner
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetStatus() *int32 {
	return s.Status
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) GetType() *string {
	return s.Type
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetApprovalProcessId(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.ApprovalProcessId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetApprovalStatus(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.ApprovalStatus = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetBizOwner(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.BizOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetBizOwnerName(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.BizOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetBizUnitId(v int64) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.BizUnitId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetCn(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.Cn = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetDataDomainId(v int64) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.DataDomainId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetDataOwner(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.DataOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetDataOwnerName(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.DataOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetDes(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.Des = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetGmtCreate(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.GmtCreate = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetGmtModified(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.GmtModified = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetId(v int64) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.Id = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetLastModifier(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.LastModifier = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetLastModifierName(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.LastModifierName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetName(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.Name = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetOnlineStatus(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.OnlineStatus = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetOpsOwner(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.OpsOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetOpsOwnerName(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.OpsOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetOwner(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.Owner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetOwnerName(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.OwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetStatus(v int32) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.Status = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetSubdividedType(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.SubdividedType = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetTenantId(v int64) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.TenantId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) SetType(v string) *ListAtomicIndexResponseBodyDataDataBizEntity {
	s.Type = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataBizEntity) Validate() error {
	return dara.Validate(s)
}

type ListAtomicIndexResponseBodyDataDataDataDomain struct {
	// The English abbreviation configured for the data domain. This can be used to identify the data domain part in naming.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The user ID of the business owner responsible for the business logic.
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
	// The ID of the business unit to which the entity belongs. This can be used to restrict the list query scope.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the data domain used for UI display. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// Transaction
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user ID of the data owner responsible for data management.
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
	// Transaction/Payment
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
	// The ID of the user who last modified this record.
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
	// The English name that identifies the data domain. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the O&M owner responsible for daily operations and maintenance.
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
	// The ID of the direct parent used to build the data domain hierarchy. Top-level domains may not have a parent.
	//
	// example:
	//
	// 102
	ParentDataDomainId *int64 `json:"ParentDataDomainId,omitempty" xml:"ParentDataDomainId,omitempty"`
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s ListAtomicIndexResponseBodyDataDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexResponseBodyDataDataDataDomain) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetName() *string {
	return s.Name
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetAbbreviation(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetBizOwner(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetBizOwnerName(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetBizUnitId(v int64) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetCn(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.Cn = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetDataOwner(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetDataOwnerName(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetDes(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.Des = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetFullCn(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetFullName(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.FullName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetGmtCreate(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetGmtModified(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetId(v int64) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.Id = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetLastModifier(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetLastModifierName(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetName(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.Name = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetOpsOwner(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetOpsOwnerName(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetOwner(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.Owner = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetOwnerName(v string) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetParentDataDomainId(v int64) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) SetTenantId(v int64) *ListAtomicIndexResponseBodyDataDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *ListAtomicIndexResponseBodyDataDataDataDomain) Validate() error {
	return dara.Validate(s)
}
