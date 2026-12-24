// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDerivedIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListDerivedIndexResponseBody
	GetCode() *string
	SetData(v *ListDerivedIndexResponseBodyData) *ListDerivedIndexResponseBody
	GetData() *ListDerivedIndexResponseBodyData
	SetHttpStatusCode(v int32) *ListDerivedIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListDerivedIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListDerivedIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListDerivedIndexResponseBody
	GetSuccess() *bool
}

type ListDerivedIndexResponseBody struct {
	// The error code. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated results of derived metrics. The record list is in Data.Data, and the total count is in Data.TotalCount.
	Data *ListDerivedIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s ListDerivedIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBody) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListDerivedIndexResponseBody) GetData() *ListDerivedIndexResponseBodyData {
	return s.Data
}

func (s *ListDerivedIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListDerivedIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListDerivedIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDerivedIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListDerivedIndexResponseBody) SetCode(v string) *ListDerivedIndexResponseBody {
	s.Code = &v
	return s
}

func (s *ListDerivedIndexResponseBody) SetData(v *ListDerivedIndexResponseBodyData) *ListDerivedIndexResponseBody {
	s.Data = v
	return s
}

func (s *ListDerivedIndexResponseBody) SetHttpStatusCode(v int32) *ListDerivedIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListDerivedIndexResponseBody) SetMessage(v string) *ListDerivedIndexResponseBody {
	s.Message = &v
	return s
}

func (s *ListDerivedIndexResponseBody) SetRequestId(v string) *ListDerivedIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDerivedIndexResponseBody) SetSuccess(v bool) *ListDerivedIndexResponseBody {
	s.Success = &v
	return s
}

