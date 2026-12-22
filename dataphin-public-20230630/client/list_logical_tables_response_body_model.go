// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLogicalTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListLogicalTablesResponseBody
	GetCode() *string
	SetData(v *ListLogicalTablesResponseBodyData) *ListLogicalTablesResponseBody
	GetData() *ListLogicalTablesResponseBodyData
	SetHttpStatusCode(v int32) *ListLogicalTablesResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListLogicalTablesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListLogicalTablesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListLogicalTablesResponseBody
	GetSuccess() *bool
}

type ListLogicalTablesResponseBody struct {
	// The result code of the request. If the request fails, use it together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated results returned based on the filter conditions, including TotalCount and Items on the current page.
	Data *ListLogicalTablesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, use it together with Code and RequestId to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListLogicalTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLogicalTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ListLogicalTablesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListLogicalTablesResponseBody) GetData() *ListLogicalTablesResponseBodyData {
	return s.Data
}

func (s *ListLogicalTablesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListLogicalTablesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListLogicalTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLogicalTablesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListLogicalTablesResponseBody) SetCode(v string) *ListLogicalTablesResponseBody {
	s.Code = &v
	return s
}

func (s *ListLogicalTablesResponseBody) SetData(v *ListLogicalTablesResponseBodyData) *ListLogicalTablesResponseBody {
	s.Data = v
	return s
}

func (s *ListLogicalTablesResponseBody) SetHttpStatusCode(v int32) *ListLogicalTablesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListLogicalTablesResponseBody) SetMessage(v string) *ListLogicalTablesResponseBody {
	s.Message = &v
	return s
}

func (s *ListLogicalTablesResponseBody) SetRequestId(v string) *ListLogicalTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLogicalTablesResponseBody) SetSuccess(v bool) *ListLogicalTablesResponseBody {
	s.Success = &v
	return s
}

func (s *ListLogicalTablesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListLogicalTablesResponseBodyData struct {
	// The list of logical tables on the current page. An empty array is returned if no matching records are found or the last page is exceeded.
	Items []*ListLogicalTablesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The total number of entries that meet the filter conditions. You can stop paging when the number of retrieved entries reaches this value.
	//
	// example:
	//
	// 4
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListLogicalTablesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListLogicalTablesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListLogicalTablesResponseBodyData) GetItems() []*ListLogicalTablesResponseBodyDataItems {
	return s.Items
}

func (s *ListLogicalTablesResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListLogicalTablesResponseBodyData) SetItems(v []*ListLogicalTablesResponseBodyDataItems) *ListLogicalTablesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListLogicalTablesResponseBodyData) SetTotalCount(v int32) *ListLogicalTablesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListLogicalTablesResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLogicalTablesResponseBodyDataItems struct {
	// The ID of the data domain to which the table belongs. You can add it to Query.DataDomainIds to filter tables in the same data domain.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// The development status of the logical table. Valid values: DRAFT (draft), DEVELOPING (developing), SUBMITTING (submitting), and SUBMITTED (submitted).
	//
	// example:
	//
	// SUBMITTED
	DevStatus *string `json:"DevStatus,omitempty" xml:"DevStatus,omitempty"`
	// The Chinese name of the logical table.
	//
	// example:
	//
	// 联调c21c3ac0an
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The logical table ID. Pass it to the ModelId parameter of GetDimTable or GetFactTable based on TableType.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the logical table.
	//
	// example:
	//
	// dim_c21c3ac0an
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The period type of the logical table. Valid values: DAY (day), HOUR (hour), and MINUTE (minute).
	//
	// example:
	//
	// DAY
	PeriodType *string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// For DIM, valid values are NORMAL_DIM (normal), ENUM_DIM (enumeration), and VIRTUAL_DIM (virtual). For FACT, valid values are TRANSACTION_FACT (transaction), SNAPSHOT_FACT (snapshot), and ACCUMULATING_FACT (accumulating). HIERARCHY_DIM may be returned for historical hierarchy dimensions and cannot be used as a filter value for SubTypes.
	//
	// example:
	//
	// NORMAL_DIM
	SubType *string `json:"SubType,omitempty" xml:"SubType,omitempty"`
	// DIM indicates a dimension table, and FACT indicates a fact table.
	//
	// example:
	//
	// DIM
	TableType *string `json:"TableType,omitempty" xml:"TableType,omitempty"`
}

func (s ListLogicalTablesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListLogicalTablesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListLogicalTablesResponseBodyDataItems) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *ListLogicalTablesResponseBodyDataItems) GetDevStatus() *string {
	return s.DevStatus
}

func (s *ListLogicalTablesResponseBodyDataItems) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListLogicalTablesResponseBodyDataItems) GetModelId() *int64 {
	return s.ModelId
}

func (s *ListLogicalTablesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListLogicalTablesResponseBodyDataItems) GetPeriodType() *string {
	return s.PeriodType
}

func (s *ListLogicalTablesResponseBodyDataItems) GetSubType() *string {
	return s.SubType
}

func (s *ListLogicalTablesResponseBodyDataItems) GetTableType() *string {
	return s.TableType
}

func (s *ListLogicalTablesResponseBodyDataItems) SetDataDomainId(v int64) *ListLogicalTablesResponseBodyDataItems {
	s.DataDomainId = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) SetDevStatus(v string) *ListLogicalTablesResponseBodyDataItems {
	s.DevStatus = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) SetDisplayName(v string) *ListLogicalTablesResponseBodyDataItems {
	s.DisplayName = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) SetModelId(v int64) *ListLogicalTablesResponseBodyDataItems {
	s.ModelId = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) SetName(v string) *ListLogicalTablesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) SetPeriodType(v string) *ListLogicalTablesResponseBodyDataItems {
	s.PeriodType = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) SetSubType(v string) *ListLogicalTablesResponseBodyDataItems {
	s.SubType = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) SetTableType(v string) *ListLogicalTablesResponseBodyDataItems {
	s.TableType = &v
	return s
}

func (s *ListLogicalTablesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
