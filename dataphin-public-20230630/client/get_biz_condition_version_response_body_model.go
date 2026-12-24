// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBizConditionVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetBizConditionVersionResponseBody
	GetCode() *string
	SetData(v *GetBizConditionVersionResponseBodyData) *GetBizConditionVersionResponseBody
	GetData() *GetBizConditionVersionResponseBodyData
	SetHttpStatusCode(v int32) *GetBizConditionVersionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetBizConditionVersionResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetBizConditionVersionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetBizConditionVersionResponseBody
	GetSuccess() *bool
}

type GetBizConditionVersionResponseBody struct {
	// The error code. A value of OK indicates that the request is normal.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The snapshot and version information of the business filter for a specified version. For the version number, see VersionDTO.Version.
	Data *GetBizConditionVersionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetBizConditionVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionResponseBody) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetBizConditionVersionResponseBody) GetData() *GetBizConditionVersionResponseBodyData {
	return s.Data
}

func (s *GetBizConditionVersionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetBizConditionVersionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetBizConditionVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetBizConditionVersionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetBizConditionVersionResponseBody) SetCode(v string) *GetBizConditionVersionResponseBody {
	s.Code = &v
	return s
}

func (s *GetBizConditionVersionResponseBody) SetData(v *GetBizConditionVersionResponseBodyData) *GetBizConditionVersionResponseBody {
	s.Data = v
	return s
}

func (s *GetBizConditionVersionResponseBody) SetHttpStatusCode(v int32) *GetBizConditionVersionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetBizConditionVersionResponseBody) SetMessage(v string) *GetBizConditionVersionResponseBody {
	s.Message = &v
	return s
}

func (s *GetBizConditionVersionResponseBody) SetRequestId(v string) *GetBizConditionVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetBizConditionVersionResponseBody) SetSuccess(v bool) *GetBizConditionVersionResponseBody {
	s.Success = &v
	return s
}

func (s *GetBizConditionVersionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetBizConditionVersionResponseBodyData struct {
	// The filter condition that includes data in statistics when met. For composite filters, you can view the relationships in the itemized logic tree.
	//
	// example:
	//
	// fct_c21c3ac0af.rpc_amount>0
	AdjunctWordLogic *string `json:"AdjunctWordLogic,omitempty" xml:"AdjunctWordLogic,omitempty"`
	// The filter logic organized by computing period. For basic filters, view the filter expression. For composite filters, view the parent filter ID and the composite logic tree.
	BizConditionLogics []*GetBizConditionVersionResponseBodyDataBizConditionLogics `json:"BizConditionLogics,omitempty" xml:"BizConditionLogics,omitempty" type:"Repeated"`
	// The business filter type. Valid values: 0 for basic business filter, and 2 for composite business filter. In legacy data, 1 indicates a derived business filter.
	//
	// example:
	//
	// 0
	BizConditionType *int32 `json:"BizConditionType,omitempty" xml:"BizConditionType,omitempty"`
	// The information about the associated business entity. Type distinguishes between business objects and business activities, and SubdividedType provides the subdivided type.
	BizEntity *GetBizConditionVersionResponseBodyDataBizEntity `json:"BizEntity,omitempty" xml:"BizEntity,omitempty" type:"Struct"`
	// The identifier of the associated business object or business activity. For the entity category, see BizEntity.Type.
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
	// Sample User
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The Chinese name used to display the business unit. To query the business unit, use BizUnitId.
	//
	// example:
	//
	// 交易
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The identifier of the business division to which the entity belongs. This value can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name used to display the business qualifier in the user interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// 有效支付
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The information about the data domain to which the entity belongs, including the identifier and name of the current level and the identifier of the parent data domain. This information can be used to locate the business ownership.
	DataDomain *GetBizConditionVersionResponseBodyDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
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
	// Sample User
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// Records the business meaning or usage instructions of the business condition. This field can be empty if not specified.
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
	// The user identifier of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The display name of the last modifier for this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample User
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// Indicates whether calculation logic is configured. If the value is true, view the itemized logic by period. If the value is false, same-source queries may not have available groups.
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
	// The type of the source logical table. Valid values: DIM for dimension table, and DWD for fact table. This parameter is used to select the source details API operation.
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
	// The user identifier of the person responsible for daily O&M.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. To identify the user, use OpsOwner.
	//
	// example:
	//
	// Sample User
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after a personnel change.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for this record. To identify the user, use Owner.
	//
	// example:
	//
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The display name of the project to which the object belongs.
	//
	// example:
	//
	// 交易开发项目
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
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The list of attributes referenced in the calculation expression. This list is used to verify logical attribute dependencies.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// The list of field names referenced in the calculation expression. The field names may contain the source table prefix, such as fct_c21c3ac0af.rpc_amount.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
	// The version record selected for the current query. Version is the submitted version number, and ModelId is the modeling object ID.
	VersionDTO *GetBizConditionVersionResponseBodyDataVersionDTO `json:"VersionDTO,omitempty" xml:"VersionDTO,omitempty" type:"Struct"`
}

func (s GetBizConditionVersionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionResponseBodyData) GetAdjunctWordLogic() *string {
	return s.AdjunctWordLogic
}

func (s *GetBizConditionVersionResponseBodyData) GetBizConditionLogics() []*GetBizConditionVersionResponseBodyDataBizConditionLogics {
	return s.BizConditionLogics
}

func (s *GetBizConditionVersionResponseBodyData) GetBizConditionType() *int32 {
	return s.BizConditionType
}

func (s *GetBizConditionVersionResponseBodyData) GetBizEntity() *GetBizConditionVersionResponseBodyDataBizEntity {
	return s.BizEntity
}

func (s *GetBizConditionVersionResponseBodyData) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *GetBizConditionVersionResponseBodyData) GetBizEntityType() *int64 {
	return s.BizEntityType
}

