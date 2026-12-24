// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListBizConditionResponseBody
	GetCode() *string
	SetData(v *ListBizConditionResponseBodyData) *ListBizConditionResponseBody
	GetData() *ListBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *ListBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListBizConditionResponseBody
	GetSuccess() *bool
}

type ListBizConditionResponseBody struct {
	// The error code. OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated results of business conditions. The record list is in Data.Data, and the total count is in Data.TotalCount.
	Data *ListBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s ListBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *ListBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListBizConditionResponseBody) GetData() *ListBizConditionResponseBodyData {
	return s.Data
}

func (s *ListBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListBizConditionResponseBody) SetCode(v string) *ListBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *ListBizConditionResponseBody) SetData(v *ListBizConditionResponseBodyData) *ListBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *ListBizConditionResponseBody) SetHttpStatusCode(v int32) *ListBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListBizConditionResponseBody) SetMessage(v string) *ListBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *ListBizConditionResponseBody) SetRequestId(v string) *ListBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListBizConditionResponseBody) SetSuccess(v bool) *ListBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *ListBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListBizConditionResponseBodyData struct {
	// The business condition records on the current page. The Id of each item can be used to query details. The last page may contain fewer records than the PageSize.
	Data []*ListBizConditionResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The total number of records that meet the conditions. If DoNotCount is set to true, do not rely on this value to determine the last page.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListBizConditionResponseBodyData) GetData() []*ListBizConditionResponseBodyDataData {
	return s.Data
}

func (s *ListBizConditionResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListBizConditionResponseBodyData) SetData(v []*ListBizConditionResponseBodyDataData) *ListBizConditionResponseBodyData {
	s.Data = v
	return s
}