func (s *ListDerivedIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDerivedIndexResponseBodyData struct {
	// The derived metric records on the current page. The Id of each item can be used to query details. The last page may contain fewer records than the PageSize.
	Data []*ListDerivedIndexResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The total number of records that meet the specified conditions. If DoNotCount is set to true, do not use this value to determine the last page.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDerivedIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyData) GetData() []*ListDerivedIndexResponseBodyDataData {
	return s.Data
}

func (s *ListDerivedIndexResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDerivedIndexResponseBodyData) SetData(v []*ListDerivedIndexResponseBodyDataData) *ListDerivedIndexResponseBodyData {
	s.Data = v
	return s
}

func (s *ListDerivedIndexResponseBodyData) SetTotalCount(v int32) *ListDerivedIndexResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListDerivedIndexResponseBodyData) Validate() error {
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

type ListDerivedIndexResponseBodyDataData struct {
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
	// The catalog information of the metric. When filtering by catalog, convert the Id to a string and populate the DerivedIndexFilterCriteria.IndexCatalog array.
	CatalogDTOS []*ListDerivedIndexResponseBodyDataDataCatalogDTOS `json:"CatalogDTOS,omitempty" xml:"CatalogDTOS,omitempty" type:"Repeated"`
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
	// The compute type. Valid values: 1: Automatic encoding. 2: Expert encoding. 3: External table registration. 4: Dedicated for derived metrics. The registration type may be returned when querying history records.
	//
	// example:
	//
	// 1
	ComputeType *int32 `json:"ComputeType,omitempty" xml:"ComputeType,omitempty"`
	// Indicates whether the metric is materialized. If the value is true, the metric is materialized as a field. To check whether a corresponding version exists in the production environment, refer to HasProd.
	//
	// example:
	//
	// true
	ConstructionFlag *bool `json:"ConstructionFlag,omitempty" xml:"ConstructionFlag,omitempty"`
	// The data domain information, including the current level identifier, name, and parent data domain identifier. It can be used to locate the business ownership.
	DataDomain *ListDerivedIndexResponseBodyDataDataDataDomain `json:"DataDomain,omitempty" xml:"DataDomain,omitempty" type:"Struct"`
	// The ID of the data domain to which the item belongs. This is used separately from the business segment ID.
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
	// The data type of the calculation result, such as BIGINT, DOUBLE, or STRING. The specific type is determined by the metric definition and the computing engine.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The description of the derived metric, which records its business meaning or usage instructions. This field can be left empty.
	//
	// example:
	//
	// Description of payment count in the last day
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
	// The Chinese name of the statistical granularity, which describes the business granularity represented by each aggregated result.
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
	// Indicates whether a production version exists. A value of true indicates that a corresponding record exists in the production environment. This does not necessarily mean that the latest modification has been published.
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The data retention period, in days.
	//
	// example:
	//
	// 365
	LifeCycle *int32 `json:"LifeCycle,omitempty" xml:"LifeCycle,omitempty"`
	// Derived from the calculation definition of the metric. During automatic coding, it is interpreted in combination with the parent atomic metric, business condition, granularity, and statistical period.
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
	// The English name of the derived metric. Read the Cn field to display the Chinese name.
	//
	// example:
	//
	// c21c3ac0ad
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Valid values:
	//
	// - 0: Generated based on naming conventions.
	//
	// - 1: Custom name.
	//
	// example:
	//
	// 0
	NamingMethod *int32 `json:"NamingMethod,omitempty" xml:"NamingMethod,omitempty"`
	// A value of true indicates that the current change still needs to be published. For dual-environment projects, production publishing must be completed separately after a successful submission.
	//
	// example:
	//
	// true
	NeedPublish *bool `json:"NeedPublish,omitempty" xml:"NeedPublish,omitempty"`
	// The user identifier of the O&M owner responsible for daily operations and maintenance.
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
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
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
	// The parent atomic metric and its associated business conditions and dimension paths. If multiple parent items exist, also check ParentAtomicIndexes.
	ParentAtomicIndex *ListDerivedIndexResponseBodyDataDataParentAtomicIndex `json:"ParentAtomicIndex,omitempty" xml:"ParentAtomicIndex,omitempty" type:"Struct"`
	// Multiple parent atomic metrics and their respective associated business conditions and dimension paths. Read them separately by parent item to avoid mixing business conditions from different sources.
	ParentAtomicIndexes []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexes `json:"ParentAtomicIndexes,omitempty" xml:"ParentAtomicIndexes,omitempty" type:"Repeated"`
	// The logical partitions and their physical column mapping information. You can verify the partition format and whether the corresponding columns exist.
	Partitions []*ListDerivedIndexResponseBodyDataDataPartitions `json:"Partitions,omitempty" xml:"Partitions,omitempty" type:"Repeated"`
	// The configured statistical paths and dimension roles used to view how metrics are associated with statistical granularities. Call GetDerivedIndexOptions to retrieve available paths before creation.
	PathList []*ListDerivedIndexResponseBodyDataDataPathList `json:"PathList,omitempty" xml:"PathList,omitempty" type:"Repeated"`
	// The calculation period type. Valid values:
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
	// This field may be returned for externally registered metrics. The name of the physical table in the catalog. For the specific table identifier, refer to PhysicalTableGuid.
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
	// This field may be returned for externally registered metrics. Indicates the update frequency of the associated physical table.
	//
	// example:
	//
	// DAY
	PhysicalTableUpdateFrequency *string `json:"PhysicalTableUpdateFrequency,omitempty" xml:"PhysicalTableUpdateFrequency,omitempty"`
	// The project to which the derived metric belongs. When querying details, use the Id here as ProjectId and ensure the query environment remains consistent.
	Project *ListDerivedIndexResponseBodyDataDataProject `json:"Project,omitempty" xml:"Project,omitempty" type:"Struct"`
	// The servitization status. Valid values:
	//
	// - 0: Not servitized.
	//
	// - 1: Servitization succeeded.
	//
	// - 2: Servitization failed.
	//
	// This status is independent of the development submit status.
	//
	// example:
	//
	// 0
	ServitizationStatus *int32 `json:"ServitizationStatus,omitempty" xml:"ServitizationStatus,omitempty"`
	// The mapping of source metrics referenced for calculation. Read the associated string value by key. This field may be empty if no mapping is recorded.
	SourceMetrics map[string]*string `json:"SourceMetrics,omitempty" xml:"SourceMetrics,omitempty"`
	// The statistical period used by the metric, including the period ID, window boundaries, and period type.
	StatPeriod *ListDerivedIndexResponseBodyDataDataStatPeriod `json:"StatPeriod,omitempty" xml:"StatPeriod,omitempty" type:"Struct"`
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
	// A metric submitted in the development environment must still be published separately to the production environment.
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
	// The identifier of the measurement unit configured for the metric. This field may be empty if no unit is configured.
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
	// The identifier of the aggregate table for the business unit to which the metric belongs. You can verify this value against the table IDs in the aggregate table list of the same business unit.
	//
	// example:
	//
	// 223553
	UnitSummaryId *int64 `json:"UnitSummaryId,omitempty" xml:"UnitSummaryId,omitempty"`
	// The name of the aggregate logical table for the business unit where the metric resides. You can use this name to identify the associated aggregate table.
	//
	// example:
	//
	// dws_c21c3ac0aon
	UnitSummaryName *string `json:"UnitSummaryName,omitempty" xml:"UnitSummaryName,omitempty"`
	// The default value for the current modeling creation process is 0. For the specific unit, see UnitId and UnitName.
	//
	// example:
	//
	// 0
	UnitType *int64 `json:"UnitType,omitempty" xml:"UnitType,omitempty"`
}

func (s ListDerivedIndexResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataData) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListDerivedIndexResponseBodyDataData) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListDerivedIndexResponseBodyDataData) GetCatalogDTOS() []*ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	return s.CatalogDTOS
}

func (s *ListDerivedIndexResponseBodyDataData) GetCn() *string {
	return s.Cn
}

func (s *ListDerivedIndexResponseBodyDataData) GetCode() *string {
	return s.Code
}

func (s *ListDerivedIndexResponseBodyDataData) GetComputeType() *int32 {
	return s.ComputeType
}

func (s *ListDerivedIndexResponseBodyDataData) GetConstructionFlag() *bool {
	return s.ConstructionFlag
}

func (s *ListDerivedIndexResponseBodyDataData) GetDataDomain() *ListDerivedIndexResponseBodyDataDataDataDomain {
	return s.DataDomain
}

func (s *ListDerivedIndexResponseBodyDataData) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *ListDerivedIndexResponseBodyDataData) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListDerivedIndexResponseBodyDataData) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListDerivedIndexResponseBodyDataData) GetDataType() *string {
	return s.DataType
}

func (s *ListDerivedIndexResponseBodyDataData) GetDes() *string {
	return s.Des
}

func (s *ListDerivedIndexResponseBodyDataData) GetDimIds() []*int64 {
	return s.DimIds
}

