// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoMvDetailResponseBodyData) *GetAutoMvDetailResponseBody
	GetData() *GetAutoMvDetailResponseBodyData
	SetErrorCode(v string) *GetAutoMvDetailResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoMvDetailResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoMvDetailResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoMvDetailResponseBody
	GetRequestId() *string
}

type GetAutoMvDetailResponseBody struct {
	// The latest details of the specified automatic materialized view.
	Data *GetAutoMvDetailResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAutoMvDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvDetailResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoMvDetailResponseBody) GetData() *GetAutoMvDetailResponseBodyData {
	return s.Data
}

func (s *GetAutoMvDetailResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoMvDetailResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoMvDetailResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoMvDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoMvDetailResponseBody) SetData(v *GetAutoMvDetailResponseBodyData) *GetAutoMvDetailResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoMvDetailResponseBody) SetErrorCode(v string) *GetAutoMvDetailResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoMvDetailResponseBody) SetErrorMsg(v string) *GetAutoMvDetailResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoMvDetailResponseBody) SetHttpCode(v int32) *GetAutoMvDetailResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoMvDetailResponseBody) SetRequestId(v string) *GetAutoMvDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoMvDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoMvDetailResponseBodyData struct {
	// The time when the view was created, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1764547200
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The date of the detail statistics, in the yyyyMMdd format.
	//
	// example:
	//
	// 20260101
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The name of the automatic materialized view.
	//
	// example:
	//
	// mv_sales_daily
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The owner of the automatic materialized view.
	//
	// example:
	//
	// example_owner
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The query statement that defines the automatic materialized view.
	//
	// example:
	//
	// SELECT sales_date, SUM(amount) AS amount FROM sales GROUP BY sales_date
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The number of rows recorded in the view.
	//
	// example:
	//
	// 1024
	RowCount *int64 `json:"rowCount,omitempty" xml:"rowCount,omitempty"`
	// The amount of storage occupied by the view. For the unit, see unit.
	//
	// example:
	//
	// 5
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// The unit of the storage occupied by the view.
	//
	// example:
	//
	// GB
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s GetAutoMvDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoMvDetailResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetAutoMvDetailResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetAutoMvDetailResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetAutoMvDetailResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetAutoMvDetailResponseBodyData) GetQuery() *string {
	return s.Query
}

func (s *GetAutoMvDetailResponseBodyData) GetRowCount() *int64 {
	return s.RowCount
}

func (s *GetAutoMvDetailResponseBodyData) GetSize() *float64 {
	return s.Size
}

func (s *GetAutoMvDetailResponseBodyData) GetUnit() *string {
	return s.Unit
}

func (s *GetAutoMvDetailResponseBodyData) SetCreateTime(v int64) *GetAutoMvDetailResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) SetDate(v string) *GetAutoMvDetailResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) SetName(v string) *GetAutoMvDetailResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) SetOwner(v string) *GetAutoMvDetailResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) SetQuery(v string) *GetAutoMvDetailResponseBodyData {
	s.Query = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) SetRowCount(v int64) *GetAutoMvDetailResponseBodyData {
	s.RowCount = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) SetSize(v float64) *GetAutoMvDetailResponseBodyData {
	s.Size = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) SetUnit(v string) *GetAutoMvDetailResponseBodyData {
	s.Unit = &v
	return s
}

func (s *GetAutoMvDetailResponseBodyData) Validate() error {
	return dara.Validate(s)
}
