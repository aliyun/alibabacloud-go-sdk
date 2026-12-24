// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetBizConditionResponseBody
	GetCode() *string
	SetData(v *GetBizConditionResponseBodyData) *GetBizConditionResponseBody
	GetData() *GetBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *GetBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetBizConditionResponseBody
	GetSuccess() *bool
}

type GetBizConditionResponseBody struct {
	// The error code. A value of OK indicates that the request is normal.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The details of the business condition queried. The content is determined by Env and QueryDraft.
	Data *GetBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *GetBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetBizConditionResponseBody) GetData() *GetBizConditionResponseBodyData {
	return s.Data
}

func (s *GetBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetBizConditionResponseBody) SetCode(v string) *GetBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *GetBizConditionResponseBody) SetData(v *GetBizConditionResponseBodyData) *GetBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *GetBizConditionResponseBody) SetHttpStatusCode(v int32) *GetBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetBizConditionResponseBody) SetMessage(v string) *GetBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *GetBizConditionResponseBody) SetRequestId(v string) *GetBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetBizConditionResponseBody) SetSuccess(v bool) *GetBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *GetBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetBizConditionResponseBodyData struct {
	// The filter condition applied to statistics when met. For composite conditions, refer to the itemized logic tree for relationships.
	//
	// example:
	//
	// fct_c21c3ac0af.rpc_amount>0
	AdjunctWordLogic *string `json:"AdjunctWordLogic,omitempty" xml:"AdjunctWordLogic,omitempty"`
	// The condition logic organized by calculation period. For basic conditions, view the filter expression. For composite conditions, view the parent condition ID and the composite logic tree.
	BizConditionLogics []*GetBizConditionResponseBodyDataBizConditionLogics `json:"BizConditionLogics,omitempty" xml:"BizConditionLogics,omitempty" type:"Repeated"`
	// 0 indicates a basic business condition, and 2 indicates a composite business condition. In legacy data, 1 indicates a derived business condition.
	//
	// example:
	//
	// 0
	BizConditionType *int32 `json:"BizConditionType,omitempty" xml:"BizConditionType,omitempty"`
	// The information about the associated business entity. Type distinguishes between business objects and business activities, and SubdividedType provides the subdivided type.
	BizEntity *GetBizConditionResponseBodyDataBizEntity `json:"BizEntity,omitempty" xml:"BizEntity,omitempty" type:"Struct"`
	// The identifier of the associated business object or business activity. For the entity type, refer to BizEntity.Type.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// The entity classification code in legacy records. This field may be empty. To distinguish between business objects and business activities, use BizEntity.Type.
	//
	// example:
	//
	// 1
	BizEntityType *int64 `json:"BizEntityType,omitempty" xml:"BizEntityType,omitempty"`
	// The identifier of the user responsible for the business caliber.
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
	// The Chinese name of the business unit for display purposes. To query, use BizUnitId.
	//
	// example:
	//
	// Transaction
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The identifier of the business unit to which it belongs. This can be used to limit the list query scope.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the business qualifier for display in the console. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// Valid payment
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The information about the data domain to which the entity belongs, including the identifier and name of the current level and the identifier of the parent data domain. This can be used to determine business ownership.
	DataDomain *GetBizConditionResponseBodyDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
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
	// The description of the business condition, which records its business meaning or usage instructions. This field can be left empty.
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
	// The object ID used to query the details of the business condition. Pass this value to the Id parameter of GetBizCondition.
	//
	// example:
	//
	// 223535
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the last modifier for this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// Specifies whether compute logic is configured. If the value is true, view the itemized logic by period. If the value is false, homogeneous queries may not have available groups.
	//
	// example:
	//
	// true
	LogicSwitch *bool `json:"LogicSwitch,omitempty" xml:"LogicSwitch,omitempty"`
	// Select GetDimTable or GetFactTable based on ModelType and pass this value as ModelId. Composite logic may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// DIM indicates a dimension table, and DWD indicates a fact table. Used to select the source details API operation.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The English name of the business condition. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0ay
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user identifier of the owner responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for the record. To identify the user, use OpsOwner.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after a personnel change.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for the record. To identify the user, use Owner.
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
	// The English name of the project to which the object belongs. Use the corresponding project ID when calling the detail operation.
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
	// The development status. Valid values:
	//
	// - 0: Draft.
	//
	// - 1: Submitting.
	//
	// - 2: Submitted.
	//
	// - 100: Developing.
	//
	// Objects submitted in the development environment must be separately published to the production environment.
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
	// The list of attributes referenced in the compute expression. This is used to verify logical attribute dependencies.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of field names referenced in the compute expression. The field names may include the source table prefix, such as fct_c21c3ac0af.rpc_amount.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s GetBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetBizConditionResponseBodyData) GetAdjunctWordLogic() *string {
	return s.AdjunctWordLogic
}