func (s *ListBizConditionResponseBodyData) SetTotalCount(v int32) *ListBizConditionResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListBizConditionResponseBodyData) Validate() error {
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

type ListBizConditionResponseBodyDataData struct {
	// The filter condition applied to statistics when met. For composite conditions, refer to the itemized logic tree to view the relationships.
	//
	// example:
	//
	// fct_c21c3ac0af.rpc_amount>0
	AdjunctWordLogic *string `json:"AdjunctWordLogic,omitempty" xml:"AdjunctWordLogic,omitempty"`
	// The condition logic organized by computing period. For basic conditions, view the filter expression. For composite conditions, view the parent condition ID and the composite logic tree.
	BizConditionLogics []*ListBizConditionResponseBodyDataDataBizConditionLogics `json:"BizConditionLogics,omitempty" xml:"BizConditionLogics,omitempty" type:"Repeated"`
	// The business condition type. Valid values:
	//
	// - 0: Basic business condition.
	//
	// - 2: Composite business condition.
	//
	// In legacy data, 1 indicates a derived business condition.
	//
	// example:
	//
	// 0
	BizConditionType *int32 `json:"BizConditionType,omitempty" xml:"BizConditionType,omitempty"`
	// The information about the associated business entity. Type distinguishes between business objects and business activities, and SubdividedType provides the subdivided type.
	BizEntity *ListBizConditionResponseBodyDataDataBizEntity `json:"BizEntity,omitempty" xml:"BizEntity,omitempty" type:"Struct"`
	// The identifier of the associated business object or business activity. For the entity category, see BizEntity.Type.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// The entity category code in legacy records. This field may be empty. To distinguish between business objects and business activities, read BizEntity.Type.
	//
	// example:
	//
	// 1
	BizEntityType *int64 `json:"BizEntityType,omitempty" xml:"BizEntityType,omitempty"`
	// The user identifier of the business owner responsible for the business definition.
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
	// The Chinese name used to display the business unit to which the entity belongs. Use BizUnitId for queries.
	//
	// example:
	//
	// Transaction
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The identifier of the business segment to which the entity belongs. This can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name used to display the business modifier in the interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// Valid payment
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The information about the data domain to which the entity belongs, including the identifier and name of the current level and the identifier of the parent data domain. This can be used to locate the business ownership.
	DataDomain *ListBizConditionResponseBodyDataDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The user identifier of the data owner responsible for data management.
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
	// The business meaning or usage instructions of the business qualifier. This field can be empty if not specified.
	//
	// example:
	//
	// Valid payment description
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
	// The object ID used to query the details of the business qualifier. Pass this value to the Id parameter of GetBizCondition.
	//
	// example:
	//
	// 223535
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The user identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the last modifier of the record. Use LastModifier to identify the user.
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
	// Select GetDimTable or GetFactTable based on ModelType, and pass this value as ModelId. Composite logic may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The type of the source logical table. DIM indicates a dimension table, and DWD indicates a fact table. This is used to select the source details operation.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The English name of the business qualifier. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0ay
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user identifier of the person responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner of the record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner of the record. Use Owner to identify the user.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The display name of the project to which the object belongs.
	//
	// example:
	//
	// Transaction development project
	ProjectCn *string `json:"ProjectCn,omitempty" xml:"ProjectCn,omitempty"`
	// The ID of the project to which the object belongs. Pass this value together with Env when querying the object.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The English name of the project to which the object belongs. Use the corresponding project ID when calling the details API operation.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The project to which the source logical table belongs. Use this value together with ModelId when querying the source table.
	//
	// example:
	//
	// 7308813864180736
	SourceModelProjectId *int64 `json:"SourceModelProjectId,omitempty" xml:"SourceModelProjectId,omitempty"`
	// The source path and attribute name of the logical reference. This field can be empty if no path is involved.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// The development status. Valid values: 0: Draft, 1: Submitting, 2: Submitted, and 100: Developing. Objects submitted in the development environment must be separately published to the production environment.
	//
	// example:
	//
	// 2
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The identifier of the tenant to which the record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The list of attributes referenced by the calculation expression. This list is used to verify logical attribute dependencies.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of field names referenced by the calculation expression. The field names may contain the source table prefix, such as fct_c21c3ac0af.rpc_amount.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s ListBizConditionResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *ListBizConditionResponseBodyDataData) GetAdjunctWordLogic() *string {
	return s.AdjunctWordLogic
}

func (s *ListBizConditionResponseBodyDataData) GetBizConditionLogics() []*ListBizConditionResponseBodyDataDataBizConditionLogics {
	return s.BizConditionLogics
}

func (s *ListBizConditionResponseBodyDataData) GetBizConditionType() *int32 {
	return s.BizConditionType
}

func (s *ListBizConditionResponseBodyDataData) GetBizEntity() *ListBizConditionResponseBodyDataDataBizEntity {
	return s.BizEntity
}

func (s *ListBizConditionResponseBodyDataData) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *ListBizConditionResponseBodyDataData) GetBizEntityType() *int64 {
	return s.BizEntityType
}

func (s *ListBizConditionResponseBodyDataData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListBizConditionResponseBodyDataData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListBizConditionResponseBodyDataData) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *ListBizConditionResponseBodyDataData) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListBizConditionResponseBodyDataData) GetCn() *string {
	return s.Cn
}

func (s *ListBizConditionResponseBodyDataData) GetDataDomain() *ListBizConditionResponseBodyDataDataDataDomain {
	return s.DataDomain
}

func (s *ListBizConditionResponseBodyDataData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListBizConditionResponseBodyDataData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListBizConditionResponseBodyDataData) GetDes() *string {
	return s.Des
}

func (s *ListBizConditionResponseBodyDataData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListBizConditionResponseBodyDataData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListBizConditionResponseBodyDataData) GetId() *int64 {
	return s.Id
}

func (s *ListBizConditionResponseBodyDataData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListBizConditionResponseBodyDataData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListBizConditionResponseBodyDataData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *ListBizConditionResponseBodyDataData) GetModelId() *int64 {
	return s.ModelId
}

func (s *ListBizConditionResponseBodyDataData) GetModelType() *string {
	return s.ModelType
}

func (s *ListBizConditionResponseBodyDataData) GetName() *string {
	return s.Name
}

