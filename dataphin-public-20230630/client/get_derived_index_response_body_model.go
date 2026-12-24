// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetDerivedIndexResponseBody
	GetCode() *string
	SetData(v *GetDerivedIndexResponseBodyData) *GetDerivedIndexResponseBody
	GetData() *GetDerivedIndexResponseBodyData
	SetHttpStatusCode(v int32) *GetDerivedIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetDerivedIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetDerivedIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetDerivedIndexResponseBody
	GetSuccess() *bool
}

type GetDerivedIndexResponseBody struct {
	// The error code. A value of OK indicates that the request is normal.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The details of the derived metric queried in this request. The content is determined by both Env and QueryDraft.
	Data *GetDerivedIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetDerivedIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBody) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetDerivedIndexResponseBody) GetData() *GetDerivedIndexResponseBodyData {
	return s.Data
}

func (s *GetDerivedIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetDerivedIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetDerivedIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDerivedIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetDerivedIndexResponseBody) SetCode(v string) *GetDerivedIndexResponseBody {
	s.Code = &v
	return s
}

func (s *GetDerivedIndexResponseBody) SetData(v *GetDerivedIndexResponseBodyData) *GetDerivedIndexResponseBody {
	s.Data = v
	return s
}

func (s *GetDerivedIndexResponseBody) SetHttpStatusCode(v int32) *GetDerivedIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetDerivedIndexResponseBody) SetMessage(v string) *GetDerivedIndexResponseBody {
	s.Message = &v
	return s
}

func (s *GetDerivedIndexResponseBody) SetRequestId(v string) *GetDerivedIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDerivedIndexResponseBody) SetSuccess(v bool) *GetDerivedIndexResponseBody {
	s.Success = &v
	return s
}