func (s *GetBizConditionResponseBodyData) GetBizConditionLogics() []*GetBizConditionResponseBodyDataBizConditionLogics {
	return s.BizConditionLogics
}

func (s *GetBizConditionResponseBodyData) GetBizConditionType() *int32 {
	return s.BizConditionType
}

func (s *GetBizConditionResponseBodyData) GetBizEntity() *GetBizConditionResponseBodyDataBizEntity {
	return s.BizEntity
}

func (s *GetBizConditionResponseBodyData) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *GetBizConditionResponseBodyData) GetBizEntityType() *int64 {
	return s.BizEntityType
}

func (s *GetBizConditionResponseBodyData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetBizConditionResponseBodyData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetBizConditionResponseBodyData) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetBizConditionResponseBodyData) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetBizConditionResponseBodyData) GetCn() *string {
	return s.Cn
}

func (s *GetBizConditionResponseBodyData) GetDataDomain() *GetBizConditionResponseBodyDataDataDomain {
	return s.DataDomain
}

func (s *GetBizConditionResponseBodyData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetBizConditionResponseBodyData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetBizConditionResponseBodyData) GetDes() *string {
	return s.Des
}

func (s *GetBizConditionResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetBizConditionResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetBizConditionResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionResponseBodyData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetBizConditionResponseBodyData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetBizConditionResponseBodyData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetBizConditionResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetBizConditionResponseBodyData) GetModelType() *string {
	return s.ModelType
}

func (s *GetBizConditionResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetBizConditionResponseBodyData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetBizConditionResponseBodyData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetBizConditionResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetBizConditionResponseBodyData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetBizConditionResponseBodyData) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *GetBizConditionResponseBodyData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetBizConditionResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetBizConditionResponseBodyData) GetSourceModelProjectId() *int64 {
	return s.SourceModelProjectId
}