func (s *GetBizConditionVersionResponseBodyData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetBizConditionVersionResponseBodyData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetBizConditionVersionResponseBodyData) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetBizConditionVersionResponseBodyData) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetBizConditionVersionResponseBodyData) GetCn() *string {
	return s.Cn
}

func (s *GetBizConditionVersionResponseBodyData) GetDataDomain() *GetBizConditionVersionResponseBodyDataDataDomain {
	return s.DataDomain
}

func (s *GetBizConditionVersionResponseBodyData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetBizConditionVersionResponseBodyData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetBizConditionVersionResponseBodyData) GetDes() *string {
	return s.Des
}

func (s *GetBizConditionVersionResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetBizConditionVersionResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetBizConditionVersionResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionVersionResponseBodyData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetBizConditionVersionResponseBodyData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetBizConditionVersionResponseBodyData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetBizConditionVersionResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetBizConditionVersionResponseBodyData) GetModelType() *string {
	return s.ModelType
}

func (s *GetBizConditionVersionResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetBizConditionVersionResponseBodyData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetBizConditionVersionResponseBodyData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetBizConditionVersionResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetBizConditionVersionResponseBodyData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetBizConditionVersionResponseBodyData) GetProjectCn() *string {
	return s.ProjectCn
}

func (s *GetBizConditionVersionResponseBodyData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetBizConditionVersionResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetBizConditionVersionResponseBodyData) GetSourceModelProjectId() *int64 {
	return s.SourceModelProjectId
}

func (s *GetBizConditionVersionResponseBodyData) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetBizConditionVersionResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *GetBizConditionVersionResponseBodyData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetBizConditionVersionResponseBodyData) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetBizConditionVersionResponseBodyData) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetBizConditionVersionResponseBodyData) GetVersionDTO() *GetBizConditionVersionResponseBodyDataVersionDTO {
	return s.VersionDTO
}

