// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *PreviewTableResponseBodyData) *PreviewTableResponseBody
	GetData() *PreviewTableResponseBodyData
	SetErrorCode(v string) *PreviewTableResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *PreviewTableResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *PreviewTableResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *PreviewTableResponseBody
	GetRequestId() *string
}

type PreviewTableResponseBody struct {
	// The table preview result, including the table name, column definitions, and data rows.
	Data *PreviewTableResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// projectName cannot be empty
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code returned for an error response. An example is a parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use this ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s PreviewTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PreviewTableResponseBody) GoString() string {
	return s.String()
}

func (s *PreviewTableResponseBody) GetData() *PreviewTableResponseBodyData {
	return s.Data
}

func (s *PreviewTableResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *PreviewTableResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *PreviewTableResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *PreviewTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PreviewTableResponseBody) SetData(v *PreviewTableResponseBodyData) *PreviewTableResponseBody {
	s.Data = v
	return s
}

func (s *PreviewTableResponseBody) SetErrorCode(v string) *PreviewTableResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *PreviewTableResponseBody) SetErrorMsg(v string) *PreviewTableResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *PreviewTableResponseBody) SetHttpCode(v int32) *PreviewTableResponseBody {
	s.HttpCode = &v
	return s
}

func (s *PreviewTableResponseBody) SetRequestId(v string) *PreviewTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *PreviewTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PreviewTableResponseBodyData struct {
	// The name of the target table.
	//
	// example:
	//
	// example_table
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The data rows returned for this preview.
	Rows []*PreviewTableResponseBodyDataRows `json:"rows,omitempty" xml:"rows,omitempty" type:"Repeated"`
	// The column definitions returned in the order they appear in the table.
	TableColumnInfo []*PreviewTableResponseBodyDataTableColumnInfo `json:"tableColumnInfo,omitempty" xml:"tableColumnInfo,omitempty" type:"Repeated"`
}

func (s PreviewTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s PreviewTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *PreviewTableResponseBodyData) GetName() *string {
	return s.Name
}

func (s *PreviewTableResponseBodyData) GetRows() []*PreviewTableResponseBodyDataRows {
	return s.Rows
}

func (s *PreviewTableResponseBodyData) GetTableColumnInfo() []*PreviewTableResponseBodyDataTableColumnInfo {
	return s.TableColumnInfo
}

func (s *PreviewTableResponseBodyData) SetName(v string) *PreviewTableResponseBodyData {
	s.Name = &v
	return s
}

func (s *PreviewTableResponseBodyData) SetRows(v []*PreviewTableResponseBodyDataRows) *PreviewTableResponseBodyData {
	s.Rows = v
	return s
}

func (s *PreviewTableResponseBodyData) SetTableColumnInfo(v []*PreviewTableResponseBodyDataTableColumnInfo) *PreviewTableResponseBodyData {
	s.TableColumnInfo = v
	return s
}

func (s *PreviewTableResponseBodyData) Validate() error {
	if s.Rows != nil {
		for _, item := range s.Rows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TableColumnInfo != nil {
		for _, item := range s.TableColumnInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type PreviewTableResponseBodyDataRows struct {
	// The values in the current row arranged in column order.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s PreviewTableResponseBodyDataRows) String() string {
	return dara.Prettify(s)
}

func (s PreviewTableResponseBodyDataRows) GoString() string {
	return s.String()
}

func (s *PreviewTableResponseBodyDataRows) GetValues() []*string {
	return s.Values
}

func (s *PreviewTableResponseBodyDataRows) SetValues(v []*string) *PreviewTableResponseBodyDataRows {
	s.Values = v
	return s
}

func (s *PreviewTableResponseBodyDataRows) Validate() error {
	return dara.Validate(s)
}

type PreviewTableResponseBodyDataTableColumnInfo struct {
	// The comment of the column.
	//
	// example:
	//
	// City name
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The data security label of the column.
	//
	// example:
	//
	// 0
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The name of the column.
	//
	// example:
	//
	// city
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The data type of the column.
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s PreviewTableResponseBodyDataTableColumnInfo) String() string {
	return dara.Prettify(s)
}

func (s PreviewTableResponseBodyDataTableColumnInfo) GoString() string {
	return s.String()
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) GetComment() *string {
	return s.Comment
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) GetLabel() *string {
	return s.Label
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) GetName() *string {
	return s.Name
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) GetType() *string {
	return s.Type
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) SetComment(v string) *PreviewTableResponseBodyDataTableColumnInfo {
	s.Comment = &v
	return s
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) SetLabel(v string) *PreviewTableResponseBodyDataTableColumnInfo {
	s.Label = &v
	return s
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) SetName(v string) *PreviewTableResponseBodyDataTableColumnInfo {
	s.Name = &v
	return s
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) SetType(v string) *PreviewTableResponseBodyDataTableColumnInfo {
	s.Type = &v
	return s
}

func (s *PreviewTableResponseBodyDataTableColumnInfo) Validate() error {
	return dara.Validate(s)
}