func (s *GetBizConditionResponseBodyData) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetBizConditionResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *GetBizConditionResponseBodyData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetBizConditionResponseBodyData) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetBizConditionResponseBodyData) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetBizConditionResponseBodyData) SetAdjunctWordLogic(v string) *GetBizConditionResponseBodyData {
	s.AdjunctWordLogic = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizConditionLogics(v []*GetBizConditionResponseBodyDataBizConditionLogics) *GetBizConditionResponseBodyData {
	s.BizConditionLogics = v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizConditionType(v int32) *GetBizConditionResponseBodyData {
	s.BizConditionType = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizEntity(v *GetBizConditionResponseBodyDataBizEntity) *GetBizConditionResponseBodyData {
	s.BizEntity = v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizEntityId(v int64) *GetBizConditionResponseBodyData {
	s.BizEntityId = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizEntityType(v int64) *GetBizConditionResponseBodyData {
	s.BizEntityType = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizOwner(v string) *GetBizConditionResponseBodyData {
	s.BizOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizOwnerName(v string) *GetBizConditionResponseBodyData {
	s.BizOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizUnitCn(v string) *GetBizConditionResponseBodyData {
	s.BizUnitCn = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetBizUnitId(v int64) *GetBizConditionResponseBodyData {
	s.BizUnitId = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetCn(v string) *GetBizConditionResponseBodyData {
	s.Cn = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetDataDomain(v *GetBizConditionResponseBodyDataDataDomain) *GetBizConditionResponseBodyData {
	s.DataDomain = v
	return s
}

func (s *GetBizConditionResponseBodyData) SetDataOwner(v string) *GetBizConditionResponseBodyData {
	s.DataOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetDataOwnerName(v string) *GetBizConditionResponseBodyData {
	s.DataOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetDes(v string) *GetBizConditionResponseBodyData {
	s.Des = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetGmtCreate(v string) *GetBizConditionResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetGmtModified(v string) *GetBizConditionResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetId(v int64) *GetBizConditionResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetLastModifier(v string) *GetBizConditionResponseBodyData {
	s.LastModifier = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetLastModifierName(v string) *GetBizConditionResponseBodyData {
	s.LastModifierName = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetLogicSwitch(v bool) *GetBizConditionResponseBodyData {
	s.LogicSwitch = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetModelId(v int64) *GetBizConditionResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetModelType(v string) *GetBizConditionResponseBodyData {
	s.ModelType = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetName(v string) *GetBizConditionResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetOpsOwner(v string) *GetBizConditionResponseBodyData {
	s.OpsOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetOpsOwnerName(v string) *GetBizConditionResponseBodyData {
	s.OpsOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetOwner(v string) *GetBizConditionResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetOwnerName(v string) *GetBizConditionResponseBodyData {
	s.OwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetProjectCn(v string) *GetBizConditionResponseBodyData {
	s.ProjectCn = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetProjectId(v int64) *GetBizConditionResponseBodyData {
	s.ProjectId = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetProjectName(v string) *GetBizConditionResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetSourceModelProjectId(v int64) *GetBizConditionResponseBodyData {
	s.SourceModelProjectId = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetSourcePathAttribute(v string) *GetBizConditionResponseBodyData {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetStatus(v int32) *GetBizConditionResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetTenantId(v int64) *GetBizConditionResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetBizConditionResponseBodyData) SetUsedAttributes(v []*string) *GetBizConditionResponseBodyData {
	s.UsedAttributes = v
	return s
}

func (s *GetBizConditionResponseBodyData) SetUsedFields(v []*string) *GetBizConditionResponseBodyData {
	s.UsedFields = v
	return s
}

func (s *GetBizConditionResponseBodyData) Validate() error {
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

type GetBizConditionResponseBodyDataBizConditionLogics struct {
	// The filter condition applied to statistics when met. For composite conditions, refer to the itemized logic tree for relationships.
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
	// The business condition associated with the current logic. Pass this value as the Id parameter to GetBizCondition when querying conditions.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The nested relationship of composite conditions, returned as a JSON string. Parse it first, and then view the referenced conditions and logical relationships by branch.
	//
	// example:
	//
	// {"relation":"OR","subLogics":[{"relation":"EXPRESSION","bizConditionName":"c21c3ac0ax","subLogics":[]},{"relation":"EXPRESSION","bizConditionName":"c21c3ac0ay","subLogics":[]}]}
	BizConditionLogicTreeJson *string `json:"BizConditionLogicTreeJson,omitempty" xml:"BizConditionLogicTreeJson,omitempty"`
	// Distinguishes multiple calculation logics of the same object. This cannot be used as the ID of the object itself.
	//
	// example:
	//
	// 223536
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The list of business condition IDs directly referenced by the calculation logic. You can query each item by using GetBizCondition.
	LogicSourceIds []*int64 `json:"LogicSourceIds,omitempty" xml:"LogicSourceIds,omitempty" type:"Repeated"`
	// Select GetDimTable or GetFactTable based on ModelType and pass this value as ModelId. Composite logic may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The name of the source table used by the current calculation logic. Combine with ModelProjectId for cross-project positioning.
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
	// DIM indicates a dimension table, and DWD indicates a fact table. Used to select the source details API operation.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The list of business condition IDs referenced by the composite logic. You can pass each item as the Id parameter to GetBizCondition to query the condition.
	ParentBizConditionIds []*int64 `json:"ParentBizConditionIds,omitempty" xml:"ParentBizConditionIds,omitempty" type:"Repeated"`
	// 1 indicates day, 2 indicates hour, and 3 indicates minute. Select the corresponding calculation logic based on the period.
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

func (s GetBizConditionResponseBodyDataBizConditionLogics) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionResponseBodyDataBizConditionLogics) GoString() string {
	return s.String()
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetAdjunctWordLogic() *string {
	return s.AdjunctWordLogic
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetAdjunctWordLogicId() *string {
	return s.AdjunctWordLogicId
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetBizConditionLogicTreeJson() *string {
	return s.BizConditionLogicTreeJson
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetLogicSourceIds() []*int64 {
	return s.LogicSourceIds
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetModelName() *string {
	return s.ModelName
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetModelProjectId() *int64 {
	return s.ModelProjectId
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetModelType() *string {
	return s.ModelType
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetParentBizConditionIds() []*int64 {
	return s.ParentBizConditionIds
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetAdjunctWordLogic(v string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.AdjunctWordLogic = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetAdjunctWordLogicId(v string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.AdjunctWordLogicId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetBizConditionId(v int64) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.BizConditionId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetBizConditionLogicTreeJson(v string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.BizConditionLogicTreeJson = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetId(v int64) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.Id = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetLogicSourceIds(v []*int64) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.LogicSourceIds = v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetModelId(v int64) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.ModelId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetModelName(v string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.ModelName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetModelProjectId(v int64) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.ModelProjectId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetModelType(v string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.ModelType = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetParentBizConditionIds(v []*int64) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.ParentBizConditionIds = v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetPeriodType(v int32) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.PeriodType = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetSourcePathAttribute(v string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetUsedAttributes(v []*string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.UsedAttributes = v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) SetUsedFields(v []*string) *GetBizConditionResponseBodyDataBizConditionLogics {
	s.UsedFields = v
	return s
}

func (s *GetBizConditionResponseBodyDataBizConditionLogics) Validate() error {
	return dara.Validate(s)
}

type GetBizConditionResponseBodyDataBizEntity struct {
	// The flow instance identity associated after entering the approval flow. This can be empty if no approval is initiated.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// Returned when an approval record exists. Valid values: INIT: Initial. APPROVING: Approving. AGREE: Approved. REJECT: Rejected. FAILED: Failed. REVOKE: Revoked.
	//
	// example:
	//
	// INIT
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The identifier of the user responsible for the business caliber.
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
	// The identifier of the business unit to which it belongs. This can be used to limit the list query scope.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// Used to display the business entity in the UI. For the English name, see Name.
	//
	// example:
	//
	// 支付事件
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// Used to identify the data domain to which it belongs. This is used separately from the business unit ID.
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
	// Records the business meaning or usage instructions of the business entity. This can be empty if not filled in.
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
	// The display name of the last modifier for this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the business entity. To display the Chinese name, use Cn.
	//
	// example:
	//
	// c21c3ac0aof
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The online status. Valid values: SUBMITTED: Submitted. APPROVING: Under approval. PUBLISHED: Online. REJECT: Rejected.
	//
	// example:
	//
	// PUBLISHED
	OnlineStatus *string `json:"OnlineStatus,omitempty" xml:"OnlineStatus,omitempty"`
	// The user identifier of the owner responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for the record. To identify the user, use OpsOwner.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after a personnel change.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for the record. To identify the user, use Owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The status of the business entity. Valid values: 0: Draft. 1: Submitting. 2: Submitted. 100: Developing. 200: Publishing. 201: Published. For the online status, refer to OnlineStatus.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subdivided type of the entity. Business objects include NORMAL, ENUM, VIRTUAL, and HIERARCHY. Business activities include BIZ_EVENT, BIZ_SNAPSHOT, and BIZ_PROCESS.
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
	// The type of the business entity. BIZ_OBJECT indicates a business object, and BIZ_PROCESS indicates a business activity. For specific subtypes, refer to SubdividedType.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetBizConditionResponseBodyDataBizEntity) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionResponseBodyDataBizEntity) GoString() string {
	return s.String()
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetCn() *string {
	return s.Cn
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetDes() *string {
	return s.Des
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetName() *string {
	return s.Name
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetOwner() *string {
	return s.Owner
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetStatus() *int32 {
	return s.Status
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetBizConditionResponseBodyDataBizEntity) GetType() *string {
	return s.Type
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetApprovalProcessId(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetApprovalStatus(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.ApprovalStatus = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetBizOwner(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.BizOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetBizOwnerName(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.BizOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetBizUnitId(v int64) *GetBizConditionResponseBodyDataBizEntity {
	s.BizUnitId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetCn(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.Cn = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetDataDomainId(v int64) *GetBizConditionResponseBodyDataBizEntity {
	s.DataDomainId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetDataOwner(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.DataOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetDataOwnerName(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.DataOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetDes(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.Des = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetGmtCreate(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.GmtCreate = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetGmtModified(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.GmtModified = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetId(v int64) *GetBizConditionResponseBodyDataBizEntity {
	s.Id = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetLastModifier(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.LastModifier = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetLastModifierName(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.LastModifierName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetName(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.Name = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetOnlineStatus(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.OnlineStatus = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetOpsOwner(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.OpsOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetOpsOwnerName(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.OpsOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetOwner(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.Owner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetOwnerName(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.OwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetStatus(v int32) *GetBizConditionResponseBodyDataBizEntity {
	s.Status = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetSubdividedType(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.SubdividedType = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetTenantId(v int64) *GetBizConditionResponseBodyDataBizEntity {
	s.TenantId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) SetType(v string) *GetBizConditionResponseBodyDataBizEntity {
	s.Type = &v
	return s
}

func (s *GetBizConditionResponseBodyDataBizEntity) Validate() error {
	return dara.Validate(s)
}

type GetBizConditionResponseBodyDataDataDomain struct {
	// The English abbreviation configured for the data domain. This can be used to identify the data domain part in a name.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The identifier of the user responsible for the business caliber.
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
	// The identifier of the business unit to which it belongs. This can be used to limit the list query scope.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the data domain for display in the console. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// Transaction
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
	// The identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the last modifier for this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the data domain. To display the Chinese name, use Cn.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user identifier of the owner responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for the record. To identify the user, use OpsOwner.
	//
	// example:
	//
	// Sample user
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after a personnel change.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for the record. To identify the user, use Owner.
	//
	// example:
	//
	// Sample user
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The ID of the direct parent data domain in the data domain hierarchy. Top-level domains may not have a parent.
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

func (s GetBizConditionResponseBodyDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionResponseBodyDataDataDomain) GoString() string {
	return s.String()
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetName() *string {
	return s.Name
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetBizConditionResponseBodyDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetAbbreviation(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetBizOwner(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetBizOwnerName(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetBizUnitId(v int64) *GetBizConditionResponseBodyDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetCn(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.Cn = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetDataOwner(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetDataOwnerName(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetDes(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.Des = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetFullCn(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetFullName(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.FullName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetGmtCreate(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetGmtModified(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetId(v int64) *GetBizConditionResponseBodyDataDataDomain {
	s.Id = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetLastModifier(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetLastModifierName(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetName(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.Name = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetOpsOwner(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetOpsOwnerName(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetOwner(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.Owner = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetOwnerName(v string) *GetBizConditionResponseBodyDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetParentDataDomainId(v int64) *GetBizConditionResponseBodyDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) SetTenantId(v int64) *GetBizConditionResponseBodyDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *GetBizConditionResponseBodyDataDataDomain) Validate() error {
	return dara.Validate(s)
}