func (s *ListBizConditionResponseBodyDataData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListBizConditionResponseBodyDataData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListBizConditionResponseBodyDataData) GetOwner() *string {
	return s.Owner
}

func (s *ListBizConditionResponseBodyDataData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListBizConditionResponseBodyDataData) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *ListBizConditionResponseBodyDataData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListBizConditionResponseBodyDataData) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListBizConditionResponseBodyDataData) GetSourceModelProjectId() *int64 {
	return s.SourceModelProjectId
}

func (s *ListBizConditionResponseBodyDataData) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *ListBizConditionResponseBodyDataData) GetStatus() *int32 {
	return s.Status
}

func (s *ListBizConditionResponseBodyDataData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListBizConditionResponseBodyDataData) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *ListBizConditionResponseBodyDataData) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *ListBizConditionResponseBodyDataData) SetAdjunctWordLogic(v string) *ListBizConditionResponseBodyDataData {
	s.AdjunctWordLogic = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizConditionLogics(v []*ListBizConditionResponseBodyDataDataBizConditionLogics) *ListBizConditionResponseBodyDataData {
	s.BizConditionLogics = v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizConditionType(v int32) *ListBizConditionResponseBodyDataData {
	s.BizConditionType = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizEntity(v *ListBizConditionResponseBodyDataDataBizEntity) *ListBizConditionResponseBodyDataData {
	s.BizEntity = v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizEntityId(v int64) *ListBizConditionResponseBodyDataData {
	s.BizEntityId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizEntityType(v int64) *ListBizConditionResponseBodyDataData {
	s.BizEntityType = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizOwner(v string) *ListBizConditionResponseBodyDataData {
	s.BizOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizOwnerName(v string) *ListBizConditionResponseBodyDataData {
	s.BizOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizUnitCn(v string) *ListBizConditionResponseBodyDataData {
	s.BizUnitCn = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetBizUnitId(v int64) *ListBizConditionResponseBodyDataData {
	s.BizUnitId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetCn(v string) *ListBizConditionResponseBodyDataData {
	s.Cn = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetDataDomain(v *ListBizConditionResponseBodyDataDataDataDomain) *ListBizConditionResponseBodyDataData {
	s.DataDomain = v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetDataOwner(v string) *ListBizConditionResponseBodyDataData {
	s.DataOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetDataOwnerName(v string) *ListBizConditionResponseBodyDataData {
	s.DataOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetDes(v string) *ListBizConditionResponseBodyDataData {
	s.Des = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetGmtCreate(v string) *ListBizConditionResponseBodyDataData {
	s.GmtCreate = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetGmtModified(v string) *ListBizConditionResponseBodyDataData {
	s.GmtModified = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetId(v int64) *ListBizConditionResponseBodyDataData {
	s.Id = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetLastModifier(v string) *ListBizConditionResponseBodyDataData {
	s.LastModifier = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetLastModifierName(v string) *ListBizConditionResponseBodyDataData {
	s.LastModifierName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetLogicSwitch(v bool) *ListBizConditionResponseBodyDataData {
	s.LogicSwitch = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetModelId(v int64) *ListBizConditionResponseBodyDataData {
	s.ModelId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetModelType(v string) *ListBizConditionResponseBodyDataData {
	s.ModelType = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetName(v string) *ListBizConditionResponseBodyDataData {
	s.Name = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetOpsOwner(v string) *ListBizConditionResponseBodyDataData {
	s.OpsOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetOpsOwnerName(v string) *ListBizConditionResponseBodyDataData {
	s.OpsOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetOwner(v string) *ListBizConditionResponseBodyDataData {
	s.Owner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetOwnerName(v string) *ListBizConditionResponseBodyDataData {
	s.OwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetProjectCn(v string) *ListBizConditionResponseBodyDataData {
	s.ProjectCn = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetProjectId(v int64) *ListBizConditionResponseBodyDataData {
	s.ProjectId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetProjectName(v string) *ListBizConditionResponseBodyDataData {
	s.ProjectName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetSourceModelProjectId(v int64) *ListBizConditionResponseBodyDataData {
	s.SourceModelProjectId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetSourcePathAttribute(v string) *ListBizConditionResponseBodyDataData {
	s.SourcePathAttribute = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetStatus(v int32) *ListBizConditionResponseBodyDataData {
	s.Status = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetTenantId(v int64) *ListBizConditionResponseBodyDataData {
	s.TenantId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetUsedAttributes(v []*string) *ListBizConditionResponseBodyDataData {
	s.UsedAttributes = v
	return s
}

func (s *ListBizConditionResponseBodyDataData) SetUsedFields(v []*string) *ListBizConditionResponseBodyDataData {
	s.UsedFields = v
	return s
}

func (s *ListBizConditionResponseBodyDataData) Validate() error {
	if s.BizConditionLogics != nil {
		for _, item := range s.BizConditionLogics {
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

type ListBizConditionResponseBodyDataDataBizConditionLogics struct {
	// The filter condition applied to statistics when met. For composite conditions, refer to the itemized logic tree to view the relationships.
	//
	// example:
	//
	// fct_c21c3ac0af.rpc_amount>0
	AdjunctWordLogic *string `json:"AdjunctWordLogic,omitempty" xml:"AdjunctWordLogic,omitempty"`
	// A legacy reserved field. This value is not mapped for the current itemized logic. To query referenced business conditions, use ParentBizConditionIds or LogicSourceIds.
	//
	// example:
	//
	// 701
	AdjunctWordLogicId *string `json:"AdjunctWordLogicId,omitempty" xml:"AdjunctWordLogicId,omitempty"`
	// The business condition associated with the current logic. Pass this value as the Id parameter to GetBizCondition when querying the condition.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The nested relationships of composite conditions, returned as a JSON string. Parse the string first, and then view the referenced conditions and logical relationships by branch.
	//
	// example:
	//
	// {"relation":"OR","subLogics":[{"relation":"EXPRESSION","bizConditionName":"c21c3ac0ax","subLogics":[]},{"relation":"EXPRESSION","bizConditionName":"c21c3ac0ay","subLogics":[]}]}
	BizConditionLogicTreeJson *string `json:"BizConditionLogicTreeJson,omitempty" xml:"BizConditionLogicTreeJson,omitempty"`
	// The ID used to distinguish multiple computing logics of the same object. This cannot be used as the ID of the object itself.
	//
	// example:
	//
	// 223536
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The list of business condition IDs directly referenced by the computing logic. You can query each item by using GetBizCondition.
	LogicSourceIds []*int64 `json:"LogicSourceIds,omitempty" xml:"LogicSourceIds,omitempty" type:"Repeated"`
	// Select GetDimTable or GetFactTable based on ModelType, and pass this value as ModelId. Composite logic may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The name of the source table used by the current computing logic. Combine this with ModelProjectId for location across projects.
	//
	// example:
	//
	// fct_c21c3ac0af
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The ProjectId used when querying the table referenced by this logic. This may differ from the project to which the metric or condition belongs.
	//
	// example:
	//
	// 7308813864180736
	ModelProjectId *int64 `json:"ModelProjectId,omitempty" xml:"ModelProjectId,omitempty"`
	// The type of the source logical table. DIM indicates a dimension table, and DWD indicates a fact table. This is used to select the source details operation.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The list of business condition IDs referenced by the composite logic. You can pass each item as the Id parameter to GetBizCondition to query the condition.
	ParentBizConditionIds []*int64 `json:"ParentBizConditionIds,omitempty" xml:"ParentBizConditionIds,omitempty" type:"Repeated"`
	// The computing period type. Valid values:
	//
	// - 1: Day.
	//
	// - 2: Hour.
	//
	// - 3: Minute.
	//
	// Select the corresponding computing logic based on the period.
	//
	// example:
	//
	// 1
	PeriodType *int32 `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// A legacy field. This value is not populated for the current itemized logic. To view overall dependencies, read SourcePathAttribute on the business condition object.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// A legacy field. This value is not populated for the current itemized logic. To view overall dependencies, read UsedAttributes on the business condition object.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// A legacy field. This value is not populated for the current itemized logic. To view overall dependencies, read UsedFields on the business condition object.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s ListBizConditionResponseBodyDataDataBizConditionLogics) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionResponseBodyDataDataBizConditionLogics) GoString() string {
	return s.String()
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetAdjunctWordLogic() *string {
	return s.AdjunctWordLogic
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetAdjunctWordLogicId() *string {
	return s.AdjunctWordLogicId
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetBizConditionLogicTreeJson() *string {
	return s.BizConditionLogicTreeJson
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetId() *int64 {
	return s.Id
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetLogicSourceIds() []*int64 {
	return s.LogicSourceIds
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetModelName() *string {
	return s.ModelName
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetModelProjectId() *int64 {
	return s.ModelProjectId
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetModelType() *string {
	return s.ModelType
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetParentBizConditionIds() []*int64 {
	return s.ParentBizConditionIds
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetAdjunctWordLogic(v string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.AdjunctWordLogic = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetAdjunctWordLogicId(v string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.AdjunctWordLogicId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetBizConditionId(v int64) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.BizConditionId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetBizConditionLogicTreeJson(v string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.BizConditionLogicTreeJson = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetId(v int64) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.Id = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetLogicSourceIds(v []*int64) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.LogicSourceIds = v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetModelId(v int64) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.ModelId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetModelName(v string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.ModelName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetModelProjectId(v int64) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.ModelProjectId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetModelType(v string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.ModelType = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetParentBizConditionIds(v []*int64) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.ParentBizConditionIds = v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetPeriodType(v int32) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.PeriodType = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetSourcePathAttribute(v string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.SourcePathAttribute = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetUsedAttributes(v []*string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.UsedAttributes = v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) SetUsedFields(v []*string) *ListBizConditionResponseBodyDataDataBizConditionLogics {
	s.UsedFields = v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizConditionLogics) Validate() error {
	return dara.Validate(s)
}

type ListBizConditionResponseBodyDataDataBizEntity struct {
	// The instance identity of the flow associated after entering the approval flow. This can be empty if no approval is initiated.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status, returned when an approval record exists. Valid values:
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
	// The user identifier of the business owner responsible for the business definition.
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
	// The identifier of the business segment to which the entity belongs. This can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the business entity used for display in the interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// 支付事件
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The identifier of the data domain to which the entity belongs. This is used separately from the business segment ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// The user identifier of the data owner responsible for data management.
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
	// The business meaning or usage instructions of the business entity. This can be empty if not filled in.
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
	// The user identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the last modifier of the record. Use LastModifier to identify the user.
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
	// The online status. Valid values:
	//
	// - SUBMITTED: Submitted.
	//
	// - APPROVING: Under approval.
	//
	// - PUBLISHED: Online.
	//
	// - REJECT: Rejected.
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The user identifier of the person responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner of the record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner of the record. Use Owner to identify the user.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The status of the business entity. Valid values:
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
	// For the online status, see OnlineStatus.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subdivided type of the entity. For business objects, valid values are NORMAL (Normal), ENUM (Enumeration), VIRTUAL (Virtual), and HIERARCHY (Hierarchy). For business activities, valid values are BIZ_EVENT (Event), BIZ_SNAPSHOT (Snapshot), and BIZ_PROCESS (Process).
	//
	// example:
	//
	// BIZ_EVENT
	SubdividedType *string `json:"SubdividedType,omitempty" xml:"SubdividedType,omitempty"`
	// The identifier of the tenant to which the record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The category of the business entity. Valid values:
	//
	// - BIZ_OBJECT: Business object.
	//
	// - BIZ_PROCESS: Business activity.
	//
	// For specific subtypes, see SubdividedType.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListBizConditionResponseBodyDataDataBizEntity) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionResponseBodyDataDataBizEntity) GoString() string {
	return s.String()
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetCn() *string {
	return s.Cn
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetDes() *string {
	return s.Des
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetId() *int64 {
	return s.Id
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetName() *string {
	return s.Name
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetOwner() *string {
	return s.Owner
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetStatus() *int32 {
	return s.Status
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) GetType() *string {
	return s.Type
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetApprovalProcessId(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.ApprovalProcessId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetApprovalStatus(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.ApprovalStatus = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetBizOwner(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.BizOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetBizOwnerName(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.BizOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetBizUnitId(v int64) *ListBizConditionResponseBodyDataDataBizEntity {
	s.BizUnitId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetCn(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.Cn = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetDataDomainId(v int64) *ListBizConditionResponseBodyDataDataBizEntity {
	s.DataDomainId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetDataOwner(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.DataOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetDataOwnerName(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.DataOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetDes(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.Des = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetGmtCreate(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.GmtCreate = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetGmtModified(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.GmtModified = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetId(v int64) *ListBizConditionResponseBodyDataDataBizEntity {
	s.Id = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetLastModifier(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.LastModifier = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetLastModifierName(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.LastModifierName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetName(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.Name = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetOnlineStatus(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.OnlineStatus = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetOpsOwner(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.OpsOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetOpsOwnerName(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.OpsOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetOwner(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.Owner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetOwnerName(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.OwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetStatus(v int32) *ListBizConditionResponseBodyDataDataBizEntity {
	s.Status = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetSubdividedType(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.SubdividedType = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetTenantId(v int64) *ListBizConditionResponseBodyDataDataBizEntity {
	s.TenantId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) SetType(v string) *ListBizConditionResponseBodyDataDataBizEntity {
	s.Type = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataBizEntity) Validate() error {
	return dara.Validate(s)
}

type ListBizConditionResponseBodyDataDataDataDomain struct {
	// The English abbreviation configured for the data domain. This can be used to identify the data domain part in naming.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The user identifier of the business owner responsible for the business definition.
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
	// The identifier of the business segment to which the entity belongs. This can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name used to display the data domain in the interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// Transaction
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user identifier of the data owner responsible for data management.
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
	// The business meaning or usage instructions of the data domain. This field can be empty if not filled in.
	//
	// example:
	//
	// Transaction description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The Chinese path that includes the name of the parent data domain.
	//
	// example:
	//
	// Transaction/Payment
	FullCn *string `json:"FullCn,omitempty" xml:"FullCn,omitempty"`
	// The English path that includes the name of the parent data domain.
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
	// The user identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the last modifier of the record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name that identifies the data domain. To display the Chinese name, use Cn.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user identifier of the person responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner of the record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner of the record. Use Owner to identify the user.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The ID of the direct parent data domain in a data domain hierarchy. Top-level data domains may not have a parent.
	//
	// example:
	//
	// 102
	ParentDataDomainId *int64 `json:"ParentDataDomainId,omitempty" xml:"ParentDataDomainId,omitempty"`
	// The identifier of the tenant to which the record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s ListBizConditionResponseBodyDataDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionResponseBodyDataDataDataDomain) GoString() string {
	return s.String()
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetName() *string {
	return s.Name
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetAbbreviation(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetBizOwner(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetBizOwnerName(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetBizUnitId(v int64) *ListBizConditionResponseBodyDataDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetCn(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.Cn = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetDataOwner(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetDataOwnerName(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetDes(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.Des = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetFullCn(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetFullName(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.FullName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetGmtCreate(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetGmtModified(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetId(v int64) *ListBizConditionResponseBodyDataDataDataDomain {
	s.Id = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetLastModifier(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetLastModifierName(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetName(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.Name = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetOpsOwner(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetOpsOwnerName(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetOwner(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.Owner = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetOwnerName(v string) *ListBizConditionResponseBodyDataDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetParentDataDomainId(v int64) *ListBizConditionResponseBodyDataDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) SetTenantId(v int64) *ListBizConditionResponseBodyDataDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *ListBizConditionResponseBodyDataDataDataDomain) Validate() error {
	return dara.Validate(s)
}