func (s *GetBizConditionVersionResponseBodyData) SetAdjunctWordLogic(v string) *GetBizConditionVersionResponseBodyData {
	s.AdjunctWordLogic = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizConditionLogics(v []*GetBizConditionVersionResponseBodyDataBizConditionLogics) *GetBizConditionVersionResponseBodyData {
	s.BizConditionLogics = v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizConditionType(v int32) *GetBizConditionVersionResponseBodyData {
	s.BizConditionType = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizEntity(v *GetBizConditionVersionResponseBodyDataBizEntity) *GetBizConditionVersionResponseBodyData {
	s.BizEntity = v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizEntityId(v int64) *GetBizConditionVersionResponseBodyData {
	s.BizEntityId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizEntityType(v int64) *GetBizConditionVersionResponseBodyData {
	s.BizEntityType = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizOwner(v string) *GetBizConditionVersionResponseBodyData {
	s.BizOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizOwnerName(v string) *GetBizConditionVersionResponseBodyData {
	s.BizOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizUnitCn(v string) *GetBizConditionVersionResponseBodyData {
	s.BizUnitCn = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetBizUnitId(v int64) *GetBizConditionVersionResponseBodyData {
	s.BizUnitId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetCn(v string) *GetBizConditionVersionResponseBodyData {
	s.Cn = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetDataDomain(v *GetBizConditionVersionResponseBodyDataDataDomain) *GetBizConditionVersionResponseBodyData {
	s.DataDomain = v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetDataOwner(v string) *GetBizConditionVersionResponseBodyData {
	s.DataOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetDataOwnerName(v string) *GetBizConditionVersionResponseBodyData {
	s.DataOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetDes(v string) *GetBizConditionVersionResponseBodyData {
	s.Des = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetGmtCreate(v string) *GetBizConditionVersionResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetGmtModified(v string) *GetBizConditionVersionResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetId(v int64) *GetBizConditionVersionResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetLastModifier(v string) *GetBizConditionVersionResponseBodyData {
	s.LastModifier = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetLastModifierName(v string) *GetBizConditionVersionResponseBodyData {
	s.LastModifierName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetLogicSwitch(v bool) *GetBizConditionVersionResponseBodyData {
	s.LogicSwitch = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetModelId(v int64) *GetBizConditionVersionResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetModelType(v string) *GetBizConditionVersionResponseBodyData {
	s.ModelType = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetName(v string) *GetBizConditionVersionResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetOpsOwner(v string) *GetBizConditionVersionResponseBodyData {
	s.OpsOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetOpsOwnerName(v string) *GetBizConditionVersionResponseBodyData {
	s.OpsOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetOwner(v string) *GetBizConditionVersionResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetOwnerName(v string) *GetBizConditionVersionResponseBodyData {
	s.OwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetProjectCn(v string) *GetBizConditionVersionResponseBodyData {
	s.ProjectCn = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetProjectId(v int64) *GetBizConditionVersionResponseBodyData {
	s.ProjectId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetProjectName(v string) *GetBizConditionVersionResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetSourceModelProjectId(v int64) *GetBizConditionVersionResponseBodyData {
	s.SourceModelProjectId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetSourcePathAttribute(v string) *GetBizConditionVersionResponseBodyData {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetStatus(v int32) *GetBizConditionVersionResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetTenantId(v int64) *GetBizConditionVersionResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetUsedAttributes(v []*string) *GetBizConditionVersionResponseBodyData {
	s.UsedAttributes = v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetUsedFields(v []*string) *GetBizConditionVersionResponseBodyData {
	s.UsedFields = v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) SetVersionDTO(v *GetBizConditionVersionResponseBodyDataVersionDTO) *GetBizConditionVersionResponseBodyData {
	s.VersionDTO = v
	return s
}

func (s *GetBizConditionVersionResponseBodyData) Validate() error {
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
	if s.VersionDTO != nil {
		if err := s.VersionDTO.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetBizConditionVersionResponseBodyDataBizConditionLogics struct {
	// The filter condition that includes data in statistics when met. For composite filters, you can view the relationships in the itemized logic tree.
	//
	// example:
	//
	// fct_c21c3ac0af.rpc_amount>0
	AdjunctWordLogic *string `json:"AdjunctWordLogic,omitempty" xml:"AdjunctWordLogic,omitempty"`
	// A legacy reserved field. This value is not mapped for the current itemized logic. To query referenced business filters, use ParentBizConditionIds or LogicSourceIds.
	//
	// example:
	//
	// 701
	AdjunctWordLogicId *string `json:"AdjunctWordLogicId,omitempty" xml:"AdjunctWordLogicId,omitempty"`
	// The business filter associated with the current logic. Pass this value as the Id parameter when calling GetBizCondition to query the filter condition.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The nesting relationship of composite conditions, returned as a JSON string. Parse the string first, and then view the referenced filters and logical relationships by branch.
	//
	// example:
	//
	// {"relation":"OR","subLogics":[{"relation":"EXPRESSION","bizConditionName":"c21c3ac0ax","subLogics":[]},{"relation":"EXPRESSION","bizConditionName":"c21c3ac0ay","subLogics":[]}]}
	BizConditionLogicTreeJson *string `json:"BizConditionLogicTreeJson,omitempty" xml:"BizConditionLogicTreeJson,omitempty"`
	// Distinguishes multiple computing logics of the same object. This value cannot be used as the ID of the object itself.
	//
	// example:
	//
	// 223536
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The list of business filter IDs directly referenced by the computing logic. You can query each item by using GetBizCondition.
	LogicSourceIds []*int64 `json:"LogicSourceIds,omitempty" xml:"LogicSourceIds,omitempty" type:"Repeated"`
	// Select GetDimTable or GetFactTable based on ModelType, and pass this value as ModelId. Composite logic may not have a single source.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The name of the source table used by the current computing logic. Combine this value with ModelProjectId for cross-project positioning.
	//
	// example:
	//
	// fct_c21c3ac0af
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The ProjectId used when querying the table referenced by this logic. This value may differ from the project to which the metric or filter belongs.
	//
	// example:
	//
	// 7308813864180736
	ModelProjectId *int64 `json:"ModelProjectId,omitempty" xml:"ModelProjectId,omitempty"`
	// The type of the source logical table. Valid values: DIM for dimension table, and DWD for fact table. This parameter is used to select the source details API operation.
	//
	// example:
	//
	// DWD
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The list of business filter IDs referenced by the composite logic. You can pass each ID as the Id parameter to GetBizCondition to query the condition.
	ParentBizConditionIds []*int64 `json:"ParentBizConditionIds,omitempty" xml:"ParentBizConditionIds,omitempty" type:"Repeated"`
	// The computing period type. Valid values: 1 for day, 2 for hour, and 3 for minute. Select the corresponding computing logic based on the period.
	//
	// example:
	//
	// 1
	PeriodType *int32 `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// A legacy field. This value is not populated for the current itemized logic. To view overall dependencies, read SourcePathAttribute on the business filter object.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an.c21c3ac0aon_id
	SourcePathAttribute *string `json:"SourcePathAttribute,omitempty" xml:"SourcePathAttribute,omitempty"`
	// A legacy field. This value is not populated for the current itemized logic. To view overall dependencies, read UsedAttributes on the business filter object.
	UsedAttributes []*string `json:"UsedAttributes,omitempty" xml:"UsedAttributes,omitempty" type:"Repeated"`
	// A legacy field. This value is not populated for the current itemized logic. To view overall dependencies, read UsedFields on the business filter object.
	UsedFields []*string `json:"UsedFields,omitempty" xml:"UsedFields,omitempty" type:"Repeated"`
}

func (s GetBizConditionVersionResponseBodyDataBizConditionLogics) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionResponseBodyDataBizConditionLogics) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetAdjunctWordLogic() *string {
	return s.AdjunctWordLogic
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetAdjunctWordLogicId() *string {
	return s.AdjunctWordLogicId
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetBizConditionLogicTreeJson() *string {
	return s.BizConditionLogicTreeJson
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetLogicSourceIds() []*int64 {
	return s.LogicSourceIds
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetModelName() *string {
	return s.ModelName
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetModelProjectId() *int64 {
	return s.ModelProjectId
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetModelType() *string {
	return s.ModelType
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetParentBizConditionIds() []*int64 {
	return s.ParentBizConditionIds
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetSourcePathAttribute() *string {
	return s.SourcePathAttribute
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetUsedAttributes() []*string {
	return s.UsedAttributes
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) GetUsedFields() []*string {
	return s.UsedFields
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetAdjunctWordLogic(v string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.AdjunctWordLogic = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetAdjunctWordLogicId(v string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.AdjunctWordLogicId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetBizConditionId(v int64) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.BizConditionId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetBizConditionLogicTreeJson(v string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.BizConditionLogicTreeJson = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetId(v int64) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.Id = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetLogicSourceIds(v []*int64) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.LogicSourceIds = v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetModelId(v int64) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.ModelId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetModelName(v string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.ModelName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetModelProjectId(v int64) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.ModelProjectId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetModelType(v string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.ModelType = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetParentBizConditionIds(v []*int64) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.ParentBizConditionIds = v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetPeriodType(v int32) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.PeriodType = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetSourcePathAttribute(v string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.SourcePathAttribute = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetUsedAttributes(v []*string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.UsedAttributes = v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) SetUsedFields(v []*string) *GetBizConditionVersionResponseBodyDataBizConditionLogics {
	s.UsedFields = v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizConditionLogics) Validate() error {
	return dara.Validate(s)
}

type GetBizConditionVersionResponseBodyDataBizEntity struct {
	// The flow instance identity associated after entering the approval flow. This value can be empty if no approval is initiated.
	//
	// example:
	//
	// 901
	ApprovalProcessId *string `json:"ApprovalProcessId,omitempty" xml:"ApprovalProcessId,omitempty"`
	// The approval status, returned when an approval record exists. Valid values: INIT for initial, APPROVING for approving, AGREE for approved, REJECT for rejected, FAILED for failed, and REVOKE for revoked.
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
	// Sample User
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The identifier of the business division to which the entity belongs. This value can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the business entity, used for display in the console. For the English name, see Name.
	//
	// example:
	//
	// 支付事件
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The identifier of the data domain to which the entity belongs. This value is used separately from the business division ID.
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
	// Sample User
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The description of the business meaning or usage instructions for the business entity. This value can be empty if not specified.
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
	// The display name of the last modifier for this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample User
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the business entity. To display the Chinese name, use Cn.
	//
	// example:
	//
	// c21c3ac0aof
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Valid values: SUBMITTED: Submitted. APPROVING: Under approval. PUBLISHED: Online. REJECT: Rejected.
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
	// The display name of the O&M owner for this record. To identify the user, use OpsOwner.
	//
	// example:
	//
	// Sample User
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after a personnel change.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for this record. To identify the user, use Owner.
	//
	// example:
	//
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// Valid values: 0: Draft. 1: Submitting. 2: Submitted. 100: Developing. 200: Publishing. 201: Published. For the online status, see OnlineStatus.
	//
	// example:
	//
	// 201
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// For business objects, valid values are NORMAL: Normal, ENUM: Enumeration, VIRTUAL: Virtual, and HIERARCHY: Hierarchy. For business activities, valid values are BIZ_EVENT: Event, BIZ_SNAPSHOT: Snapshot, and BIZ_PROCESS: Process.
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
	// Valid values: BIZ_OBJECT: Business object. BIZ_PROCESS: Business activity. For specific subtypes, see SubdividedType.
	//
	// example:
	//
	// BIZ_PROCESS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetBizConditionVersionResponseBodyDataBizEntity) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionResponseBodyDataBizEntity) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetApprovalProcessId() *string {
	return s.ApprovalProcessId
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetCn() *string {
	return s.Cn
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetDes() *string {
	return s.Des
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetName() *string {
	return s.Name
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetOnlineStatus() *string {
	return s.OnlineStatus
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetOwner() *string {
	return s.Owner
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetStatus() *int32 {
	return s.Status
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetSubdividedType() *string {
	return s.SubdividedType
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) GetType() *string {
	return s.Type
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetApprovalProcessId(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.ApprovalProcessId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetApprovalStatus(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.ApprovalStatus = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetBizOwner(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.BizOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetBizOwnerName(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.BizOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetBizUnitId(v int64) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.BizUnitId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetCn(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.Cn = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetDataDomainId(v int64) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.DataDomainId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetDataOwner(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.DataOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetDataOwnerName(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.DataOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetDes(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.Des = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetGmtCreate(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.GmtCreate = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetGmtModified(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.GmtModified = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetId(v int64) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.Id = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetLastModifier(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.LastModifier = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetLastModifierName(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.LastModifierName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetName(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.Name = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetOnlineStatus(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.OnlineStatus = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetOpsOwner(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.OpsOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetOpsOwnerName(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.OpsOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetOwner(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.Owner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetOwnerName(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.OwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetStatus(v int32) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.Status = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetSubdividedType(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.SubdividedType = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetTenantId(v int64) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.TenantId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) SetType(v string) *GetBizConditionVersionResponseBodyDataBizEntity {
	s.Type = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataBizEntity) Validate() error {
	return dara.Validate(s)
}

type GetBizConditionVersionResponseBodyDataDataDomain struct {
	// The English abbreviation configured for the data domain. This abbreviation can be used to identify the data domain part in a name.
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
	// Sample User
	BizOwnerName *string `json:"BizOwnerName,omitempty" xml:"BizOwnerName,omitempty"`
	// The identifier of the business division to which the entity belongs. This value can be used to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name used to display the data domain in the user interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// 交易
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
	// Sample User
	DataOwnerName *string `json:"DataOwnerName,omitempty" xml:"DataOwnerName,omitempty"`
	// The business meaning or usage instructions of the data domain. This field can be empty if not specified.
	//
	// example:
	//
	// Transaction description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The Chinese path that includes the parent data domains.
	//
	// example:
	//
	// 交易/支付
	FullCn *string `json:"FullCn,omitempty" xml:"FullCn,omitempty"`
	// The English path that includes the parent data domains.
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
	// The display name of the last modifier for this record. Use LastModifier to identify the user.
	//
	// example:
	//
	// Sample User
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
	// The display name of the O&M owner for this record. To identify the user, use OpsOwner.
	//
	// example:
	//
	// Sample User
	OpsOwnerName *string `json:"OpsOwnerName,omitempty" xml:"OpsOwnerName,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after a personnel change.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The display name of the owner for this record. To identify the user, use Owner.
	//
	// example:
	//
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// Points to the direct parent when building the data domain hierarchy. The top level may not have a parent.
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

func (s GetBizConditionVersionResponseBodyDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionResponseBodyDataDataDomain) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetName() *string {
	return s.Name
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetAbbreviation(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetBizOwner(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetBizOwnerName(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetBizUnitId(v int64) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetCn(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.Cn = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetDataOwner(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetDataOwnerName(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetDes(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.Des = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetFullCn(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetFullName(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.FullName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetGmtCreate(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetGmtModified(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetId(v int64) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.Id = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetLastModifier(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetLastModifierName(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetName(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.Name = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetOpsOwner(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetOpsOwnerName(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetOwner(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.Owner = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetOwnerName(v string) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetParentDataDomainId(v int64) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) SetTenantId(v int64) *GetBizConditionVersionResponseBodyDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataDataDomain) Validate() error {
	return dara.Validate(s)
}

type GetBizConditionVersionResponseBodyDataVersionDTO struct {
	// The change description provided when this version was submitted.
	//
	// example:
	//
	// Supplement payment definition
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// Indicates whether this version has a publication record. You must still specify the version number to view the version content.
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
	// The ID of the version record. Use ModelId and Version when querying the version details.
	//
	// example:
	//
	// 902
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The modeling object ID corresponding to the current version. Pass this value as Id when querying the version details.
	//
	// example:
	//
	// 223535
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The value is BIZ_CONDITION, which indicates that the version is subject to business constraints.
	//
	// example:
	//
	// BIZ_CONDITION
	OneDataType *string `json:"OneDataType,omitempty" xml:"OneDataType,omitempty"`
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The identifier of the user who generated the version.
	//
	// example:
	//
	// 10001
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The display name of the user who generated the version.
	//
	// example:
	//
	// Sample User
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
	// If this version is selected, pass the field value as a string to the ModelVersion parameter of the corresponding version details API.
	//
	// example:
	//
	// 1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetBizConditionVersionResponseBodyDataVersionDTO) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionResponseBodyDataVersionDTO) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetComment() *string {
	return s.Comment
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetExistPublished() *bool {
	return s.ExistPublished
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetOneDataType() *string {
	return s.OneDataType
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetUserId() *string {
	return s.UserId
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetUserName() *string {
	return s.UserName
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) GetVersion() *string {
	return s.Version
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetComment(v string) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.Comment = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetExistPublished(v bool) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.ExistPublished = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetGmtCreate(v string) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.GmtCreate = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetGmtModified(v string) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.GmtModified = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetId(v int64) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.Id = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetModelId(v int64) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.ModelId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetOneDataType(v string) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.OneDataType = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetTenantId(v int64) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.TenantId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetUserId(v string) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.UserId = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetUserName(v string) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.UserName = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) SetVersion(v string) *GetBizConditionVersionResponseBodyDataVersionDTO {
	s.Version = &v
	return s
}

func (s *GetBizConditionVersionResponseBodyDataVersionDTO) Validate() error {
	return dara.Validate(s)
}
