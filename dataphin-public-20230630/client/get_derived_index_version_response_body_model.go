// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetDerivedIndexVersionResponseBody
	GetCode() *string
	SetData(v *GetDerivedIndexVersionResponseBodyData) *GetDerivedIndexVersionResponseBody
	GetData() *GetDerivedIndexVersionResponseBodyData
	SetHttpStatusCode(v int32) *GetDerivedIndexVersionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetDerivedIndexVersionResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetDerivedIndexVersionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetDerivedIndexVersionResponseBody
	GetSuccess() *bool
}

type GetDerivedIndexVersionResponseBody struct {
	// The error code. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The snapshot and version information of the derived metric for a specified version. For the version number, see VersionDTO.Version.
	Data *GetDerivedIndexVersionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetDerivedIndexVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBody) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetDerivedIndexVersionResponseBody) GetData() *GetDerivedIndexVersionResponseBodyData {
	return s.Data
}

func (s *GetDerivedIndexVersionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetDerivedIndexVersionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetDerivedIndexVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDerivedIndexVersionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetDerivedIndexVersionResponseBody) SetCode(v string) *GetDerivedIndexVersionResponseBody {
	s.Code = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBody) SetData(v *GetDerivedIndexVersionResponseBodyData) *GetDerivedIndexVersionResponseBody {
	s.Data = v
	return s
}