func (s *GetDerivedIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDerivedIndexResponseBodyData struct {
	// The user ID of the business owner who is responsible for the business definition.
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
	// The catalog information of the metric. When filtering by catalog, convert Id to a string and populate the DerivedIndexFilterCriteria.IndexCatalog array.
	CatalogDTOS []*GetDerivedIndexResponseBodyDataCatalogDTOS `json:"CatalogDTOS,omitempty" xml:"CatalogDTOS,omitempty" type:"Repeated"`
	// The Chinese name of the derived metric displayed in the console. For the English name, refer to Name.
	//
	// example:
	//
	// 近一天支付笔数
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The metric code saved in the business model. This is different from the outer request status code in the response.
	//
	// example:
	//
	// DPBHKCL04C
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The calculation method. Valid values: 1: automatic encoding, 2: expert encoding, 3: external table registration, 4: dedicated for derived metrics. The registration type may be returned when you query history records.
	//
	// example:
	//
	// 1
	ComputeType *int32 `json:"ComputeType,omitempty" xml:"ComputeType,omitempty"`
	// Indicates whether the metric is materialized as a field. A value of true indicates that the metric is materialized. To check whether a corresponding version exists in the production environment, refer to HasProd.
	//
	// example:
	//
	// true
	ConstructionFlag *bool `json:"ConstructionFlag,omitempty" xml:"ConstructionFlag,omitempty"`
	// The information about the data domain to which the metric belongs, including the ID and name of the current level and the ID of the parent data domain. You can use this information to locate the business ownership.
	DataDomain *GetDerivedIndexResponseBodyDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The ID of the data domain to which the object belongs. This ID is used separately from the business unit ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// The user ID of the data owner who is responsible for data management.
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
	// The data type of the calculation result, such as BIGINT, DOUBLE, or STRING. The specific data type is determined by the metric definition and the computing engine.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The business meaning or usage instructions of the derived metric. This field can be empty if not specified.
	//
	// example:
	//
	// Description of the number of payments in the last day
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The list of dimension IDs included in the statistical granularity. If a dimension appears multiple times, it must be distinguished by its role in the path.
	DimIds []*int64 `json:"DimIds,omitempty" xml:"DimIds,omitempty" type:"Repeated"`
	// The scheduling frequency. Valid values: 1: Monthly. 2: Weekly. 3: Daily. 4: Hourly. 5: Minutely. The frequency and statistical period are configured separately.
	//
	// example:
	//
	// 3
	DispatchFrequency *int32 `json:"DispatchFrequency,omitempty" xml:"DispatchFrequency,omitempty"`
	// The identifier of the associated development task when expert coding is used.
	//
	// example:
	//
	// 910
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The name of the development task associated with the metric when expert coding is used.
	//
	// example:
	//
	// payment_daily
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The name of the owner of the associated development task when expert coding is used.
	//
	// example:
	//
	// Sample User
	FileOwnerName *string `json:"FileOwnerName,omitempty" xml:"FileOwnerName,omitempty"`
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
	// The business granularity represented by each aggregated result.
	//
	// example:
	//
	// Buyer
	GranularityCn *string `json:"GranularityCn,omitempty" xml:"GranularityCn,omitempty"`
	// The dimensions by which the metric is aggregated. When filtering by granularity, convert this value to a string and pass it to the DerivedIndexFilterCriteria.GranularityId array.
	//
	// example:
	//
	// 223551
	GranularityId *int64 `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// Indicates whether a corresponding record exists in the production environment. A value of true does not mean that the latest modification has been published.
	//
	// example:
	//
	// true
	HasProd *bool `json:"HasProd,omitempty" xml:"HasProd,omitempty"`
	// The object ID used to query the details of the derived metric. Pass this value to the Id parameter of GetDerivedIndex.
	//
	// example:
	//
	// 223556
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The user ID of the user who last modified this record.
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
	// The data retention period in days.
	//
	// example:
	//
	// 365
	LifeCycle *int32 `json:"LifeCycle,omitempty" xml:"LifeCycle,omitempty"`
	// The calculation definition of the metric. During automatic coding, it is interpreted in combination with the parent atomic metric, business filter, granularity, and statistical period.
	//
	// example:
	//
	// SELECT COUNT(rpc_amount) FROM fct_c21c3ac0af
	Logic *string `json:"Logic,omitempty" xml:"Logic,omitempty"`
	// Indicates whether a calculation expression is configured. For automatically coded metrics, the statistical scope can be viewed in combination with the parent atomic metric and path.
	//
	// example:
	//
	// false
	LogicSwitch *bool `json:"LogicSwitch,omitempty" xml:"LogicSwitch,omitempty"`
	// The English name of the derived metric. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0ad
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The naming method. Valid values:
	//
	// - 0: generated based on naming conventions
	//
	// - 1: custom name
	//
	// example:
	//
	// 0
	NamingMethod *int32 `json:"NamingMethod,omitempty" xml:"NamingMethod,omitempty"`
	// Indicates whether the current changes require publishing. A value of true indicates that publishing is required. For dual-environment projects, production publishing must be completed separately after a successful submission.
	//
	// example:
	//
	// true
	NeedPublish *bool `json:"NeedPublish,omitempty" xml:"NeedPublish,omitempty"`
	// The user ID of the O&M owner who is responsible for daily operations and maintenance.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample User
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
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The parent atomic metric and its associated business filters and dimension paths. If multiple parent items exist, also check ParentAtomicIndexes.
	ParentAtomicIndex *GetDerivedIndexResponseBodyDataParentAtomicIndex `json:"ParentAtomicIndex,omitempty" xml:"ParentAtomicIndex,omitempty" type:"Struct"`
	// Multiple parent atomic metrics and their respective associated business filters and dimension paths. Read them separately by parent item to avoid mixing filters from different sources.
	ParentAtomicIndexes []*GetDerivedIndexResponseBodyDataParentAtomicIndexes `json:"ParentAtomicIndexes,omitempty" xml:"ParentAtomicIndexes,omitempty" type:"Repeated"`
	// The logical partitions and their physical column mapping information. You can use this to verify the partition format and the existence of the corresponding columns.
	Partitions []*GetDerivedIndexResponseBodyDataPartitions `json:"Partitions,omitempty" xml:"Partitions,omitempty" type:"Repeated"`
	// The configured statistical paths and dimension roles used to view how metrics are associated with statistical granularities. Call GetDerivedIndexOptions to obtain available paths before creation.
	PathList []*GetDerivedIndexResponseBodyDataPathList `json:"PathList,omitempty" xml:"PathList,omitempty" type:"Repeated"`
	// Valid values:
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
	// This field may be returned for externally registered metrics. The name of the physical table in the catalog. For the specific table identifier, see PhysicalTableGuid.
	//
	// example:
	//
	// dws_all
	PhysicalCatalogTableName *string `json:"PhysicalCatalogTableName,omitempty" xml:"PhysicalCatalogTableName,omitempty"`
	// This field may be returned for externally registered metrics. The data type of the corresponding physical column, which can be used to verify the metric result mapping.
	//
	// example:
	//
	// BIGINT
	PhysicalColumnDataType *string `json:"PhysicalColumnDataType,omitempty" xml:"PhysicalColumnDataType,omitempty"`
	// This field may be returned for externally registered metrics. The metadata description of the corresponding physical column.
	//
	// example:
	//
	// Payment amount in the last day
	PhysicalColumnDesc *string `json:"PhysicalColumnDesc,omitempty" xml:"PhysicalColumnDesc,omitempty"`
	// This field may be returned for externally registered metrics. Indicates whether the mapped column exists in the corresponding physical table.
	//
	// example:
	//
	// true
	PhysicalColumnExist *bool `json:"PhysicalColumnExist,omitempty" xml:"PhysicalColumnExist,omitempty"`
	// This field may be returned for externally registered metrics. The name of the column in the physical table that corresponds to the metric result.
	//
	// example:
	//
	// pay_amount_1d
	PhysicalColumnName *string `json:"PhysicalColumnName,omitempty" xml:"PhysicalColumnName,omitempty"`
	// This field may be returned for externally registered metrics. The metadata description of the associated physical table.
	//
	// example:
	//
	// Payment summary
	PhysicalTableDesc *string `json:"PhysicalTableDesc,omitempty" xml:"PhysicalTableDesc,omitempty"`
	// This field may be returned for externally registered metrics. Indicates whether the associated physical table exists. This does not indicate whether the table contains data.
	//
	// example:
	//
	// true
	PhysicalTableExist *bool `json:"PhysicalTableExist,omitempty" xml:"PhysicalTableExist,omitempty"`
	// This field may be returned for externally registered metrics. Used to identify the associated physical table in the metadata. The actual format depends on the computing engine.
	//
	// example:
	//
	// odps_project_dev.dws_all
	PhysicalTableGuid *string `json:"PhysicalTableGuid,omitempty" xml:"PhysicalTableGuid,omitempty"`
	// This field may be returned for externally registered metrics. The data retention period in days for the corresponding physical table.
	//
	// example:
	//
	// 365
	PhysicalTableLifeCycle *int32 `json:"PhysicalTableLifeCycle,omitempty" xml:"PhysicalTableLifeCycle,omitempty"`
	// This field may be returned for externally registered metrics. The name of the physical table to which the metric result is written or mapped.
	//
	// example:
	//
	// dws_all
	PhysicalTableName *string `json:"PhysicalTableName,omitempty" xml:"PhysicalTableName,omitempty"`
	// This field may be returned for externally registered metrics. The identifier of the scheduling node that produces the physical table. This field can be empty if no associated node exists.
	//
	// example:
	//
	// 911
	PhysicalTableNodeId *string `json:"PhysicalTableNodeId,omitempty" xml:"PhysicalTableNodeId,omitempty"`
	// This field may be returned for externally registered metrics. The display name of the current owner of the corresponding physical table.
	//
	// example:
	//
	// Sample User
	PhysicalTableOwnerName *string `json:"PhysicalTableOwnerName,omitempty" xml:"PhysicalTableOwnerName,omitempty"`
	// This field may be returned for externally registered metrics. Indicates the update cycle of the associated physical table.
	//
	// example:
	//
	// DAY
	PhysicalTableUpdateFrequency *string `json:"PhysicalTableUpdateFrequency,omitempty" xml:"PhysicalTableUpdateFrequency,omitempty"`
	// The project to which the derived metric belongs. When querying details, use the Id here as the ProjectId and ensure the query environment remains consistent.
	Project *GetDerivedIndexResponseBodyDataProject `json:"Project,omitempty" xml:"Project,omitempty" type:"Struct"`
	// The servitization status. Valid values: 0: Not servitized. 1: Servitization successful. 2: Servitization failed. This status is independent of the development submission status.
	//
	// example:
	//
	// 0
	ServitizationStatus *int32 `json:"ServitizationStatus,omitempty" xml:"ServitizationStatus,omitempty"`
	// The mapping of source metrics referenced for calculation. Read the associated string value by key. This field may be empty if no mapping is recorded.
	//
	// example:
	//
	// {}
	SourceMetrics map[string]interface{} `json:"SourceMetrics,omitempty" xml:"SourceMetrics,omitempty"`
	// The statistical period used by the metric, including the period identifier, window boundaries, and period type.
	StatPeriod *GetDerivedIndexResponseBodyDataStatPeriod `json:"StatPeriod,omitempty" xml:"StatPeriod,omitempty" type:"Struct"`
	// Valid values:
	//
	// - 0: Draft.
	//
	// - 1: Submitting.
	//
	// - 2: Submitted.
	//
	// - 100: In development.
	//
	// After submission in the development environment, the path must still be separately published to the production environment.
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
	// The identifier of the measurement unit configured for the metric. This value may be empty if no measurement unit is configured.
	//
	// example:
	//
	// 8010
	UnitId *int64 `json:"UnitId,omitempty" xml:"UnitId,omitempty"`
	// The display unit used for the result value. This value may be empty if no display unit is configured.
	//
	// example:
	//
	// CNY
	UnitName *string `json:"UnitName,omitempty" xml:"UnitName,omitempty"`
	// The identifier of the aggregate table for the business unit to which the metric belongs. You can verify it against the table IDs in the aggregate table list of the same business unit.
	//
	// example:
	//
	// 223553
	UnitSummaryId *int64 `json:"UnitSummaryId,omitempty" xml:"UnitSummaryId,omitempty"`
	// The name of the aggregate logical table for the business unit where the metric resides. You can use it to identify the associated aggregate table.
	//
	// example:
	//
	// dws_c21c3ac0aon
	UnitSummaryName *string `json:"UnitSummaryName,omitempty" xml:"UnitSummaryName,omitempty"`
	// The current modeling creation process uses 0 by default. For specific units, refer to UnitId and UnitName.
	//
	// example:
	//
	// 0
	UnitType *int64 `json:"UnitType,omitempty" xml:"UnitType,omitempty"`
}

func (s GetDerivedIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexResponseBodyData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexResponseBodyData) GetCatalogDTOS() []*GetDerivedIndexResponseBodyDataCatalogDTOS {
	return s.CatalogDTOS
}

func (s *GetDerivedIndexResponseBodyData) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *GetDerivedIndexResponseBodyData) GetComputeType() *int32 {
	return s.ComputeType
}

func (s *GetDerivedIndexResponseBodyData) GetConstructionFlag() *bool {
	return s.ConstructionFlag
}

func (s *GetDerivedIndexResponseBodyData) GetDataDomain() *GetDerivedIndexResponseBodyDataDataDomain {
	return s.DataDomain
}

func (s *GetDerivedIndexResponseBodyData) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetDerivedIndexResponseBodyData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexResponseBodyData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexResponseBodyData) GetDataType() *string {
	return s.DataType
}

func (s *GetDerivedIndexResponseBodyData) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexResponseBodyData) GetDimIds() []*int64 {
	return s.DimIds
}

func (s *GetDerivedIndexResponseBodyData) GetDispatchFrequency() *int32 {
	return s.DispatchFrequency
}

func (s *GetDerivedIndexResponseBodyData) GetFileId() *string {
	return s.FileId
}

func (s *GetDerivedIndexResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetDerivedIndexResponseBodyData) GetFileOwnerName() *string {
	return s.FileOwnerName
}

func (s *GetDerivedIndexResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexResponseBodyData) GetGranularityCn() *string {
	return s.GranularityCn
}

func (s *GetDerivedIndexResponseBodyData) GetGranularityId() *int64 {
	return s.GranularityId
}

func (s *GetDerivedIndexResponseBodyData) GetHasProd() *bool {
	return s.HasProd
}

func (s *GetDerivedIndexResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexResponseBodyData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexResponseBodyData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexResponseBodyData) GetLifeCycle() *int32 {
	return s.LifeCycle
}

func (s *GetDerivedIndexResponseBodyData) GetLogic() *string {
	return s.Logic
}

func (s *GetDerivedIndexResponseBodyData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetDerivedIndexResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexResponseBodyData) GetNamingMethod() *int32 {
	return s.NamingMethod
}

func (s *GetDerivedIndexResponseBodyData) GetNeedPublish() *bool {
	return s.NeedPublish
}

func (s *GetDerivedIndexResponseBodyData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexResponseBodyData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexResponseBodyData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexResponseBodyData) GetParentAtomicIndex() *GetDerivedIndexResponseBodyDataParentAtomicIndex {
	return s.ParentAtomicIndex
}

func (s *GetDerivedIndexResponseBodyData) GetParentAtomicIndexes() []*GetDerivedIndexResponseBodyDataParentAtomicIndexes {
	return s.ParentAtomicIndexes
}

func (s *GetDerivedIndexResponseBodyData) GetPartitions() []*GetDerivedIndexResponseBodyDataPartitions {
	return s.Partitions
}

func (s *GetDerivedIndexResponseBodyData) GetPathList() []*GetDerivedIndexResponseBodyDataPathList {
	return s.PathList
}

func (s *GetDerivedIndexResponseBodyData) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalCatalogTableName() *string {
	return s.PhysicalCatalogTableName
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalColumnDataType() *string {
	return s.PhysicalColumnDataType
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalColumnDesc() *string {
	return s.PhysicalColumnDesc
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalColumnExist() *bool {
	return s.PhysicalColumnExist
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalColumnName() *string {
	return s.PhysicalColumnName
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableDesc() *string {
	return s.PhysicalTableDesc
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableExist() *bool {
	return s.PhysicalTableExist
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableGuid() *string {
	return s.PhysicalTableGuid
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableLifeCycle() *int32 {
	return s.PhysicalTableLifeCycle
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableName() *string {
	return s.PhysicalTableName
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableNodeId() *string {
	return s.PhysicalTableNodeId
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableOwnerName() *string {
	return s.PhysicalTableOwnerName
}

func (s *GetDerivedIndexResponseBodyData) GetPhysicalTableUpdateFrequency() *string {
	return s.PhysicalTableUpdateFrequency
}

func (s *GetDerivedIndexResponseBodyData) GetProject() *GetDerivedIndexResponseBodyDataProject {
	return s.Project
}

func (s *GetDerivedIndexResponseBodyData) GetServitizationStatus() *int32 {
	return s.ServitizationStatus
}

func (s *GetDerivedIndexResponseBodyData) GetSourceMetrics() map[string]interface{} {
	return s.SourceMetrics
}

func (s *GetDerivedIndexResponseBodyData) GetStatPeriod() *GetDerivedIndexResponseBodyDataStatPeriod {
	return s.StatPeriod
}

func (s *GetDerivedIndexResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *GetDerivedIndexResponseBodyData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexResponseBodyData) GetUnitId() *int64 {
	return s.UnitId
}

func (s *GetDerivedIndexResponseBodyData) GetUnitName() *string {
	return s.UnitName
}

func (s *GetDerivedIndexResponseBodyData) GetUnitSummaryId() *int64 {
	return s.UnitSummaryId
}

func (s *GetDerivedIndexResponseBodyData) GetUnitSummaryName() *string {
	return s.UnitSummaryName
}

func (s *GetDerivedIndexResponseBodyData) GetUnitType() *int64 {
	return s.UnitType
}

func (s *GetDerivedIndexResponseBodyData) SetBizOwner(v string) *GetDerivedIndexResponseBodyData {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetBizOwnerName(v string) *GetDerivedIndexResponseBodyData {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetCatalogDTOS(v []*GetDerivedIndexResponseBodyDataCatalogDTOS) *GetDerivedIndexResponseBodyData {
	s.CatalogDTOS = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetCn(v string) *GetDerivedIndexResponseBodyData {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetCode(v string) *GetDerivedIndexResponseBodyData {
	s.Code = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetComputeType(v int32) *GetDerivedIndexResponseBodyData {
	s.ComputeType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetConstructionFlag(v bool) *GetDerivedIndexResponseBodyData {
	s.ConstructionFlag = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDataDomain(v *GetDerivedIndexResponseBodyDataDataDomain) *GetDerivedIndexResponseBodyData {
	s.DataDomain = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDataDomainId(v int64) *GetDerivedIndexResponseBodyData {
	s.DataDomainId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDataOwner(v string) *GetDerivedIndexResponseBodyData {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDataOwnerName(v string) *GetDerivedIndexResponseBodyData {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDataType(v string) *GetDerivedIndexResponseBodyData {
	s.DataType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDes(v string) *GetDerivedIndexResponseBodyData {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDimIds(v []*int64) *GetDerivedIndexResponseBodyData {
	s.DimIds = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetDispatchFrequency(v int32) *GetDerivedIndexResponseBodyData {
	s.DispatchFrequency = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetFileId(v string) *GetDerivedIndexResponseBodyData {
	s.FileId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetFileName(v string) *GetDerivedIndexResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetFileOwnerName(v string) *GetDerivedIndexResponseBodyData {
	s.FileOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetGmtCreate(v string) *GetDerivedIndexResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetGmtModified(v string) *GetDerivedIndexResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetGranularityCn(v string) *GetDerivedIndexResponseBodyData {
	s.GranularityCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetGranularityId(v int64) *GetDerivedIndexResponseBodyData {
	s.GranularityId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetHasProd(v bool) *GetDerivedIndexResponseBodyData {
	s.HasProd = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetId(v int64) *GetDerivedIndexResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetLastModifier(v string) *GetDerivedIndexResponseBodyData {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetLastModifierName(v string) *GetDerivedIndexResponseBodyData {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetLifeCycle(v int32) *GetDerivedIndexResponseBodyData {
	s.LifeCycle = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetLogic(v string) *GetDerivedIndexResponseBodyData {
	s.Logic = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetLogicSwitch(v bool) *GetDerivedIndexResponseBodyData {
	s.LogicSwitch = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetName(v string) *GetDerivedIndexResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetNamingMethod(v int32) *GetDerivedIndexResponseBodyData {
	s.NamingMethod = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetNeedPublish(v bool) *GetDerivedIndexResponseBodyData {
	s.NeedPublish = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetOpsOwner(v string) *GetDerivedIndexResponseBodyData {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetOpsOwnerName(v string) *GetDerivedIndexResponseBodyData {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetOwner(v string) *GetDerivedIndexResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetOwnerName(v string) *GetDerivedIndexResponseBodyData {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetParentAtomicIndex(v *GetDerivedIndexResponseBodyDataParentAtomicIndex) *GetDerivedIndexResponseBodyData {
	s.ParentAtomicIndex = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetParentAtomicIndexes(v []*GetDerivedIndexResponseBodyDataParentAtomicIndexes) *GetDerivedIndexResponseBodyData {
	s.ParentAtomicIndexes = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPartitions(v []*GetDerivedIndexResponseBodyDataPartitions) *GetDerivedIndexResponseBodyData {
	s.Partitions = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPathList(v []*GetDerivedIndexResponseBodyDataPathList) *GetDerivedIndexResponseBodyData {
	s.PathList = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPeriodType(v int32) *GetDerivedIndexResponseBodyData {
	s.PeriodType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalCatalogTableName(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalCatalogTableName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalColumnDataType(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalColumnDataType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalColumnDesc(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalColumnDesc = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalColumnExist(v bool) *GetDerivedIndexResponseBodyData {
	s.PhysicalColumnExist = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalColumnName(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalColumnName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableDesc(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableDesc = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableExist(v bool) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableExist = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableGuid(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableGuid = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableLifeCycle(v int32) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableLifeCycle = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableName(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableNodeId(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableNodeId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableOwnerName(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetPhysicalTableUpdateFrequency(v string) *GetDerivedIndexResponseBodyData {
	s.PhysicalTableUpdateFrequency = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetProject(v *GetDerivedIndexResponseBodyDataProject) *GetDerivedIndexResponseBodyData {
	s.Project = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetServitizationStatus(v int32) *GetDerivedIndexResponseBodyData {
	s.ServitizationStatus = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetSourceMetrics(v map[string]interface{}) *GetDerivedIndexResponseBodyData {
	s.SourceMetrics = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetStatPeriod(v *GetDerivedIndexResponseBodyDataStatPeriod) *GetDerivedIndexResponseBodyData {
	s.StatPeriod = v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetStatus(v int32) *GetDerivedIndexResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetTenantId(v int64) *GetDerivedIndexResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetUnitId(v int64) *GetDerivedIndexResponseBodyData {
	s.UnitId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetUnitName(v string) *GetDerivedIndexResponseBodyData {
	s.UnitName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetUnitSummaryId(v int64) *GetDerivedIndexResponseBodyData {
	s.UnitSummaryId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetUnitSummaryName(v string) *GetDerivedIndexResponseBodyData {
	s.UnitSummaryName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) SetUnitType(v int64) *GetDerivedIndexResponseBodyData {
	s.UnitType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyData) Validate() error {
	if s.CatalogDTOS != nil {
		for _, item := range s.CatalogDTOS {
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
	if s.ParentAtomicIndex != nil {
		if err := s.ParentAtomicIndex.Validate(); err != nil {
			return err
		}
	}
	if s.ParentAtomicIndexes != nil {
		for _, item := range s.ParentAtomicIndexes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Partitions != nil {
		for _, item := range s.Partitions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PathList != nil {
		for _, item := range s.PathList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Project != nil {
		if err := s.Project.Validate(); err != nil {
			return err
		}
	}
	if s.StatPeriod != nil {
		if err := s.StatPeriod.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDerivedIndexResponseBodyDataCatalogDTOS struct {
	// The user ID of the business owner who is responsible for the business definition.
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
	// The ID of the business unit to which the record belongs. You can use this ID to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the metric catalog displayed in the console. For the English name, refer to Name.
	//
	// example:
	//
	// 支付
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user ID of the data owner who is responsible for data management.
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
	// The business meaning or usage instructions of the metric catalog. This field can be empty if not specified.
	//
	// example:
	//
	// Payment instructions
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
	// The unique identifier of the metric catalog within its scope.
	//
	// example:
	//
	// 620
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The user ID of the user who last modified this record.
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
	// The English name of the metric catalog. To display the Chinese name, read Cn.
	//
	// example:
	//
	// payment
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the O&M owner who is responsible for daily operations and maintenance.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample User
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
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDerivedIndexResponseBodyDataCatalogDTOS) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataCatalogDTOS) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetBizOwner(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetBizOwnerName(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetBizUnitId(v int64) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.BizUnitId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetCn(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetDataOwner(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetDataOwnerName(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetDes(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetGmtCreate(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetGmtModified(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetId(v int64) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetLastModifier(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetLastModifierName(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetName(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetOpsOwner(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetOpsOwnerName(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetOwner(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetOwnerName(v string) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) SetTenantId(v int64) *GetDerivedIndexResponseBodyDataCatalogDTOS {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataCatalogDTOS) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexResponseBodyDataDataDomain struct {
	// The English abbreviation of the data domain configuration. You can use this abbreviation to identify the data domain part in the naming.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The user ID of the business owner who is responsible for the business definition.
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
	// The ID of the business unit to which the record belongs. You can use this ID to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the data domain displayed in the console. For the English name, see Name.
	//
	// example:
	//
	// Transaction
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user ID of the data owner who is responsible for data management.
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
	// The Chinese path that includes the parent data domain names.
	//
	// example:
	//
	// Transaction/Payment
	FullCn *string `json:"FullCn,omitempty" xml:"FullCn,omitempty"`
	// The English path that includes the parent data domain names.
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
	// The user ID of the user who last modified this record.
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
	// The English name of the data domain. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the O&M owner who is responsible for daily operations and maintenance.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample User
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
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The ID of the direct parent data domain when building the data domain hierarchy. Top-level data domains may not have a parent.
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

func (s GetDerivedIndexResponseBodyDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataDataDomain) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetAbbreviation(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetBizOwner(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetBizOwnerName(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetBizUnitId(v int64) *GetDerivedIndexResponseBodyDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetCn(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetDataOwner(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetDataOwnerName(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetDes(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetFullCn(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetFullName(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.FullName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetGmtCreate(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetGmtModified(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetId(v int64) *GetDerivedIndexResponseBodyDataDataDomain {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetLastModifier(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetLastModifierName(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetName(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetOpsOwner(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetOpsOwnerName(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetOwner(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetOwnerName(v string) *GetDerivedIndexResponseBodyDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetParentDataDomainId(v int64) *GetDerivedIndexResponseBodyDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) SetTenantId(v int64) *GetDerivedIndexResponseBodyDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataDataDomain) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexResponseBodyDataParentAtomicIndex struct {
	// The atomic metric that serves as the calculation basis for the derived metric. You can use this value to query GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// The business filter associated with the current logic. Pass this value as the Id parameter when querying GetBizCondition for filter conditions.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The statistical paths from the current parent metric to each dimension. Roles are required for differentiation only when the same dimension appears multiple times in the granularity.
	DimPaths []*GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths `json:"DimPaths,omitempty" xml:"DimPaths,omitempty" type:"Repeated"`
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndex) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndex) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndex) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndex) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndex) GetDimPaths() []*GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths {
	return s.DimPaths
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndex) SetAtomicIndexId(v int64) *GetDerivedIndexResponseBodyDataParentAtomicIndex {
	s.AtomicIndexId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndex) SetBizConditionId(v int64) *GetDerivedIndexResponseBodyDataParentAtomicIndex {
	s.BizConditionId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndex) SetDimPaths(v []*GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) *GetDerivedIndexResponseBodyDataParentAtomicIndex {
	s.DimPaths = v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndex) Validate() error {
	if s.DimPaths != nil {
		for _, item := range s.DimPaths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths struct {
	// The display name of the destination dimension for the current statistical path.
	//
	// example:
	//
	// 买家维度
	DimCn *string `json:"DimCn,omitempty" xml:"DimCn,omitempty"`
	// The identifier of the dimension table associated with the path. This is used as the ModelId when querying GetDimTable.
	//
	// example:
	//
	// 223396
	DimId *int64 `json:"DimId,omitempty" xml:"DimId,omitempty"`
	// The name of the dimension pointed to by the current statistical path.
	//
	// example:
	//
	// dim_c21c3ac0an
	DimName *string `json:"DimName,omitempty" xml:"DimName,omitempty"`
	// The path from the source table to the destination dimension. When creating, use the actual available paths returned by GetDerivedIndexOptions.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The role used to differentiate multiple references to the same dimension within the same granularity. This must be specified when the same dimension is referenced repeatedly. Leave it empty in other scenarios.
	//
	// example:
	//
	// buyer
	RoleForIndex *string `json:"RoleForIndex,omitempty" xml:"RoleForIndex,omitempty"`
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) GetDimCn() *string {
	return s.DimCn
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) GetDimId() *int64 {
	return s.DimId
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) GetDimName() *string {
	return s.DimName
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) GetPath() *string {
	return s.Path
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) GetRoleForIndex() *string {
	return s.RoleForIndex
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) SetDimCn(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths {
	s.DimCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) SetDimId(v int64) *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths {
	s.DimId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) SetDimName(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths {
	s.DimName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) SetPath(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths {
	s.Path = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) SetRoleForIndex(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths {
	s.RoleForIndex = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexDimPaths) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexResponseBodyDataParentAtomicIndexes struct {
	// The atomic metric that serves as the calculation basis for the derived metric. You can use this value to query GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// The business filter associated with the current logic. Pass this value as the Id parameter when querying GetBizCondition for filter conditions.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The statistical paths from the current parent metric to each dimension. Roles are required for differentiation only when the same dimension appears multiple times in the granularity.
	DimPaths []*GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths `json:"DimPaths,omitempty" xml:"DimPaths,omitempty" type:"Repeated"`
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndexes) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndexes) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexes) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexes) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexes) GetDimPaths() []*GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths {
	return s.DimPaths
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexes) SetAtomicIndexId(v int64) *GetDerivedIndexResponseBodyDataParentAtomicIndexes {
	s.AtomicIndexId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexes) SetBizConditionId(v int64) *GetDerivedIndexResponseBodyDataParentAtomicIndexes {
	s.BizConditionId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexes) SetDimPaths(v []*GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) *GetDerivedIndexResponseBodyDataParentAtomicIndexes {
	s.DimPaths = v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexes) Validate() error {
	if s.DimPaths != nil {
		for _, item := range s.DimPaths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths struct {
	// The display name of the destination dimension for the current statistical path.
	//
	// example:
	//
	// 买家维度
	DimCn *string `json:"DimCn,omitempty" xml:"DimCn,omitempty"`
	// The identifier of the dimension table associated with the path. This is used as the ModelId when querying GetDimTable.
	//
	// example:
	//
	// 223396
	DimId *int64 `json:"DimId,omitempty" xml:"DimId,omitempty"`
	// The name of the dimension pointed to by the current statistical path.
	//
	// example:
	//
	// dim_c21c3ac0an
	DimName *string `json:"DimName,omitempty" xml:"DimName,omitempty"`
	// The path from the source table to the destination dimension. When creating, use the actual available paths returned by GetDerivedIndexOptions.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The role used to differentiate multiple references to the same dimension within the same granularity. This must be specified when the same dimension is referenced repeatedly. Leave it empty in other scenarios.
	//
	// example:
	//
	// buyer
	RoleForIndex *string `json:"RoleForIndex,omitempty" xml:"RoleForIndex,omitempty"`
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) GetDimCn() *string {
	return s.DimCn
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) GetDimId() *int64 {
	return s.DimId
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) GetDimName() *string {
	return s.DimName
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) GetPath() *string {
	return s.Path
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) GetRoleForIndex() *string {
	return s.RoleForIndex
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) SetDimCn(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths {
	s.DimCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) SetDimId(v int64) *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths {
	s.DimId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) SetDimName(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths {
	s.DimName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) SetPath(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths {
	s.Path = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) SetRoleForIndex(v string) *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths {
	s.RoleForIndex = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataParentAtomicIndexesDimPaths) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexResponseBodyDataPartitions struct {
	// The identifier of the partition field in the corresponding materialized field or aggregate table attribute.
	//
	// example:
	//
	// 223398
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The meaning of the logical partition field used for display purposes.
	//
	// example:
	//
	// 业务日期
	PartitionCn *string `json:"PartitionCn,omitempty" xml:"PartitionCn,omitempty"`
	// The data type of the partition column in the corresponding physical table.
	//
	// example:
	//
	// STRING
	PartitionColumnDataType *string `json:"PartitionColumnDataType,omitempty" xml:"PartitionColumnDataType,omitempty"`
	// The description of the partition column recorded in the physical table.
	//
	// example:
	//
	// Statistical date
	PartitionColumnDesc *string `json:"PartitionColumnDesc,omitempty" xml:"PartitionColumnDesc,omitempty"`
	// The column name used when the logical partition is mapped to the physical table.
	//
	// example:
	//
	// ds
	PartitionColumnName *string `json:"PartitionColumnName,omitempty" xml:"PartitionColumnName,omitempty"`
	// The data type of the logical partition field.
	//
	// example:
	//
	// STRING
	PartitionDataType *string `json:"PartitionDataType,omitempty" xml:"PartitionDataType,omitempty"`
	// The format used to generate or parse partition values, such as yyyyMMdd for daily partitions.
	//
	// example:
	//
	// yyyyMMdd
	PartitionFormat *string `json:"PartitionFormat,omitempty" xml:"PartitionFormat,omitempty"`
	// The name that identifies the partition in the logical model.
	//
	// example:
	//
	// ds
	PartitionName *string `json:"PartitionName,omitempty" xml:"PartitionName,omitempty"`
	// The time partition type. This applies only to time partitions. Valid values:
	//
	// - 1: daily partition
	//
	// - 2: hourly partition
	//
	// - 3: minute partition
	//
	// example:
	//
	// 1
	PartitionType *int32 `json:"PartitionType,omitempty" xml:"PartitionType,omitempty"`
	// This field may be returned for externally registered metrics. Indicates whether the mapped column exists in the corresponding physical table.
	//
	// example:
	//
	// true
	PhysicalColumnExist *bool `json:"PhysicalColumnExist,omitempty" xml:"PhysicalColumnExist,omitempty"`
}

func (s GetDerivedIndexResponseBodyDataPartitions) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataPartitions) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionCn() *string {
	return s.PartitionCn
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionColumnDataType() *string {
	return s.PartitionColumnDataType
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionColumnDesc() *string {
	return s.PartitionColumnDesc
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionColumnName() *string {
	return s.PartitionColumnName
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionDataType() *string {
	return s.PartitionDataType
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionFormat() *string {
	return s.PartitionFormat
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionName() *string {
	return s.PartitionName
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *GetDerivedIndexResponseBodyDataPartitions) GetPhysicalColumnExist() *bool {
	return s.PhysicalColumnExist
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetAttributeId(v int64) *GetDerivedIndexResponseBodyDataPartitions {
	s.AttributeId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionCn(v string) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionColumnDataType(v string) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionColumnDataType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionColumnDesc(v string) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionColumnDesc = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionColumnName(v string) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionColumnName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionDataType(v string) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionDataType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionFormat(v string) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionFormat = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionName(v string) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPartitionType(v int32) *GetDerivedIndexResponseBodyDataPartitions {
	s.PartitionType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) SetPhysicalColumnExist(v bool) *GetDerivedIndexResponseBodyDataPartitions {
	s.PhysicalColumnExist = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPartitions) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexResponseBodyDataPathList struct {
	// The identifier of the associated atomic metric, which can be passed to the Id parameter of GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomIndexId *int64 `json:"AtomIndexId,omitempty" xml:"AtomIndexId,omitempty"`
	// The display name of the business object associated with the path.
	//
	// example:
	//
	// Customer
	BizObjectCn *string `json:"BizObjectCn,omitempty" xml:"BizObjectCn,omitempty"`
	// The English name of the business object associated with the path.
	//
	// example:
	//
	// customer
	BizObjectName *string `json:"BizObjectName,omitempty" xml:"BizObjectName,omitempty"`
	// The user ID of the business owner who is responsible for the business definition.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The name used to display the statistical path in the user interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// Payment to customer
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user ID of the data owner who is responsible for data management.
	//
	// example:
	//
	// 10003
	DataOwner *string `json:"DataOwner,omitempty" xml:"DataOwner,omitempty"`
	// The identifier of the derived metric to which the path belongs, which can be used as the Id parameter for GetDerivedIndex.
	//
	// example:
	//
	// 223556
	DerivedIndexId *int64 `json:"DerivedIndexId,omitempty" xml:"DerivedIndexId,omitempty"`
	// Records the business meaning or usage instructions of the statistical path. This field can be empty if not specified.
	//
	// example:
	//
	// Payment to customer description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The identifier of the associated dimension, which can be used to locate the corresponding dimension table.
	//
	// example:
	//
	// 223396
	DimensionId *int64 `json:"DimensionId,omitempty" xml:"DimensionId,omitempty"`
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
	// The unique identifier of the statistical path within its scope.
	//
	// example:
	//
	// 621
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The user ID of the user who last modified this record.
	//
	// example:
	//
	// 10001
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The name of the current statistical path, including the source and the traversed dimensions.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the O&M owner who is responsible for daily operations and maintenance.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The user ID of the current owner. This may differ from the creator after personnel changes.
	//
	// example:
	//
	// 10001
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The name used to display the business role played by the dimension in the path.
	//
	// example:
	//
	// Buyer
	RoleCn *string `json:"RoleCn,omitempty" xml:"RoleCn,omitempty"`
	// Identifies the purpose of the dimension in this relationship, such as buyer or seller.
	//
	// example:
	//
	// buyer
	RoleName *string `json:"RoleName,omitempty" xml:"RoleName,omitempty"`
	// Valid values:
	//
	// - 0: Draft.
	//
	// - 1: Submitting.
	//
	// - 2: Submitted.
	//
	// - 100: In development.
	//
	// After submission in the development environment, the path must still be separately published to the production environment.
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
}

func (s GetDerivedIndexResponseBodyDataPathList) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataPathList) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetAtomIndexId() *int64 {
	return s.AtomIndexId
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetBizObjectCn() *string {
	return s.BizObjectCn
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetBizObjectName() *string {
	return s.BizObjectName
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetDerivedIndexId() *int64 {
	return s.DerivedIndexId
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetRoleCn() *string {
	return s.RoleCn
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetRoleName() *string {
	return s.RoleName
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetStatus() *int32 {
	return s.Status
}

func (s *GetDerivedIndexResponseBodyDataPathList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetAtomIndexId(v int64) *GetDerivedIndexResponseBodyDataPathList {
	s.AtomIndexId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetBizObjectCn(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.BizObjectCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetBizObjectName(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.BizObjectName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetBizOwner(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetCn(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetDataOwner(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetDerivedIndexId(v int64) *GetDerivedIndexResponseBodyDataPathList {
	s.DerivedIndexId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetDes(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetDimensionId(v int64) *GetDerivedIndexResponseBodyDataPathList {
	s.DimensionId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetGmtCreate(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetGmtModified(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetId(v int64) *GetDerivedIndexResponseBodyDataPathList {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetLastModifier(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetName(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetOpsOwner(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetOwner(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetRoleCn(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.RoleCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetRoleName(v string) *GetDerivedIndexResponseBodyDataPathList {
	s.RoleName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetStatus(v int32) *GetDerivedIndexResponseBodyDataPathList {
	s.Status = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) SetTenantId(v int64) *GetDerivedIndexResponseBodyDataPathList {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataPathList) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexResponseBodyDataProject struct {
	// The user ID of the business owner who is responsible for the business definition.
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
	// The Chinese name of the business unit used for display. Use BizUnitId for queries.
	//
	// example:
	//
	// Transaction
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The ID of the business unit to which the record belongs. You can use this ID to limit the scope of list queries.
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
	// The Chinese name of the project used for UI display. For the English name, see Name.
	//
	// example:
	//
	// 开发项目
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user ID of the data owner who is responsible for data management.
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
	// The identifier of the data source used by the project.
	//
	// example:
	//
	// 3010
	DataSourceId *int64 `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The name of the data source associated with the project.
	//
	// example:
	//
	// odps_dev
	DataSourceName *string `json:"DataSourceName,omitempty" xml:"DataSourceName,omitempty"`
	// The business meaning or usage instructions of the project. This field can be empty if left blank.
	//
	// example:
	//
	// Development project description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The environment of the project. A value of DEV indicates a development environment, and a value of PROD indicates a production environment or a basic project.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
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
	// The ID of the project to which the derived metric belongs. Pass this value to ProjectId when calling GetDerivedIndex.
	//
	// example:
	//
	// 7308813864180736
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether the project is a shared computing project. A value of true indicates that the current project uses the shared computing project configuration.
	//
	// example:
	//
	// false
	IsShareComputerProject *bool `json:"IsShareComputerProject,omitempty" xml:"IsShareComputerProject,omitempty"`
	// The user ID of the user who last modified this record.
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
	// The project mode. A value of BASIC indicates a basic project, and a value of DEV_PROD indicates a project with isolated development and production environments.
	//
	// example:
	//
	// DEV_PROD
	ModeEnum *string `json:"ModeEnum,omitempty" xml:"ModeEnum,omitempty"`
	// The English name of the project. To display the Chinese name, use the Cn field.
	//
	// example:
	//
	// odps_project_dev
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The tag used to identify the namespace of the project.
	//
	// example:
	//
	// dev
	NameSpaceTag *string `json:"NameSpaceTag,omitempty" xml:"NameSpaceTag,omitempty"`
	// The user ID of the O&M owner who is responsible for daily operations and maintenance.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample User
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
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDerivedIndexResponseBodyDataProject) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataProject) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataProject) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexResponseBodyDataProject) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexResponseBodyDataProject) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetDerivedIndexResponseBodyDataProject) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDerivedIndexResponseBodyDataProject) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *GetDerivedIndexResponseBodyDataProject) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexResponseBodyDataProject) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexResponseBodyDataProject) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexResponseBodyDataProject) GetDataSourceId() *int64 {
	return s.DataSourceId
}

