// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardExecutionResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetColumns(v []*GetDashboardExecutionResultResponseBodyColumns) *GetDashboardExecutionResultResponseBody
	GetColumns() []*GetDashboardExecutionResultResponseBodyColumns
	SetNextToken(v string) *GetDashboardExecutionResultResponseBody
	GetNextToken() *string
	SetRequestId(v string) *GetDashboardExecutionResultResponseBody
	GetRequestId() *string
	SetRows(v string) *GetDashboardExecutionResultResponseBody
	GetRows() *string
	SetTotalCount(v int64) *GetDashboardExecutionResultResponseBody
	GetTotalCount() *int64
}

type GetDashboardExecutionResultResponseBody struct {
	// The ordered array of column metadata for the result set, including `Name`, `Type`, and `Nullable`. The order matches the cell order in each row of `Rows`.
	//
	// example:
	//
	// [{"Name":"dt","Type":"DATE","Nullable":false},{"Name":"revenue","Type":"DECIMAL","Nullable":false}]
	Columns []*GetDashboardExecutionResultResponseBodyColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The opaque pagination token for the next page. This parameter is empty or not returned when all rows have been read.
	//
	// example:
	//
	// eyJrIjoicmVzdWx0In0.0123456789abcdef012345
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique identity of the request, used for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The serialized two-dimensional JSON array string of the result rows for the current page. Each cell is a string, number, Boolean, or `null`. `DECIMAL` values are uniformly output as strings.
	//
	// example:
	//
	// [["2026-11-19","128450.5"],["2026-11-20","135210.0"]]
	Rows *string `json:"Rows,omitempty" xml:"Rows,omitempty"`
	// The total number of rows in the result set for this query.
	//
	// example:
	//
	// 2
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetDashboardExecutionResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionResultResponseBody) GetColumns() []*GetDashboardExecutionResultResponseBodyColumns {
	return s.Columns
}

func (s *GetDashboardExecutionResultResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *GetDashboardExecutionResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDashboardExecutionResultResponseBody) GetRows() *string {
	return s.Rows
}

func (s *GetDashboardExecutionResultResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetDashboardExecutionResultResponseBody) SetColumns(v []*GetDashboardExecutionResultResponseBodyColumns) *GetDashboardExecutionResultResponseBody {
	s.Columns = v
	return s
}

func (s *GetDashboardExecutionResultResponseBody) SetNextToken(v string) *GetDashboardExecutionResultResponseBody {
	s.NextToken = &v
	return s
}

func (s *GetDashboardExecutionResultResponseBody) SetRequestId(v string) *GetDashboardExecutionResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDashboardExecutionResultResponseBody) SetRows(v string) *GetDashboardExecutionResultResponseBody {
	s.Rows = &v
	return s
}

func (s *GetDashboardExecutionResultResponseBody) SetTotalCount(v int64) *GetDashboardExecutionResultResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetDashboardExecutionResultResponseBody) Validate() error {
	if s.Columns != nil {
		for _, item := range s.Columns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDashboardExecutionResultResponseBodyColumns struct {
	// The name of the query result column.
	//
	// example:
	//
	// revenue
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether the cells in this column can be `null`.
	//
	// example:
	//
	// false
	Nullable *bool `json:"Nullable,omitempty" xml:"Nullable,omitempty"`
	// The physical type of the column. Valid values: `STRING`, `INTEGER`, `DECIMAL`, `BOOLEAN`, `DATE`, and `DATETIME`.
	//
	// example:
	//
	// DECIMAL
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetDashboardExecutionResultResponseBodyColumns) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionResultResponseBodyColumns) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionResultResponseBodyColumns) GetName() *string {
	return s.Name
}

func (s *GetDashboardExecutionResultResponseBodyColumns) GetNullable() *bool {
	return s.Nullable
}

func (s *GetDashboardExecutionResultResponseBodyColumns) GetType() *string {
	return s.Type
}

func (s *GetDashboardExecutionResultResponseBodyColumns) SetName(v string) *GetDashboardExecutionResultResponseBodyColumns {
	s.Name = &v
	return s
}

func (s *GetDashboardExecutionResultResponseBodyColumns) SetNullable(v bool) *GetDashboardExecutionResultResponseBodyColumns {
	s.Nullable = &v
	return s
}

func (s *GetDashboardExecutionResultResponseBodyColumns) SetType(v string) *GetDashboardExecutionResultResponseBodyColumns {
	s.Type = &v
	return s
}

func (s *GetDashboardExecutionResultResponseBodyColumns) Validate() error {
	return dara.Validate(s)
}