func (s *ListDerivedIndexResponseBodyDataData) GetDispatchFrequency() *int32 {
	return s.DispatchFrequency
}

func (s *ListDerivedIndexResponseBodyDataData) GetFileId() *string {
	return s.FileId
}

func (s *ListDerivedIndexResponseBodyDataData) GetFileName() *string {
	return s.FileName
}

func (s *ListDerivedIndexResponseBodyDataData) GetFileOwnerName() *string {
	return s.FileOwnerName
}

func (s *ListDerivedIndexResponseBodyDataData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListDerivedIndexResponseBodyDataData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListDerivedIndexResponseBodyDataData) GetGranularityCn() *string {
	return s.GranularityCn
}

func (s *ListDerivedIndexResponseBodyDataData) GetGranularityId() *int64 {
	return s.GranularityId
}

func (s *ListDerivedIndexResponseBodyDataData) GetHasProd() *bool {
	return s.HasProd
}

func (s *ListDerivedIndexResponseBodyDataData) GetId() *int64 {
	return s.Id
}

func (s *ListDerivedIndexResponseBodyDataData) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListDerivedIndexResponseBodyDataData) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListDerivedIndexResponseBodyDataData) GetLifeCycle() *int32 {
	return s.LifeCycle
}

func (s *ListDerivedIndexResponseBodyDataData) GetLogic() *string {
	return s.Logic
}

func (s *ListDerivedIndexResponseBodyDataData) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *ListDerivedIndexResponseBodyDataData) GetName() *string {
	return s.Name
}

func (s *ListDerivedIndexResponseBodyDataData) GetNamingMethod() *int32 {
	return s.NamingMethod
}

func (s *ListDerivedIndexResponseBodyDataData) GetNeedPublish() *bool {
	return s.NeedPublish
}

func (s *ListDerivedIndexResponseBodyDataData) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListDerivedIndexResponseBodyDataData) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListDerivedIndexResponseBodyDataData) GetOwner() *string {
	return s.Owner
}

func (s *ListDerivedIndexResponseBodyDataData) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListDerivedIndexResponseBodyDataData) GetParentAtomicIndex() *ListDerivedIndexResponseBodyDataDataParentAtomicIndex {
	return s.ParentAtomicIndex
}

func (s *ListDerivedIndexResponseBodyDataData) GetParentAtomicIndexes() []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexes {
	return s.ParentAtomicIndexes
}

func (s *ListDerivedIndexResponseBodyDataData) GetPartitions() []*ListDerivedIndexResponseBodyDataDataPartitions {
	return s.Partitions
}

func (s *ListDerivedIndexResponseBodyDataData) GetPathList() []*ListDerivedIndexResponseBodyDataDataPathList {
	return s.PathList
}