func (s *GetDerivedIndexResponseBodyDataProject) GetDataSourceName() *string {
	return s.DataSourceName
}

func (s *GetDerivedIndexResponseBodyDataProject) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexResponseBodyDataProject) GetEnv() *string {
	return s.Env
}

func (s *GetDerivedIndexResponseBodyDataProject) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexResponseBodyDataProject) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexResponseBodyDataProject) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexResponseBodyDataProject) GetIsShareComputerProject() *bool {
	return s.IsShareComputerProject
}

func (s *GetDerivedIndexResponseBodyDataProject) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexResponseBodyDataProject) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexResponseBodyDataProject) GetModeEnum() *string {
	return s.ModeEnum
}

func (s *GetDerivedIndexResponseBodyDataProject) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexResponseBodyDataProject) GetNameSpaceTag() *string {
	return s.NameSpaceTag
}

func (s *GetDerivedIndexResponseBodyDataProject) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexResponseBodyDataProject) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexResponseBodyDataProject) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexResponseBodyDataProject) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexResponseBodyDataProject) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexResponseBodyDataProject) SetBizOwner(v string) *GetDerivedIndexResponseBodyDataProject {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetBizOwnerName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetBizUnitCn(v string) *GetDerivedIndexResponseBodyDataProject {
	s.BizUnitCn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetBizUnitId(v int64) *GetDerivedIndexResponseBodyDataProject {
	s.BizUnitId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetBizUnitName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.BizUnitName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetCn(v string) *GetDerivedIndexResponseBodyDataProject {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetDataOwner(v string) *GetDerivedIndexResponseBodyDataProject {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetDataOwnerName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetDataSourceId(v int64) *GetDerivedIndexResponseBodyDataProject {
	s.DataSourceId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetDataSourceName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.DataSourceName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetDes(v string) *GetDerivedIndexResponseBodyDataProject {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetEnv(v string) *GetDerivedIndexResponseBodyDataProject {
	s.Env = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetGmtCreate(v string) *GetDerivedIndexResponseBodyDataProject {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetGmtModified(v string) *GetDerivedIndexResponseBodyDataProject {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetId(v int64) *GetDerivedIndexResponseBodyDataProject {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetIsShareComputerProject(v bool) *GetDerivedIndexResponseBodyDataProject {
	s.IsShareComputerProject = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetLastModifier(v string) *GetDerivedIndexResponseBodyDataProject {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetLastModifierName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetModeEnum(v string) *GetDerivedIndexResponseBodyDataProject {
	s.ModeEnum = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetNameSpaceTag(v string) *GetDerivedIndexResponseBodyDataProject {
	s.NameSpaceTag = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetOpsOwner(v string) *GetDerivedIndexResponseBodyDataProject {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetOpsOwnerName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetOwner(v string) *GetDerivedIndexResponseBodyDataProject {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetOwnerName(v string) *GetDerivedIndexResponseBodyDataProject {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) SetTenantId(v int64) *GetDerivedIndexResponseBodyDataProject {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataProject) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexResponseBodyDataStatPeriod struct {
	// The abbreviation used to identify the statistical window, such as 1d for the last day. Use the period ID for filtering.
	//
	// example:
	//
	// 1d
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The user ID of the business owner who is responsible for the business definition.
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
	// The Chinese name of the statistical period used for UI display. For the English name, see Name.
	//
	// example:
	//
	// 最近1天
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user ID of the data owner who is responsible for data management.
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
	// The business meaning or usage instructions of the statistical period. This field can be empty if left blank.
	//
	// example:
	//
	// Last 1 day description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The end point of the specified time range, in the format of yyyy-MM-dd HH:mm:ss. To use an expression, see PeriodEnd.
	//
	// example:
	//
	// 2026-12-18 23:59:59
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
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
	// The identifier of the statistical period. When filtering by statistical period, convert it to a string and place it in the StatPeriod array.
	//
	// example:
	//
	// 120023
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The user ID of the user who last modified this record.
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
	// Specifies whether a period expression is configured. If the value is true, you can view the calculation expression of the time window by using PeriodStart and PeriodEnd.
	//
	// example:
	//
	// true
	LogicSwitch *bool `json:"LogicSwitch,omitempty" xml:"LogicSwitch,omitempty"`
	// The English name that identifies the statistical period. To display the Chinese name, refer to Cn.
	//
	// example:
	//
	// 1d
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the O&M owner who is responsible for daily operations and maintenance.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The display name of the O&M owner for this record. Use OpsOwner to identify the user.
	//
	// example:
	//
	// Sample User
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
	// Sample User
	OwnerName *string `json:"OwnerName,omitempty" xml:"OwnerName,omitempty"`
	// The end configuration of the statistical window relative to the baseline period. This value is read based on the original period definition.
	//
	// example:
	//
	// \"${bizdate}\"
	PeriodEnd *string `json:"PeriodEnd,omitempty" xml:"PeriodEnd,omitempty"`
	// The start configuration of the statistical window relative to the baseline period. This value is read based on the original period definition.
	//
	// example:
	//
	// \"${bizdate}\"
	PeriodStart *string `json:"PeriodStart,omitempty" xml:"PeriodStart,omitempty"`
	// Valid values:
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
	// The start point of the specified time range, in the format of yyyy-MM-dd HH:mm:ss. To use an expression, see PeriodStart.
	//
	// example:
	//
	// 2026-12-18 00:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDerivedIndexResponseBodyDataStatPeriod) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponseBodyDataStatPeriod) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetEndTime() *string {
	return s.EndTime
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetPeriodEnd() *string {
	return s.PeriodEnd
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetPeriodStart() *string {
	return s.PeriodStart
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetStartTime() *string {
	return s.StartTime
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetAbbreviation(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.Abbreviation = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetBizOwner(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetBizOwnerName(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetCn(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetDataOwner(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetDataOwnerName(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetDes(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetEndTime(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.EndTime = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetGmtCreate(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetGmtModified(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetId(v int64) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetLastModifier(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetLastModifierName(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetLogicSwitch(v bool) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.LogicSwitch = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetName(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetOpsOwner(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetOpsOwnerName(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetOwner(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetOwnerName(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetPeriodEnd(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.PeriodEnd = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetPeriodStart(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.PeriodStart = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetPeriodType(v int32) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.PeriodType = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetStartTime(v string) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.StartTime = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) SetTenantId(v int64) *GetDerivedIndexResponseBodyDataStatPeriod {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexResponseBodyDataStatPeriod) Validate() error {
	return dara.Validate(s)
}