func (s *GetDerivedIndexVersionResponseBody) SetHttpStatusCode(v int32) *GetDerivedIndexVersionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBody) SetMessage(v string) *GetDerivedIndexVersionResponseBody {
	s.Message = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBody) SetRequestId(v string) *GetDerivedIndexVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBody) SetSuccess(v bool) *GetDerivedIndexVersionResponseBody {
	s.Success = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDerivedIndexVersionResponseBodyData struct {
	// The user ID of the business owner responsible for the business definition.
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
	// The catalog information of the metric. When filtering by catalog, convert the Id to a string and populate the DerivedIndexFilterCriteria.IndexCatalog array.
	CatalogDTOS []*GetDerivedIndexVersionResponseBodyDataCatalogDTOS `json:"CatalogDTOS,omitempty" xml:"CatalogDTOS,omitempty" type:"Repeated"`
	// The Chinese name of the derived metric displayed in the console. For the English name, see Name.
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
	// Valid values:
	//
	// - 1: Automatic coding.
	//
	// - 2: Expert coding.
	//
	// - 3: External table registration.
	//
	// - 4: Dedicated for derived metrics.
	//
	// The registration type may be returned when querying history records.
	//
	// example:
	//
	// 1
	ComputeType *int32 `json:"ComputeType,omitempty" xml:"ComputeType,omitempty"`
	// Indicates whether the metric is materialized. A value of true indicates that the metric is materialized as a field. To check whether a corresponding version exists in the production environment, see HasProd.
	//
	// example:
	//
	// true
	ConstructionFlag *bool `json:"ConstructionFlag,omitempty" xml:"ConstructionFlag,omitempty"`
	// The information about the data domain to which the metric belongs, including the current level ID, name, and parent data domain ID. You can use this information to locate the business ownership.
	DataDomain *GetDerivedIndexVersionResponseBodyDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The ID of the data domain to which the resource belongs. This ID is used separately from the business segment ID.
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
	// The scheduling frequency. Valid values: 1 (monthly), 2 (weekly), 3 (daily), 4 (hourly), and 5 (minutely). The frequency and statistical period are configured separately.
	//
	// example:
	//
	// 3
	DispatchFrequency *int32 `json:"DispatchFrequency,omitempty" xml:"DispatchFrequency,omitempty"`
	// The identifier of the data unit summary table to which the metric belongs. For the segment-level summary table, see UnitSummaryId.
	//
	// example:
	//
	// 800
	DomainSummaryId *int64 `json:"DomainSummaryId,omitempty" xml:"DomainSummaryId,omitempty"`
	// The name of the data unit summary logical table associated with the metric.
	//
	// example:
	//
	// dws_all
	DomainSummaryName *string `json:"DomainSummaryName,omitempty" xml:"DomainSummaryName,omitempty"`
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
	// Sample user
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
	// The Chinese name of the statistical granularity, which describes the business granularity represented by each aggregation result.
	//
	// example:
	//
	// 买家
	GranularityCn *string `json:"GranularityCn,omitempty" xml:"GranularityCn,omitempty"`
	// The ID of the statistical granularity, which identifies the dimensions by which the metric is aggregated. When filtering by granularity, convert this value to a string and pass it to the DerivedIndexFilterCriteria.GranularityId array.
	//
	// example:
	//
	// 223551
	GranularityId *int64 `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// Indicates whether a production version is available. A value of true indicates that a corresponding record exists in the production environment. This does not mean that the latest modification has been published.
	//
	// example:
	//
	// true
	HasProd *bool `json:"HasProd,omitempty" xml:"HasProd,omitempty"`
	// The object ID used to query the details of a derived metric. Pass this value to the Id parameter of GetDerivedIndex.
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The data retention period in days.
	//
	// example:
	//
	// 365
	LifeCycle *int32 `json:"LifeCycle,omitempty" xml:"LifeCycle,omitempty"`
	// The calculation definition of the metric. For auto-coded metrics, this is interpreted in combination with the parent atomic metric, business filter, granularity, and statistical period.
	//
	// example:
	//
	// SELECT COUNT(rpc_amount) FROM fct_c21c3ac0af
	Logic *string `json:"Logic,omitempty" xml:"Logic,omitempty"`
	// Indicates whether a calculation expression is configured. For auto-coded metrics, view the statistical criteria in combination with the parent atomic metric and path.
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
	// The naming method. Valid values: 0: Generated based on naming conventions. 1: Custom name.
	//
	// example:
	//
	// 0
	NamingMethod *int32 `json:"NamingMethod,omitempty" xml:"NamingMethod,omitempty"`
	// Indicates whether the current changes need to be published. A value of true indicates that the changes still require publishing. For dual-environment projects, you must separately complete production publishing after a successful submission.
	//
	// example:
	//
	// true
	NeedPublish *bool `json:"NeedPublish,omitempty" xml:"NeedPublish,omitempty"`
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
	// The parent atomic metric and its associated business filters and dimension paths. If multiple parent items exist, also check ParentAtomicIndexes.
	ParentAtomicIndex *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex `json:"ParentAtomicIndex,omitempty" xml:"ParentAtomicIndex,omitempty" type:"Struct"`
	// Multiple parent atomic metrics and their respective associated business filters and dimension paths. Read them separately by parent item to avoid mixing business filters from different sources.
	ParentAtomicIndexes []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes `json:"ParentAtomicIndexes,omitempty" xml:"ParentAtomicIndexes,omitempty" type:"Repeated"`
	// The logical partitions and their physical column mapping information. You can use this to verify the partition format and the existence of the corresponding columns.
	Partitions []*GetDerivedIndexVersionResponseBodyDataPartitions `json:"Partitions,omitempty" xml:"Partitions,omitempty" type:"Repeated"`
	// The configured statistical paths and dimension roles used to view how metrics are associated with statistical granularities. Call GetDerivedIndexOptions to retrieve available paths before creation.
	PathList []*GetDerivedIndexVersionResponseBodyDataPathList `json:"PathList,omitempty" xml:"PathList,omitempty" type:"Repeated"`
	// The calculation period type. Valid values: 1: Day. 2: Hour. 3: Minute. Select the corresponding calculation logic based on the period.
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
	// This field may be returned for externally registered metrics. The metadata remark of the corresponding physical column.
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
	// This field may be returned for externally registered metrics. The metadata remark of the associated physical table.
	//
	// example:
	//
	// Payment summary
	PhysicalTableDesc *string `json:"PhysicalTableDesc,omitempty" xml:"PhysicalTableDesc,omitempty"`
	// This field may be returned for externally registered metrics. Indicates whether the associated physical table exists, which does not mean that the table already contains data.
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
	// This field may be returned for externally registered metrics. The name of the physical table to which the metric results are written or mapped.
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
	// Sample user
	PhysicalTableOwnerName *string `json:"PhysicalTableOwnerName,omitempty" xml:"PhysicalTableOwnerName,omitempty"`
	// The update frequency of the associated physical table. This field may be returned for externally registered metrics.
	//
	// example:
	//
	// DAY
	PhysicalTableUpdateFrequency *string `json:"PhysicalTableUpdateFrequency,omitempty" xml:"PhysicalTableUpdateFrequency,omitempty"`
	// The project to which the derived metric belongs. When querying details, use the Id value as ProjectId and ensure the query environment remains consistent.
	Project *GetDerivedIndexVersionResponseBodyDataProject `json:"Project,omitempty" xml:"Project,omitempty" type:"Struct"`
	// The servitization status. Valid values: 0: Not servitized. 1: Servitization succeeded. 2: Servitization failed. This status is independent of the submit status.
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
	// The statistical period used by the metric, including the period identifier, window boundary, and period type.
	StatPeriod *GetDerivedIndexVersionResponseBodyDataStatPeriod `json:"StatPeriod,omitempty" xml:"StatPeriod,omitempty" type:"Struct"`
	// The development status. Valid values: 0: Draft. 1: Submitting. 2: Submitted. 100: In development. A submitted item in the development environment must still be published separately to the production environment.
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
	// The identifier of the measurement unit configured for the metric. This field may be empty if no unit is configured.
	//
	// example:
	//
	// 8010
	UnitId *int64 `json:"UnitId,omitempty" xml:"UnitId,omitempty"`
	// The display unit used for the result value. This field may be empty if no unit is configured.
	//
	// example:
	//
	// CNY
	UnitName *string `json:"UnitName,omitempty" xml:"UnitName,omitempty"`
	// The identifier of the summary table for the business unit to which the metric belongs. You can verify this value against the table IDs in the summary table list of the same business unit.
	//
	// example:
	//
	// 223553
	UnitSummaryId *int64 `json:"UnitSummaryId,omitempty" xml:"UnitSummaryId,omitempty"`
	// The name of the summary logical table for the business unit where the metric resides. This name can be used to identify the associated summary table.
	//
	// example:
	//
	// dws_c21c3ac0aon
	UnitSummaryName *string `json:"UnitSummaryName,omitempty" xml:"UnitSummaryName,omitempty"`
	// The current modeling creation process uses 0 by default. For the specific unit, refer to UnitId and UnitName.
	//
	// example:
	//
	// 0
	UnitType *int64 `json:"UnitType,omitempty" xml:"UnitType,omitempty"`
	// The version record selected for this query. Version is the submitted version number, and ModelId is the ID of the modeling object.
	VersionDTO *GetDerivedIndexVersionResponseBodyDataVersionDTO `json:"VersionDTO,omitempty" xml:"VersionDTO,omitempty" type:"Struct"`
}

func (s GetDerivedIndexVersionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexVersionResponseBodyData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetCatalogDTOS() []*GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	return s.CatalogDTOS
}

func (s *GetDerivedIndexVersionResponseBodyData) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexVersionResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *GetDerivedIndexVersionResponseBodyData) GetComputeType() *int32 {
	return s.ComputeType
}

func (s *GetDerivedIndexVersionResponseBodyData) GetConstructionFlag() *bool {
	return s.ConstructionFlag
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDataDomain() *GetDerivedIndexVersionResponseBodyDataDataDomain {
	return s.DataDomain
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDataType() *string {
	return s.DataType
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDimIds() []*int64 {
	return s.DimIds
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDispatchFrequency() *int32 {
	return s.DispatchFrequency
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDomainSummaryId() *int64 {
	return s.DomainSummaryId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetDomainSummaryName() *string {
	return s.DomainSummaryName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetFileId() *string {
	return s.FileId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetFileOwnerName() *string {
	return s.FileOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexVersionResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexVersionResponseBodyData) GetGranularityCn() *string {
	return s.GranularityCn
}

func (s *GetDerivedIndexVersionResponseBodyData) GetGranularityId() *int64 {
	return s.GranularityId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetHasProd() *bool {
	return s.HasProd
}

func (s *GetDerivedIndexVersionResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionResponseBodyData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexVersionResponseBodyData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetLifeCycle() *int32 {
	return s.LifeCycle
}

func (s *GetDerivedIndexVersionResponseBodyData) GetLogic() *string {
	return s.Logic
}

func (s *GetDerivedIndexVersionResponseBodyData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetDerivedIndexVersionResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexVersionResponseBodyData) GetNamingMethod() *int32 {
	return s.NamingMethod
}

func (s *GetDerivedIndexVersionResponseBodyData) GetNeedPublish() *bool {
	return s.NeedPublish
}

func (s *GetDerivedIndexVersionResponseBodyData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexVersionResponseBodyData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexVersionResponseBodyData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetParentAtomicIndex() *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex {
	return s.ParentAtomicIndex
}

func (s *GetDerivedIndexVersionResponseBodyData) GetParentAtomicIndexes() []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes {
	return s.ParentAtomicIndexes
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPartitions() []*GetDerivedIndexVersionResponseBodyDataPartitions {
	return s.Partitions
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPathList() []*GetDerivedIndexVersionResponseBodyDataPathList {
	return s.PathList
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalCatalogTableName() *string {
	return s.PhysicalCatalogTableName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalColumnDataType() *string {
	return s.PhysicalColumnDataType
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalColumnDesc() *string {
	return s.PhysicalColumnDesc
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalColumnExist() *bool {
	return s.PhysicalColumnExist
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalColumnName() *string {
	return s.PhysicalColumnName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableDesc() *string {
	return s.PhysicalTableDesc
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableExist() *bool {
	return s.PhysicalTableExist
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableGuid() *string {
	return s.PhysicalTableGuid
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableLifeCycle() *int32 {
	return s.PhysicalTableLifeCycle
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableName() *string {
	return s.PhysicalTableName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableNodeId() *string {
	return s.PhysicalTableNodeId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableOwnerName() *string {
	return s.PhysicalTableOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetPhysicalTableUpdateFrequency() *string {
	return s.PhysicalTableUpdateFrequency
}

func (s *GetDerivedIndexVersionResponseBodyData) GetProject() *GetDerivedIndexVersionResponseBodyDataProject {
	return s.Project
}

func (s *GetDerivedIndexVersionResponseBodyData) GetServitizationStatus() *int32 {
	return s.ServitizationStatus
}

func (s *GetDerivedIndexVersionResponseBodyData) GetSourceMetrics() map[string]interface{} {
	return s.SourceMetrics
}

func (s *GetDerivedIndexVersionResponseBodyData) GetStatPeriod() *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	return s.StatPeriod
}

func (s *GetDerivedIndexVersionResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *GetDerivedIndexVersionResponseBodyData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetUnitId() *int64 {
	return s.UnitId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetUnitName() *string {
	return s.UnitName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetUnitSummaryId() *int64 {
	return s.UnitSummaryId
}

func (s *GetDerivedIndexVersionResponseBodyData) GetUnitSummaryName() *string {
	return s.UnitSummaryName
}

func (s *GetDerivedIndexVersionResponseBodyData) GetUnitType() *int64 {
	return s.UnitType
}

func (s *GetDerivedIndexVersionResponseBodyData) GetVersionDTO() *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	return s.VersionDTO
}

func (s *GetDerivedIndexVersionResponseBodyData) SetBizOwner(v string) *GetDerivedIndexVersionResponseBodyData {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetBizOwnerName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetCatalogDTOS(v []*GetDerivedIndexVersionResponseBodyDataCatalogDTOS) *GetDerivedIndexVersionResponseBodyData {
	s.CatalogDTOS = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetCn(v string) *GetDerivedIndexVersionResponseBodyData {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetCode(v string) *GetDerivedIndexVersionResponseBodyData {
	s.Code = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetComputeType(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.ComputeType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetConstructionFlag(v bool) *GetDerivedIndexVersionResponseBodyData {
	s.ConstructionFlag = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDataDomain(v *GetDerivedIndexVersionResponseBodyDataDataDomain) *GetDerivedIndexVersionResponseBodyData {
	s.DataDomain = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDataDomainId(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.DataDomainId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDataOwner(v string) *GetDerivedIndexVersionResponseBodyData {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDataOwnerName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDataType(v string) *GetDerivedIndexVersionResponseBodyData {
	s.DataType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDes(v string) *GetDerivedIndexVersionResponseBodyData {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDimIds(v []*int64) *GetDerivedIndexVersionResponseBodyData {
	s.DimIds = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDispatchFrequency(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.DispatchFrequency = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDomainSummaryId(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.DomainSummaryId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetDomainSummaryName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.DomainSummaryName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetFileId(v string) *GetDerivedIndexVersionResponseBodyData {
	s.FileId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetFileName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetFileOwnerName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.FileOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetGmtCreate(v string) *GetDerivedIndexVersionResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetGmtModified(v string) *GetDerivedIndexVersionResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetGranularityCn(v string) *GetDerivedIndexVersionResponseBodyData {
	s.GranularityCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetGranularityId(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.GranularityId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetHasProd(v bool) *GetDerivedIndexVersionResponseBodyData {
	s.HasProd = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetId(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetLastModifier(v string) *GetDerivedIndexVersionResponseBodyData {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetLastModifierName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetLifeCycle(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.LifeCycle = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetLogic(v string) *GetDerivedIndexVersionResponseBodyData {
	s.Logic = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetLogicSwitch(v bool) *GetDerivedIndexVersionResponseBodyData {
	s.LogicSwitch = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetNamingMethod(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.NamingMethod = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetNeedPublish(v bool) *GetDerivedIndexVersionResponseBodyData {
	s.NeedPublish = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetOpsOwner(v string) *GetDerivedIndexVersionResponseBodyData {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetOpsOwnerName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetOwner(v string) *GetDerivedIndexVersionResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetOwnerName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetParentAtomicIndex(v *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) *GetDerivedIndexVersionResponseBodyData {
	s.ParentAtomicIndex = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetParentAtomicIndexes(v []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) *GetDerivedIndexVersionResponseBodyData {
	s.ParentAtomicIndexes = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPartitions(v []*GetDerivedIndexVersionResponseBodyDataPartitions) *GetDerivedIndexVersionResponseBodyData {
	s.Partitions = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPathList(v []*GetDerivedIndexVersionResponseBodyDataPathList) *GetDerivedIndexVersionResponseBodyData {
	s.PathList = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPeriodType(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.PeriodType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalCatalogTableName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalCatalogTableName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalColumnDataType(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalColumnDataType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalColumnDesc(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalColumnDesc = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalColumnExist(v bool) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalColumnExist = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalColumnName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalColumnName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableDesc(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableDesc = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableExist(v bool) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableExist = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableGuid(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableGuid = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableLifeCycle(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableLifeCycle = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableNodeId(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableNodeId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableOwnerName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetPhysicalTableUpdateFrequency(v string) *GetDerivedIndexVersionResponseBodyData {
	s.PhysicalTableUpdateFrequency = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetProject(v *GetDerivedIndexVersionResponseBodyDataProject) *GetDerivedIndexVersionResponseBodyData {
	s.Project = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetServitizationStatus(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.ServitizationStatus = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetSourceMetrics(v map[string]interface{}) *GetDerivedIndexVersionResponseBodyData {
	s.SourceMetrics = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetStatPeriod(v *GetDerivedIndexVersionResponseBodyDataStatPeriod) *GetDerivedIndexVersionResponseBodyData {
	s.StatPeriod = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetStatus(v int32) *GetDerivedIndexVersionResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetTenantId(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetUnitId(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.UnitId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetUnitName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.UnitName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetUnitSummaryId(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.UnitSummaryId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetUnitSummaryName(v string) *GetDerivedIndexVersionResponseBodyData {
	s.UnitSummaryName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetUnitType(v int64) *GetDerivedIndexVersionResponseBodyData {
	s.UnitType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) SetVersionDTO(v *GetDerivedIndexVersionResponseBodyDataVersionDTO) *GetDerivedIndexVersionResponseBodyData {
	s.VersionDTO = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyData) Validate() error {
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
	if s.VersionDTO != nil {
		if err := s.VersionDTO.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDerivedIndexVersionResponseBodyDataCatalogDTOS struct {
	// The user ID of the business owner responsible for the business definition.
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
	// The ID of the business unit to which the record belongs. You can use this ID to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the metric catalog displayed in the console. For the English name, see Name.
	//
	// example:
	//
	// 支付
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the metric catalog. To display the Chinese name, read Cn.
	//
	// example:
	//
	// payment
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
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDerivedIndexVersionResponseBodyDataCatalogDTOS) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetBizOwner(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetBizOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetBizUnitId(v int64) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.BizUnitId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetCn(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetDataOwner(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetDataOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetDes(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetGmtCreate(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetGmtModified(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetId(v int64) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetLastModifier(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetLastModifierName(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetName(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetOpsOwner(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetOpsOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetOwner(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) SetTenantId(v int64) *GetDerivedIndexVersionResponseBodyDataCatalogDTOS {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataCatalogDTOS) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataDataDomain struct {
	// The English abbreviation configured for the data domain. You can use it to identify the data domain part in the naming.
	//
	// example:
	//
	// trd
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The user ID of the business owner responsible for the business definition.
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
	// The ID of the business unit to which the record belongs. You can use this ID to limit the scope of list queries.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The Chinese name of the data domain displayed in the user interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// 交易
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
	// The Chinese path containing the names of parent data domains.
	//
	// example:
	//
	// 交易/支付
	FullCn *string `json:"FullCn,omitempty" xml:"FullCn,omitempty"`
	// The English path containing the names of parent data domains.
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the data domain. To display the Chinese name, read the Cn field.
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
	// The ID of the direct parent data domain used to build the data domain hierarchy. Top-level data domains may not have a parent.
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

func (s GetDerivedIndexVersionResponseBodyDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataDataDomain) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetAbbreviation(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetBizOwner(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetBizOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetBizUnitId(v int64) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetCn(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetDataOwner(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetDataOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetDes(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetFullCn(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetFullName(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.FullName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetGmtCreate(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetGmtModified(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetId(v int64) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetLastModifier(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetLastModifierName(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetName(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetOpsOwner(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetOpsOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetOwner(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetParentDataDomainId(v int64) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) SetTenantId(v int64) *GetDerivedIndexVersionResponseBodyDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataDataDomain) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataParentAtomicIndex struct {
	// The atomic metric that serves as the calculation basis for the derived metric. Use this value to call GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// The business filter associated with the current logic. Pass this value to the Id parameter of GetBizCondition when querying business filters.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The statistical paths from the current parent metric to each dimension. Roles are required to distinguish references only when the same dimension appears multiple times in the granularity.
	DimPaths []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths `json:"DimPaths,omitempty" xml:"DimPaths,omitempty" type:"Repeated"`
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) GetDimPaths() []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths {
	return s.DimPaths
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) SetAtomicIndexId(v int64) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex {
	s.AtomicIndexId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) SetBizConditionId(v int64) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex {
	s.BizConditionId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) SetDimPaths(v []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex {
	s.DimPaths = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndex) Validate() error {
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

type GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths struct {
	// The display name of the destination dimension for the current statistical path.
	//
	// example:
	//
	// 买家维度
	DimCn *string `json:"DimCn,omitempty" xml:"DimCn,omitempty"`
	// The identifier of the dimension table associated with the path. Use this value as the ModelId parameter when calling GetDimTable.
	//
	// example:
	//
	// 223396
	DimId *int64 `json:"DimId,omitempty" xml:"DimId,omitempty"`
	// The name of the dimension to which the current statistical path points.
	//
	// example:
	//
	// dim_c21c3ac0an
	DimName *string `json:"DimName,omitempty" xml:"DimName,omitempty"`
	// The path from the source table to the destination dimension. When creating a metric, use the actual available paths returned by GetDerivedIndexOptions.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The role used to distinguish multiple references to the same dimension within the same granularity. This parameter is required when the same dimension is referenced multiple times. Leave it empty in other scenarios.
	//
	// example:
	//
	// buyer
	RoleForIndex *string `json:"RoleForIndex,omitempty" xml:"RoleForIndex,omitempty"`
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) GetDimCn() *string {
	return s.DimCn
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) GetDimId() *int64 {
	return s.DimId
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) GetDimName() *string {
	return s.DimName
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) GetPath() *string {
	return s.Path
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) GetRoleForIndex() *string {
	return s.RoleForIndex
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) SetDimCn(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths {
	s.DimCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) SetDimId(v int64) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths {
	s.DimId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) SetDimName(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths {
	s.DimName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) SetPath(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths {
	s.Path = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) SetRoleForIndex(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths {
	s.RoleForIndex = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexDimPaths) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes struct {
	// The atomic metric that serves as the calculation basis for the derived metric. Use this value to call GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// The business filter associated with the current logic. Pass this value to the Id parameter of GetBizCondition when querying business filters.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The statistical paths from the current parent metric to each dimension. Roles are required to distinguish references only when the same dimension appears multiple times in the granularity.
	DimPaths []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths `json:"DimPaths,omitempty" xml:"DimPaths,omitempty" type:"Repeated"`
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) GetDimPaths() []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths {
	return s.DimPaths
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) SetAtomicIndexId(v int64) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes {
	s.AtomicIndexId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) SetBizConditionId(v int64) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes {
	s.BizConditionId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) SetDimPaths(v []*GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes {
	s.DimPaths = v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexes) Validate() error {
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

type GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths struct {
	// The display name of the destination dimension for the current statistical path.
	//
	// example:
	//
	// 买家维度
	DimCn *string `json:"DimCn,omitempty" xml:"DimCn,omitempty"`
	// The identifier of the dimension table associated with the path. Use this value as the ModelId parameter when calling GetDimTable.
	//
	// example:
	//
	// 223396
	DimId *int64 `json:"DimId,omitempty" xml:"DimId,omitempty"`
	// The name of the dimension to which the current statistical path points.
	//
	// example:
	//
	// dim_c21c3ac0an
	DimName *string `json:"DimName,omitempty" xml:"DimName,omitempty"`
	// The path from the source table to the destination dimension. When creating a metric, use the actual available paths returned by GetDerivedIndexOptions.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The role used to distinguish multiple references to the same dimension within the same granularity. This parameter is required when the same dimension is referenced multiple times. Leave it empty in other scenarios.
	//
	// example:
	//
	// buyer
	RoleForIndex *string `json:"RoleForIndex,omitempty" xml:"RoleForIndex,omitempty"`
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) GetDimCn() *string {
	return s.DimCn
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) GetDimId() *int64 {
	return s.DimId
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) GetDimName() *string {
	return s.DimName
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) GetPath() *string {
	return s.Path
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) GetRoleForIndex() *string {
	return s.RoleForIndex
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) SetDimCn(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths {
	s.DimCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) SetDimId(v int64) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths {
	s.DimId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) SetDimName(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths {
	s.DimName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) SetPath(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths {
	s.Path = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) SetRoleForIndex(v string) *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths {
	s.RoleForIndex = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataParentAtomicIndexesDimPaths) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataPartitions struct {
	// The identifier of the partition field in the corresponding materialized field or aggregate table attribute.
	//
	// example:
	//
	// 223398
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The display name that describes the meaning of the logical partition field.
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
	// Applies only to time partitions. Valid values: 1: Daily partition. 2: Hourly partition. 3: Minute partition.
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

func (s GetDerivedIndexVersionResponseBodyDataPartitions) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataPartitions) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionCn() *string {
	return s.PartitionCn
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionColumnDataType() *string {
	return s.PartitionColumnDataType
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionColumnDesc() *string {
	return s.PartitionColumnDesc
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionColumnName() *string {
	return s.PartitionColumnName
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionDataType() *string {
	return s.PartitionDataType
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionFormat() *string {
	return s.PartitionFormat
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionName() *string {
	return s.PartitionName
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) GetPhysicalColumnExist() *bool {
	return s.PhysicalColumnExist
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetAttributeId(v int64) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.AttributeId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionCn(v string) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionColumnDataType(v string) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionColumnDataType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionColumnDesc(v string) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionColumnDesc = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionColumnName(v string) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionColumnName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionDataType(v string) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionDataType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionFormat(v string) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionFormat = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionName(v string) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPartitionType(v int32) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PartitionType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) SetPhysicalColumnExist(v bool) *GetDerivedIndexVersionResponseBodyDataPartitions {
	s.PhysicalColumnExist = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPartitions) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataPathList struct {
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
	// 客户
	BizObjectCn *string `json:"BizObjectCn,omitempty" xml:"BizObjectCn,omitempty"`
	// The English name of the business object associated with the path.
	//
	// example:
	//
	// customer
	BizObjectName *string `json:"BizObjectName,omitempty" xml:"BizObjectName,omitempty"`
	// The user ID of the business owner responsible for the business definition.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The Chinese name used to display the statistical path in the user interface. For the corresponding English name, see Name.
	//
	// example:
	//
	// 支付到客户
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user ID of the data owner responsible for data management.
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
	// The user ID of the O&M owner responsible for daily operations and maintenance.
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
	// The Chinese name used to display the business role played by the dimension in the path.
	//
	// example:
	//
	// 买家
	RoleCn *string `json:"RoleCn,omitempty" xml:"RoleCn,omitempty"`
	// Identifies the purpose of the dimension in this relationship, such as buyer or seller.
	//
	// example:
	//
	// buyer
	RoleName *string `json:"RoleName,omitempty" xml:"RoleName,omitempty"`
	// The development status. Valid values: 0: Draft. 1: Submitting. 2: Submitted. 100: In development. A submitted item in the development environment must still be published separately to the production environment.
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

func (s GetDerivedIndexVersionResponseBodyDataPathList) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataPathList) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetAtomIndexId() *int64 {
	return s.AtomIndexId
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetBizObjectCn() *string {
	return s.BizObjectCn
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetBizObjectName() *string {
	return s.BizObjectName
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetDerivedIndexId() *int64 {
	return s.DerivedIndexId
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetRoleCn() *string {
	return s.RoleCn
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetRoleName() *string {
	return s.RoleName
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetStatus() *int32 {
	return s.Status
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetAtomIndexId(v int64) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.AtomIndexId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetBizObjectCn(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.BizObjectCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetBizObjectName(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.BizObjectName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetBizOwner(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetCn(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetDataOwner(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetDerivedIndexId(v int64) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.DerivedIndexId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetDes(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetDimensionId(v int64) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.DimensionId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetGmtCreate(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetGmtModified(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetId(v int64) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetLastModifier(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetName(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetOpsOwner(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetOwner(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetRoleCn(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.RoleCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetRoleName(v string) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.RoleName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetStatus(v int32) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.Status = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) SetTenantId(v int64) *GetDerivedIndexVersionResponseBodyDataPathList {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataPathList) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataProject struct {
	// The user ID of the business owner responsible for the business definition.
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
	// 交易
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
	// The Chinese name of the project used for display in the console. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// 开发项目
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
	// The business meaning or usage instructions of the project. This field can be empty if not specified.
	//
	// example:
	//
	// Development project description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The project environment. Valid values: DEV: Development environment. PROD: Production environment or basic project.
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The project mode. A value of BASIC indicates a basic project. A value of DEV_PROD indicates a project with isolated development and production environments.
	//
	// example:
	//
	// DEV_PROD
	ModeEnum *string `json:"ModeEnum,omitempty" xml:"ModeEnum,omitempty"`
	// The English name of the project. To display the Chinese name, refer to Cn.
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
	// The ID of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetDerivedIndexVersionResponseBodyDataProject) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataProject) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetDataSourceId() *int64 {
	return s.DataSourceId
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetDataSourceName() *string {
	return s.DataSourceName
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetEnv() *string {
	return s.Env
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetIsShareComputerProject() *bool {
	return s.IsShareComputerProject
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetModeEnum() *string {
	return s.ModeEnum
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetNameSpaceTag() *string {
	return s.NameSpaceTag
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetBizOwner(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetBizOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetBizUnitCn(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.BizUnitCn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetBizUnitId(v int64) *GetDerivedIndexVersionResponseBodyDataProject {
	s.BizUnitId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetBizUnitName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.BizUnitName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetCn(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetDataOwner(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetDataOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetDataSourceId(v int64) *GetDerivedIndexVersionResponseBodyDataProject {
	s.DataSourceId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetDataSourceName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.DataSourceName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetDes(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetEnv(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.Env = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetGmtCreate(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetGmtModified(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetId(v int64) *GetDerivedIndexVersionResponseBodyDataProject {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetIsShareComputerProject(v bool) *GetDerivedIndexVersionResponseBodyDataProject {
	s.IsShareComputerProject = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetLastModifier(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetLastModifierName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetModeEnum(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.ModeEnum = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetNameSpaceTag(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.NameSpaceTag = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetOpsOwner(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetOpsOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetOwner(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataProject {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) SetTenantId(v int64) *GetDerivedIndexVersionResponseBodyDataProject {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataProject) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataStatPeriod struct {
	// The abbreviation used to identify the statistical window, such as 1d for the last day. Use the period Id for filtering.
	//
	// example:
	//
	// 1d
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The user ID of the business owner responsible for the business definition.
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
	// The Chinese name of the statistical period used for display in the console. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// 最近1天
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
	// The business meaning or usage instructions of the statistical period. This field can be empty if not specified.
	//
	// example:
	//
	// Description of the last 1 day
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The end time of the specified time range, in the yyyy-MM-dd HH:mm:ss format. If an expression is used, refer to PeriodEnd.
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
	// The identifier of the statistical period. When filtering by statistical period, convert this value to a string and place it in the StatPeriod array.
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// Specifies whether a period expression is configured. If the value is true, view the calculation expression of the time window through PeriodStart and PeriodEnd.
	//
	// example:
	//
	// true
	LogicSwitch *bool `json:"LogicSwitch,omitempty" xml:"LogicSwitch,omitempty"`
	// The English name of the statistical period. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// 1d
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
	// The end configuration of the statistical window relative to the baseline period. Read this value based on the original period definition.
	//
	// example:
	//
	// \"${bizdate}\"
	PeriodEnd *string `json:"PeriodEnd,omitempty" xml:"PeriodEnd,omitempty"`
	// The start configuration of the statistical window relative to the baseline period. Read this value based on the original period definition.
	//
	// example:
	//
	// \"${bizdate}\"
	PeriodStart *string `json:"PeriodStart,omitempty" xml:"PeriodStart,omitempty"`
	// The calculation period type. Valid values: 1: Day. 2: Hour. 3: Minute. Select the corresponding calculation logic based on the period.
	//
	// example:
	//
	// 1
	PeriodType *int32 `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// The start time of the specified time range, in the yyyy-MM-dd HH:mm:ss format. If an expression is used, refer to PeriodStart.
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

func (s GetDerivedIndexVersionResponseBodyDataStatPeriod) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataStatPeriod) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetBizOwner() *string {
	return s.BizOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetCn() *string {
	return s.Cn
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetDataOwner() *string {
	return s.DataOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetDes() *string {
	return s.Des
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetEndTime() *string {
	return s.EndTime
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetLastModifier() *string {
	return s.LastModifier
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetOwner() *string {
	return s.Owner
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetOwnerName() *string {
	return s.OwnerName
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetPeriodEnd() *string {
	return s.PeriodEnd
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetPeriodStart() *string {
	return s.PeriodStart
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetStartTime() *string {
	return s.StartTime
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetAbbreviation(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.Abbreviation = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetBizOwner(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.BizOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetBizOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.BizOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetCn(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.Cn = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetDataOwner(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.DataOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetDataOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.DataOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetDes(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.Des = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetEndTime(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.EndTime = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetGmtCreate(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetGmtModified(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetId(v int64) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetLastModifier(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.LastModifier = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetLastModifierName(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.LastModifierName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetLogicSwitch(v bool) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.LogicSwitch = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetName(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetOpsOwner(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.OpsOwner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetOpsOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.OpsOwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetOwner(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.Owner = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetOwnerName(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.OwnerName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetPeriodEnd(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.PeriodEnd = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetPeriodStart(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.PeriodStart = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetPeriodType(v int32) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.PeriodType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetStartTime(v string) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.StartTime = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) SetTenantId(v int64) *GetDerivedIndexVersionResponseBodyDataStatPeriod {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataStatPeriod) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexVersionResponseBodyDataVersionDTO struct {
	// The change description provided when this version was submitted.
	//
	// example:
	//
	// Supplement payment definition
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// Indicates whether this version has a publish record. You still need to specify the version number to view the version content.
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
	// The identifier of the version record. Use ModelId and Version when querying version details.
	//
	// example:
	//
	// 902
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The identifier of the modeling object corresponding to the current version. Pass this value as Id when querying the details of this version.
	//
	// example:
	//
	// 223556
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The value is DERIVED_INDEX, which indicates that this version belongs to a derived metric.
	//
	// example:
	//
	// DERIVED_INDEX
	OneDataType *string `json:"OneDataType,omitempty" xml:"OneDataType,omitempty"`
	// The ID of the tenant to which this record belongs.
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
	// After selecting this version, pass the field value as a string to the ModelVersion parameter of the corresponding version details API operation.
	//
	// example:
	//
	// 1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetDerivedIndexVersionResponseBodyDataVersionDTO) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponseBodyDataVersionDTO) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetComment() *string {
	return s.Comment
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetExistPublished() *bool {
	return s.ExistPublished
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetOneDataType() *string {
	return s.OneDataType
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetUserId() *string {
	return s.UserId
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetUserName() *string {
	return s.UserName
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) GetVersion() *string {
	return s.Version
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetComment(v string) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.Comment = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetExistPublished(v bool) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.ExistPublished = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetGmtCreate(v string) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.GmtCreate = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetGmtModified(v string) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.GmtModified = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetId(v int64) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetModelId(v int64) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.ModelId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetOneDataType(v string) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.OneDataType = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetTenantId(v int64) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.TenantId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetUserId(v string) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.UserId = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetUserName(v string) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.UserName = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) SetVersion(v string) *GetDerivedIndexVersionResponseBodyDataVersionDTO {
	s.Version = &v
	return s
}

func (s *GetDerivedIndexVersionResponseBodyDataVersionDTO) Validate() error {
	return dara.Validate(s)
}