func (s *ListDerivedIndexResponseBodyDataData) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalCatalogTableName() *string {
	return s.PhysicalCatalogTableName
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalColumnDataType() *string {
	return s.PhysicalColumnDataType
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalColumnDesc() *string {
	return s.PhysicalColumnDesc
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalColumnExist() *bool {
	return s.PhysicalColumnExist
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalColumnName() *string {
	return s.PhysicalColumnName
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableDesc() *string {
	return s.PhysicalTableDesc
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableExist() *bool {
	return s.PhysicalTableExist
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableGuid() *string {
	return s.PhysicalTableGuid
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableLifeCycle() *int32 {
	return s.PhysicalTableLifeCycle
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableName() *string {
	return s.PhysicalTableName
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableNodeId() *string {
	return s.PhysicalTableNodeId
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableOwnerName() *string {
	return s.PhysicalTableOwnerName
}

func (s *ListDerivedIndexResponseBodyDataData) GetPhysicalTableUpdateFrequency() *string {
	return s.PhysicalTableUpdateFrequency
}

func (s *ListDerivedIndexResponseBodyDataData) GetProject() *ListDerivedIndexResponseBodyDataDataProject {
	return s.Project
}

func (s *ListDerivedIndexResponseBodyDataData) GetServitizationStatus() *int32 {
	return s.ServitizationStatus
}

func (s *ListDerivedIndexResponseBodyDataData) GetSourceMetrics() map[string]*string {
	return s.SourceMetrics
}

func (s *ListDerivedIndexResponseBodyDataData) GetStatPeriod() *ListDerivedIndexResponseBodyDataDataStatPeriod {
	return s.StatPeriod
}

func (s *ListDerivedIndexResponseBodyDataData) GetStatus() *int32 {
	return s.Status
}

func (s *ListDerivedIndexResponseBodyDataData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListDerivedIndexResponseBodyDataData) GetUnitId() *int64 {
	return s.UnitId
}

func (s *ListDerivedIndexResponseBodyDataData) GetUnitName() *string {
	return s.UnitName
}

func (s *ListDerivedIndexResponseBodyDataData) GetUnitSummaryId() *int64 {
	return s.UnitSummaryId
}

func (s *ListDerivedIndexResponseBodyDataData) GetUnitSummaryName() *string {
	return s.UnitSummaryName
}

func (s *ListDerivedIndexResponseBodyDataData) GetUnitType() *int64 {
	return s.UnitType
}

func (s *ListDerivedIndexResponseBodyDataData) SetBizOwner(v string) *ListDerivedIndexResponseBodyDataData {
	s.BizOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetBizOwnerName(v string) *ListDerivedIndexResponseBodyDataData {
	s.BizOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetCatalogDTOS(v []*ListDerivedIndexResponseBodyDataDataCatalogDTOS) *ListDerivedIndexResponseBodyDataData {
	s.CatalogDTOS = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetCn(v string) *ListDerivedIndexResponseBodyDataData {
	s.Cn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetCode(v string) *ListDerivedIndexResponseBodyDataData {
	s.Code = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetComputeType(v int32) *ListDerivedIndexResponseBodyDataData {
	s.ComputeType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetConstructionFlag(v bool) *ListDerivedIndexResponseBodyDataData {
	s.ConstructionFlag = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDataDomain(v *ListDerivedIndexResponseBodyDataDataDataDomain) *ListDerivedIndexResponseBodyDataData {
	s.DataDomain = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDataDomainId(v int64) *ListDerivedIndexResponseBodyDataData {
	s.DataDomainId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDataOwner(v string) *ListDerivedIndexResponseBodyDataData {
	s.DataOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDataOwnerName(v string) *ListDerivedIndexResponseBodyDataData {
	s.DataOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDataType(v string) *ListDerivedIndexResponseBodyDataData {
	s.DataType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDes(v string) *ListDerivedIndexResponseBodyDataData {
	s.Des = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDimIds(v []*int64) *ListDerivedIndexResponseBodyDataData {
	s.DimIds = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetDispatchFrequency(v int32) *ListDerivedIndexResponseBodyDataData {
	s.DispatchFrequency = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetFileId(v string) *ListDerivedIndexResponseBodyDataData {
	s.FileId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetFileName(v string) *ListDerivedIndexResponseBodyDataData {
	s.FileName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetFileOwnerName(v string) *ListDerivedIndexResponseBodyDataData {
	s.FileOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetGmtCreate(v string) *ListDerivedIndexResponseBodyDataData {
	s.GmtCreate = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetGmtModified(v string) *ListDerivedIndexResponseBodyDataData {
	s.GmtModified = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetGranularityCn(v string) *ListDerivedIndexResponseBodyDataData {
	s.GranularityCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetGranularityId(v int64) *ListDerivedIndexResponseBodyDataData {
	s.GranularityId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetHasProd(v bool) *ListDerivedIndexResponseBodyDataData {
	s.HasProd = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetId(v int64) *ListDerivedIndexResponseBodyDataData {
	s.Id = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetLastModifier(v string) *ListDerivedIndexResponseBodyDataData {
	s.LastModifier = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetLastModifierName(v string) *ListDerivedIndexResponseBodyDataData {
	s.LastModifierName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetLifeCycle(v int32) *ListDerivedIndexResponseBodyDataData {
	s.LifeCycle = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetLogic(v string) *ListDerivedIndexResponseBodyDataData {
	s.Logic = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetLogicSwitch(v bool) *ListDerivedIndexResponseBodyDataData {
	s.LogicSwitch = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetName(v string) *ListDerivedIndexResponseBodyDataData {
	s.Name = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetNamingMethod(v int32) *ListDerivedIndexResponseBodyDataData {
	s.NamingMethod = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetNeedPublish(v bool) *ListDerivedIndexResponseBodyDataData {
	s.NeedPublish = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetOpsOwner(v string) *ListDerivedIndexResponseBodyDataData {
	s.OpsOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetOpsOwnerName(v string) *ListDerivedIndexResponseBodyDataData {
	s.OpsOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetOwner(v string) *ListDerivedIndexResponseBodyDataData {
	s.Owner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetOwnerName(v string) *ListDerivedIndexResponseBodyDataData {
	s.OwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetParentAtomicIndex(v *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) *ListDerivedIndexResponseBodyDataData {
	s.ParentAtomicIndex = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetParentAtomicIndexes(v []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) *ListDerivedIndexResponseBodyDataData {
	s.ParentAtomicIndexes = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPartitions(v []*ListDerivedIndexResponseBodyDataDataPartitions) *ListDerivedIndexResponseBodyDataData {
	s.Partitions = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPathList(v []*ListDerivedIndexResponseBodyDataDataPathList) *ListDerivedIndexResponseBodyDataData {
	s.PathList = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPeriodType(v int32) *ListDerivedIndexResponseBodyDataData {
	s.PeriodType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalCatalogTableName(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalCatalogTableName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalColumnDataType(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalColumnDataType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalColumnDesc(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalColumnDesc = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalColumnExist(v bool) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalColumnExist = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalColumnName(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalColumnName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableDesc(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableDesc = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableExist(v bool) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableExist = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableGuid(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableGuid = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableLifeCycle(v int32) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableLifeCycle = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableName(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableNodeId(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableNodeId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableOwnerName(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetPhysicalTableUpdateFrequency(v string) *ListDerivedIndexResponseBodyDataData {
	s.PhysicalTableUpdateFrequency = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetProject(v *ListDerivedIndexResponseBodyDataDataProject) *ListDerivedIndexResponseBodyDataData {
	s.Project = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetServitizationStatus(v int32) *ListDerivedIndexResponseBodyDataData {
	s.ServitizationStatus = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetSourceMetrics(v map[string]*string) *ListDerivedIndexResponseBodyDataData {
	s.SourceMetrics = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetStatPeriod(v *ListDerivedIndexResponseBodyDataDataStatPeriod) *ListDerivedIndexResponseBodyDataData {
	s.StatPeriod = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetStatus(v int32) *ListDerivedIndexResponseBodyDataData {
	s.Status = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetTenantId(v int64) *ListDerivedIndexResponseBodyDataData {
	s.TenantId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetUnitId(v int64) *ListDerivedIndexResponseBodyDataData {
	s.UnitId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetUnitName(v string) *ListDerivedIndexResponseBodyDataData {
	s.UnitName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetUnitSummaryId(v int64) *ListDerivedIndexResponseBodyDataData {
	s.UnitSummaryId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetUnitSummaryName(v string) *ListDerivedIndexResponseBodyDataData {
	s.UnitSummaryName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) SetUnitType(v int64) *ListDerivedIndexResponseBodyDataData {
	s.UnitType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataData) Validate() error {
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

type ListDerivedIndexResponseBodyDataDataCatalogDTOS struct {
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
	// The identifier of the business unit to which the record belongs. It can be used to limit the scope of list queries.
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the metric catalog. To display the Chinese name, read Cn.
	//
	// example:
	//
	// payment
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user identifier of the O&M owner responsible for daily operations and maintenance.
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
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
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
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s ListDerivedIndexResponseBodyDataDataCatalogDTOS) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataCatalogDTOS) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetCn() *string {
	return s.Cn
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetDes() *string {
	return s.Des
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetId() *int64 {
	return s.Id
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetName() *string {
	return s.Name
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetOwner() *string {
	return s.Owner
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetBizOwner(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.BizOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetBizOwnerName(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.BizOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetBizUnitId(v int64) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.BizUnitId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetCn(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.Cn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetDataOwner(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.DataOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetDataOwnerName(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.DataOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetDes(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.Des = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetGmtCreate(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.GmtCreate = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetGmtModified(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.GmtModified = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetId(v int64) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.Id = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetLastModifier(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.LastModifier = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetLastModifierName(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.LastModifierName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetName(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.Name = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetOpsOwner(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.OpsOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetOpsOwnerName(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.OpsOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetOwner(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.Owner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetOwnerName(v string) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.OwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) SetTenantId(v int64) *ListDerivedIndexResponseBodyDataDataCatalogDTOS {
	s.TenantId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataCatalogDTOS) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexResponseBodyDataDataDataDomain struct {
	// The English abbreviation of the data domain configuration. It can be used to identify the data domain part in the naming.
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
	// The identifier of the business unit to which the record belongs. It can be used to limit the scope of list queries.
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
	// The description of the data domain, which records its business meaning or usage instructions. This field can be left empty.
	//
	// example:
	//
	// Transaction description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The full Chinese path of the data domain, including the names of its parent data domains.
	//
	// example:
	//
	// 交易/支付
	FullCn *string `json:"FullCn,omitempty" xml:"FullCn,omitempty"`
	// The full English path of the data domain, including the names of its parent data domains.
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The English name of the data domain. To display the Chinese name, use the Cn field.
	//
	// example:
	//
	// c21c3ac0a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user identifier of the O&M owner responsible for daily operations and maintenance.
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
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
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
	// The ID of the direct parent data domain when building the data domain hierarchy. Top-level data domains may not have a parent.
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

func (s ListDerivedIndexResponseBodyDataDataDataDomain) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataDataDomain) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetCn() *string {
	return s.Cn
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetDes() *string {
	return s.Des
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetFullCn() *string {
	return s.FullCn
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetFullName() *string {
	return s.FullName
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetId() *int64 {
	return s.Id
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetName() *string {
	return s.Name
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetOwner() *string {
	return s.Owner
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetParentDataDomainId() *int64 {
	return s.ParentDataDomainId
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetAbbreviation(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.Abbreviation = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetBizOwner(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.BizOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetBizOwnerName(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.BizOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetBizUnitId(v int64) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.BizUnitId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetCn(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.Cn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetDataOwner(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.DataOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetDataOwnerName(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.DataOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetDes(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.Des = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetFullCn(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.FullCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetFullName(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.FullName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetGmtCreate(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.GmtCreate = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetGmtModified(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.GmtModified = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetId(v int64) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.Id = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetLastModifier(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.LastModifier = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetLastModifierName(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.LastModifierName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetName(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.Name = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetOpsOwner(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.OpsOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetOpsOwnerName(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.OpsOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetOwner(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.Owner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetOwnerName(v string) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.OwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetParentDataDomainId(v int64) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.ParentDataDomainId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) SetTenantId(v int64) *ListDerivedIndexResponseBodyDataDataDataDomain {
	s.TenantId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataDataDomain) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexResponseBodyDataDataParentAtomicIndex struct {
	// The atomic metric that serves as the calculation basis for the derived metric. You can use this value to query GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// The business condition associated with the current logic. It is passed as the Id to GetBizCondition when querying business conditions.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The statistical paths from the current parent metric to each dimension. Roles are required for differentiation only when the same dimension appears multiple times in the granularity.
	DimPaths []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths `json:"DimPaths,omitempty" xml:"DimPaths,omitempty" type:"Repeated"`
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndex) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndex) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) GetDimPaths() []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths {
	return s.DimPaths
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) SetAtomicIndexId(v int64) *ListDerivedIndexResponseBodyDataDataParentAtomicIndex {
	s.AtomicIndexId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) SetBizConditionId(v int64) *ListDerivedIndexResponseBodyDataDataParentAtomicIndex {
	s.BizConditionId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) SetDimPaths(v []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) *ListDerivedIndexResponseBodyDataDataParentAtomicIndex {
	s.DimPaths = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndex) Validate() error {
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

type ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths struct {
	// The display name of the destination dimension for the current statistical path.
	//
	// example:
	//
	// Buyer dimension
	DimCn *string `json:"DimCn,omitempty" xml:"DimCn,omitempty"`
	// The identifier of the dimension table associated with the path. It is used as the ModelId when querying GetDimTable.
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
	// Differentiates each reference when the same dimension is repeatedly referenced within the same granularity. It must be specified in this case. It is usually left empty in other scenarios.
	//
	// example:
	//
	// buyer
	RoleForIndex *string `json:"RoleForIndex,omitempty" xml:"RoleForIndex,omitempty"`
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) GetDimCn() *string {
	return s.DimCn
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) GetDimId() *int64 {
	return s.DimId
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) GetDimName() *string {
	return s.DimName
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) GetPath() *string {
	return s.Path
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) GetRoleForIndex() *string {
	return s.RoleForIndex
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) SetDimCn(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths {
	s.DimCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) SetDimId(v int64) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths {
	s.DimId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) SetDimName(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths {
	s.DimName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) SetPath(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths {
	s.Path = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) SetRoleForIndex(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths {
	s.RoleForIndex = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexDimPaths) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexResponseBodyDataDataParentAtomicIndexes struct {
	// The atomic metric that serves as the calculation basis for the derived metric. You can use this value to query GetAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// The business condition associated with the current logic. It is passed as the Id to GetBizCondition when querying business conditions.
	//
	// example:
	//
	// 223535
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The statistical paths from the current parent metric to each dimension. Roles are required for differentiation only when the same dimension appears multiple times in the granularity.
	DimPaths []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths `json:"DimPaths,omitempty" xml:"DimPaths,omitempty" type:"Repeated"`
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) GetDimPaths() []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths {
	return s.DimPaths
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) SetAtomicIndexId(v int64) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes {
	s.AtomicIndexId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) SetBizConditionId(v int64) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes {
	s.BizConditionId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) SetDimPaths(v []*ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes {
	s.DimPaths = v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexes) Validate() error {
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

type ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths struct {
	// The display name of the destination dimension for the current statistical path.
	//
	// example:
	//
	// Buyer dimension
	DimCn *string `json:"DimCn,omitempty" xml:"DimCn,omitempty"`
	// The identifier of the dimension table associated with the path. It is used as the ModelId when querying GetDimTable.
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
	// Differentiates each reference when the same dimension is repeatedly referenced within the same granularity. It must be specified in this case. It is usually left empty in other scenarios.
	//
	// example:
	//
	// buyer
	RoleForIndex *string `json:"RoleForIndex,omitempty" xml:"RoleForIndex,omitempty"`
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) GetDimCn() *string {
	return s.DimCn
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) GetDimId() *int64 {
	return s.DimId
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) GetDimName() *string {
	return s.DimName
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) GetPath() *string {
	return s.Path
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) GetRoleForIndex() *string {
	return s.RoleForIndex
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) SetDimCn(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths {
	s.DimCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) SetDimId(v int64) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths {
	s.DimId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) SetDimName(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths {
	s.DimName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) SetPath(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths {
	s.Path = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) SetRoleForIndex(v string) *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths {
	s.RoleForIndex = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataParentAtomicIndexesDimPaths) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexResponseBodyDataDataPartitions struct {
	// The identifier of the partition field in the corresponding materialized field or aggregate table attribute.
	//
	// example:
	//
	// 223398
	AttributeId *int64 `json:"AttributeId,omitempty" xml:"AttributeId,omitempty"`
	// The meaning of the logical partition field for display purposes.
	//
	// example:
	//
	// Business date
	PartitionCn *string `json:"PartitionCn,omitempty" xml:"PartitionCn,omitempty"`
	// The data type of the partition column in the corresponding physical table.
	//
	// example:
	//
	// STRING
	PartitionColumnDataType *string `json:"PartitionColumnDataType,omitempty" xml:"PartitionColumnDataType,omitempty"`
	// The remark of the partition column recorded in the physical table.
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
	// Applicable only to time partitions. Valid values:
	//
	// - 1: Daily partition.
	//
	// - 2: Hourly partition.
	//
	// - 3: Minute partition.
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

func (s ListDerivedIndexResponseBodyDataDataPartitions) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataPartitions) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetAttributeId() *int64 {
	return s.AttributeId
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionCn() *string {
	return s.PartitionCn
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionColumnDataType() *string {
	return s.PartitionColumnDataType
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionColumnDesc() *string {
	return s.PartitionColumnDesc
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionColumnName() *string {
	return s.PartitionColumnName
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionDataType() *string {
	return s.PartitionDataType
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionFormat() *string {
	return s.PartitionFormat
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionName() *string {
	return s.PartitionName
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPartitionType() *int32 {
	return s.PartitionType
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) GetPhysicalColumnExist() *bool {
	return s.PhysicalColumnExist
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetAttributeId(v int64) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.AttributeId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionCn(v string) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionColumnDataType(v string) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionColumnDataType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionColumnDesc(v string) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionColumnDesc = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionColumnName(v string) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionColumnName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionDataType(v string) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionDataType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionFormat(v string) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionFormat = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionName(v string) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPartitionType(v int32) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PartitionType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) SetPhysicalColumnExist(v bool) *ListDerivedIndexResponseBodyDataDataPartitions {
	s.PhysicalColumnExist = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPartitions) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexResponseBodyDataDataPathList struct {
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
	// The user identifier of the business owner responsible for the business definition.
	//
	// example:
	//
	// 10002
	BizOwner *string `json:"BizOwner,omitempty" xml:"BizOwner,omitempty"`
	// The Chinese name used to display the statistical path in the user interface. For the corresponding English name, refer to Name.
	//
	// example:
	//
	// 支付到客户
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The user identifier of the data owner responsible for data management.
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
	// The user identifier of the user who last modified this record.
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
	// The user identifier of the O&M owner responsible for daily operations and maintenance.
	//
	// example:
	//
	// 10004
	OpsOwner *string `json:"OpsOwner,omitempty" xml:"OpsOwner,omitempty"`
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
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
	// A metric submitted in the development environment must still be published separately to the production environment.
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
}

func (s ListDerivedIndexResponseBodyDataDataPathList) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataPathList) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetAtomIndexId() *int64 {
	return s.AtomIndexId
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetBizObjectCn() *string {
	return s.BizObjectCn
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetBizObjectName() *string {
	return s.BizObjectName
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetCn() *string {
	return s.Cn
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetDerivedIndexId() *int64 {
	return s.DerivedIndexId
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetDes() *string {
	return s.Des
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetDimensionId() *int64 {
	return s.DimensionId
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetId() *int64 {
	return s.Id
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetName() *string {
	return s.Name
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetOwner() *string {
	return s.Owner
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetRoleCn() *string {
	return s.RoleCn
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetRoleName() *string {
	return s.RoleName
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetStatus() *int32 {
	return s.Status
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetAtomIndexId(v int64) *ListDerivedIndexResponseBodyDataDataPathList {
	s.AtomIndexId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetBizObjectCn(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.BizObjectCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetBizObjectName(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.BizObjectName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetBizOwner(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.BizOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetCn(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.Cn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetDataOwner(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.DataOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetDerivedIndexId(v int64) *ListDerivedIndexResponseBodyDataDataPathList {
	s.DerivedIndexId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetDes(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.Des = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetDimensionId(v int64) *ListDerivedIndexResponseBodyDataDataPathList {
	s.DimensionId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetGmtCreate(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.GmtCreate = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetGmtModified(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.GmtModified = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetId(v int64) *ListDerivedIndexResponseBodyDataDataPathList {
	s.Id = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetLastModifier(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.LastModifier = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetName(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.Name = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetOpsOwner(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.OpsOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetOwner(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.Owner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetRoleCn(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.RoleCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetRoleName(v string) *ListDerivedIndexResponseBodyDataDataPathList {
	s.RoleName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetStatus(v int32) *ListDerivedIndexResponseBodyDataDataPathList {
	s.Status = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) SetTenantId(v int64) *ListDerivedIndexResponseBodyDataDataPathList {
	s.TenantId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataPathList) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexResponseBodyDataDataProject struct {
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
	// The Chinese name of the business unit, which is used for display purposes. Use BizUnitId for queries.
	//
	// example:
	//
	// 交易
	BizUnitCn *string `json:"BizUnitCn,omitempty" xml:"BizUnitCn,omitempty"`
	// The identifier of the business unit to which the record belongs. It can be used to limit the scope of list queries.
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
	// The Chinese name of the project, which is used for display in the console. For the English name, see Name.
	//
	// example:
	//
	// 开发项目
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
	// The ID of the data source used by the project.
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
	// The description of the project, which records the business meaning or usage instructions. This field can be empty if not specified.
	//
	// example:
	//
	// Development project description
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The project environment. A value of DEV indicates a development environment, and a value of PROD indicates a production environment or a basic project.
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
	// The ID of the project to which the derived metric belongs. Pass this value to ProjectId when you call GetDerivedIndex.
	//
	// example:
	//
	// 7308813864180736
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether the current project uses the shared computing project configuration.
	//
	// example:
	//
	// false
	IsShareComputerProject *bool `json:"IsShareComputerProject,omitempty" xml:"IsShareComputerProject,omitempty"`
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The project mode. A value of BASIC indicates a basic project, and a value of DEV_PROD indicates a project with isolated development and production environments.
	//
	// example:
	//
	// DEV_PROD
	ModeEnum *string `json:"ModeEnum,omitempty" xml:"ModeEnum,omitempty"`
	// The English name of the project. To display the Chinese name, read the Cn field.
	//
	// example:
	//
	// odps_project_dev
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The namespace tag used to distinguish the namespace used by the project.
	//
	// example:
	//
	// dev
	NameSpaceTag *string `json:"NameSpaceTag,omitempty" xml:"NameSpaceTag,omitempty"`
	// The user identifier of the O&M owner responsible for daily operations and maintenance.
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
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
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
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s ListDerivedIndexResponseBodyDataDataProject) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataProject) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetBizUnitCn() *string {
	return s.BizUnitCn
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetCn() *string {
	return s.Cn
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetDataSourceId() *int64 {
	return s.DataSourceId
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetDataSourceName() *string {
	return s.DataSourceName
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetDes() *string {
	return s.Des
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetEnv() *string {
	return s.Env
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetId() *int64 {
	return s.Id
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetIsShareComputerProject() *bool {
	return s.IsShareComputerProject
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetModeEnum() *string {
	return s.ModeEnum
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetName() *string {
	return s.Name
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetNameSpaceTag() *string {
	return s.NameSpaceTag
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetOwner() *string {
	return s.Owner
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataProject) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetBizOwner(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.BizOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetBizOwnerName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.BizOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetBizUnitCn(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.BizUnitCn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetBizUnitId(v int64) *ListDerivedIndexResponseBodyDataDataProject {
	s.BizUnitId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetBizUnitName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.BizUnitName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetCn(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.Cn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetDataOwner(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.DataOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetDataOwnerName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.DataOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetDataSourceId(v int64) *ListDerivedIndexResponseBodyDataDataProject {
	s.DataSourceId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetDataSourceName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.DataSourceName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetDes(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.Des = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetEnv(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.Env = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetGmtCreate(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.GmtCreate = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetGmtModified(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.GmtModified = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetId(v int64) *ListDerivedIndexResponseBodyDataDataProject {
	s.Id = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetIsShareComputerProject(v bool) *ListDerivedIndexResponseBodyDataDataProject {
	s.IsShareComputerProject = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetLastModifier(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.LastModifier = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetLastModifierName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.LastModifierName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetModeEnum(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.ModeEnum = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.Name = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetNameSpaceTag(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.NameSpaceTag = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetOpsOwner(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.OpsOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetOpsOwnerName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.OpsOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetOwner(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.Owner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetOwnerName(v string) *ListDerivedIndexResponseBodyDataDataProject {
	s.OwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) SetTenantId(v int64) *ListDerivedIndexResponseBodyDataDataProject {
	s.TenantId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataProject) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexResponseBodyDataDataStatPeriod struct {
	// The abbreviation used to identify the statistical window, such as 1d for the last day. Use the period ID for filtering.
	//
	// example:
	//
	// 1d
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
	// The Chinese name of the statistical period, which is used for display in the console. For the English name, see Name.
	//
	// example:
	//
	// 最近1天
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
	// The business meaning or usage instructions of the statistical period. This field can be empty if not specified.
	//
	// example:
	//
	// Description of the last 1 day
	Des *string `json:"Des,omitempty" xml:"Des,omitempty"`
	// The end time of the specified time range, in the yyyy-MM-dd HH:mm:ss format. To use an expression, see PeriodEnd.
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
	// The identifier of the statistical period. When you filter by statistical period, convert this value to a string and add it to the StatPeriod array.
	//
	// example:
	//
	// 120023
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
	// Sample user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// Specifies whether a period expression is configured. If the value is true, view the calculation expression of the time window by using PeriodStart and PeriodEnd.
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
	// The user identifier of the O&M owner responsible for daily operations and maintenance.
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
	// The user identifier of the current owner. This may differ from the creator after personnel changes.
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
	// The calculation period type. Valid values:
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
	// The start time of the specified time range, in the yyyy-MM-dd HH:mm:ss format. To use an expression, see PeriodStart.
	//
	// example:
	//
	// 2026-12-18 00:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The identifier of the tenant to which this record belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s ListDerivedIndexResponseBodyDataDataStatPeriod) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponseBodyDataDataStatPeriod) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetBizOwner() *string {
	return s.BizOwner
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetBizOwnerName() *string {
	return s.BizOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetCn() *string {
	return s.Cn
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetDataOwner() *string {
	return s.DataOwner
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetDataOwnerName() *string {
	return s.DataOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetDes() *string {
	return s.Des
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetEndTime() *string {
	return s.EndTime
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetId() *int64 {
	return s.Id
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetLogicSwitch() *bool {
	return s.LogicSwitch
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetName() *string {
	return s.Name
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetOpsOwner() *string {
	return s.OpsOwner
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetOpsOwnerName() *string {
	return s.OpsOwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetOwner() *string {
	return s.Owner
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetOwnerName() *string {
	return s.OwnerName
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetPeriodEnd() *string {
	return s.PeriodEnd
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetPeriodStart() *string {
	return s.PeriodStart
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetPeriodType() *int32 {
	return s.PeriodType
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetStartTime() *string {
	return s.StartTime
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetAbbreviation(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.Abbreviation = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetBizOwner(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.BizOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetBizOwnerName(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.BizOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetCn(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.Cn = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetDataOwner(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.DataOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetDataOwnerName(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.DataOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetDes(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.Des = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetEndTime(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.EndTime = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetGmtCreate(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.GmtCreate = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetGmtModified(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.GmtModified = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetId(v int64) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.Id = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetLastModifier(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.LastModifier = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetLastModifierName(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.LastModifierName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetLogicSwitch(v bool) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.LogicSwitch = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetName(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.Name = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetOpsOwner(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.OpsOwner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetOpsOwnerName(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.OpsOwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetOwner(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.Owner = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetOwnerName(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.OwnerName = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetPeriodEnd(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.PeriodEnd = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetPeriodStart(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.PeriodStart = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetPeriodType(v int32) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.PeriodType = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetStartTime(v string) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.StartTime = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) SetTenantId(v int64) *ListDerivedIndexResponseBodyDataDataStatPeriod {
	s.TenantId = &v
	return s
}

func (s *ListDerivedIndexResponseBodyDataDataStatPeriod) Validate() error {
	return dara.Validate(s)
}
