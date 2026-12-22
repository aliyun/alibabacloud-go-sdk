// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSummaryTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListSummaryTablesResponseBody
	GetCode() *string
	SetData(v *ListSummaryTablesResponseBodyData) *ListSummaryTablesResponseBody
	GetData() *ListSummaryTablesResponseBodyData
	SetHttpStatusCode(v int32) *ListSummaryTablesResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListSummaryTablesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListSummaryTablesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListSummaryTablesResponseBody
	GetSuccess() *bool
}

type ListSummaryTablesResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated results returned based on the filter conditions, including TotalCount and Items on the current page.
	Data *ListSummaryTablesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, use Code and RequestId to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListSummaryTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSummaryTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSummaryTablesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListSummaryTablesResponseBody) GetData() *ListSummaryTablesResponseBodyData {
	return s.Data
}

func (s *ListSummaryTablesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListSummaryTablesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListSummaryTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSummaryTablesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListSummaryTablesResponseBody) SetCode(v string) *ListSummaryTablesResponseBody {
	s.Code = &v
	return s
}

func (s *ListSummaryTablesResponseBody) SetData(v *ListSummaryTablesResponseBodyData) *ListSummaryTablesResponseBody {
	s.Data = v
	return s
}

func (s *ListSummaryTablesResponseBody) SetHttpStatusCode(v int32) *ListSummaryTablesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListSummaryTablesResponseBody) SetMessage(v string) *ListSummaryTablesResponseBody {
	s.Message = &v
	return s
}

func (s *ListSummaryTablesResponseBody) SetRequestId(v string) *ListSummaryTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSummaryTablesResponseBody) SetSuccess(v bool) *ListSummaryTablesResponseBody {
	s.Success = &v
	return s
}

func (s *ListSummaryTablesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSummaryTablesResponseBodyData struct {
	// The list of aggregate tables on the current page. An empty array is returned if no matching records are found or the last page is exceeded.
	Items []*ListSummaryTablesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The total number of entries that meet the filter conditions. You can stop pagination when the number of retrieved entries reaches this value.
	//
	// example:
	//
	// 3
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListSummaryTablesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSummaryTablesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSummaryTablesResponseBodyData) GetItems() []*ListSummaryTablesResponseBodyDataItems {
	return s.Items
}

func (s *ListSummaryTablesResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListSummaryTablesResponseBodyData) SetItems(v []*ListSummaryTablesResponseBodyDataItems) *ListSummaryTablesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListSummaryTablesResponseBodyData) SetTotalCount(v int32) *ListSummaryTablesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListSummaryTablesResponseBodyData) Validate() error {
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

type ListSummaryTablesResponseBodyDataItems struct {
	// The ID of the business unit to which the aggregate table belongs. Use this value when querying GetSummaryTable.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The development status of the aggregate table. Valid values: DRAFT (draft), DEVELOPING (developing), and SUBMITTED (submitted).
	//
	// example:
	//
	// SUBMITTED
	DevStatus *string `json:"DevStatus,omitempty" xml:"DevStatus,omitempty"`
	// The Chinese name of the aggregate table.
	//
	// example:
	//
	// 联调对象c21c3ac0an_天_汇总表_天
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The statistical granularity ID. It can be used to identify aggregate tables of the same granularity, but cannot be used as a ModelId.
	//
	// example:
	//
	// 223551
	GranularityId *int64 `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// The aggregate table ID. You can use it with BizUnitId and Env to query details, and use it with ProjectId to take the table offline or delete it.
	//
	// example:
	//
	// 223553
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the aggregate table.
	//
	// example:
	//
	// dws_c21c3ac0aon
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The time granularity of the aggregate table. Valid values: DAY (day), HOUR (hour), and MINUTE (minute).
	//
	// example:
	//
	// DAY
	PeriodType *string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// The ID of the project to which the aggregate table belongs. Use this value when calling OfflineSummaryTable, DeleteSummaryTable, and subsequent GetModelAsyncResult.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListSummaryTablesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListSummaryTablesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListSummaryTablesResponseBodyDataItems) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListSummaryTablesResponseBodyDataItems) GetDevStatus() *string {
	return s.DevStatus
}

func (s *ListSummaryTablesResponseBodyDataItems) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListSummaryTablesResponseBodyDataItems) GetGranularityId() *int64 {
	return s.GranularityId
}

func (s *ListSummaryTablesResponseBodyDataItems) GetModelId() *int64 {
	return s.ModelId
}

func (s *ListSummaryTablesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListSummaryTablesResponseBodyDataItems) GetPeriodType() *string {
	return s.PeriodType
}

func (s *ListSummaryTablesResponseBodyDataItems) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListSummaryTablesResponseBodyDataItems) SetBizUnitId(v int64) *ListSummaryTablesResponseBodyDataItems {
	s.BizUnitId = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) SetDevStatus(v string) *ListSummaryTablesResponseBodyDataItems {
	s.DevStatus = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) SetDisplayName(v string) *ListSummaryTablesResponseBodyDataItems {
	s.DisplayName = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) SetGranularityId(v int64) *ListSummaryTablesResponseBodyDataItems {
	s.GranularityId = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) SetModelId(v int64) *ListSummaryTablesResponseBodyDataItems {
	s.ModelId = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) SetName(v string) *ListSummaryTablesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) SetPeriodType(v string) *ListSummaryTablesResponseBodyDataItems {
	s.PeriodType = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) SetProjectId(v int64) *ListSummaryTablesResponseBodyDataItems {
	s.ProjectId = &v
	return s
}

func (s *ListSummaryTablesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
