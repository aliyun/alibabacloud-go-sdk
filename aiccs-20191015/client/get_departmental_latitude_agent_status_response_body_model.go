// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDepartmentalLatitudeAgentStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetDepartmentalLatitudeAgentStatusResponseBody
	GetCode() *string
	SetData(v *GetDepartmentalLatitudeAgentStatusResponseBodyData) *GetDepartmentalLatitudeAgentStatusResponseBody
	GetData() *GetDepartmentalLatitudeAgentStatusResponseBodyData
	SetMessage(v string) *GetDepartmentalLatitudeAgentStatusResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetDepartmentalLatitudeAgentStatusResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetDepartmentalLatitudeAgentStatusResponseBody
	GetSuccess() *bool
}

type GetDepartmentalLatitudeAgentStatusResponseBody struct {
	// The status code. A value of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The data list.
	Data *GetDepartmentalLatitudeAgentStatusResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message.
	//
	// example:
	//
	// message
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EE338D98-9BD3-4413-B165
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation is successful. Valid values:
	//
	// - **true**: successful.
	//
	// - **false**: failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetDepartmentalLatitudeAgentStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDepartmentalLatitudeAgentStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) GetData() *GetDepartmentalLatitudeAgentStatusResponseBodyData {
	return s.Data
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) SetCode(v string) *GetDepartmentalLatitudeAgentStatusResponseBody {
	s.Code = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) SetData(v *GetDepartmentalLatitudeAgentStatusResponseBodyData) *GetDepartmentalLatitudeAgentStatusResponseBody {
	s.Data = v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) SetMessage(v string) *GetDepartmentalLatitudeAgentStatusResponseBody {
	s.Message = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) SetRequestId(v string) *GetDepartmentalLatitudeAgentStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) SetSuccess(v bool) *GetDepartmentalLatitudeAgentStatusResponseBody {
	s.Success = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDepartmentalLatitudeAgentStatusResponseBodyData struct {
	// The current page number.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 2000
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The data rows formatted as a JSON string of the List<Map> type.
	//
	// example:
	//
	// {"tenant_id":905,"n_resttype_now":0,"tenant_name":"Non-unit Testing BU","n_resttype1_now":0,"department_id":-1,"department_name":-1,"n_resttype98_now":0,"n_online_now":0,"date_id":20210329,"n_resttype3_now":0,"n_resttype5_now":0,"n_busy_now":0,"n_resttype2_now":0,"n_idle_now":0,"n_resttype4_now":0,"n_ack_now":0,"n_resttype99_now":0}
	Rows *string `json:"Rows,omitempty" xml:"Rows,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 4
	TotalNum *int32 `json:"TotalNum,omitempty" xml:"TotalNum,omitempty"`
}

func (s GetDepartmentalLatitudeAgentStatusResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDepartmentalLatitudeAgentStatusResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) GetRows() *string {
	return s.Rows
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) GetTotalNum() *int32 {
	return s.TotalNum
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) SetPageNum(v int32) *GetDepartmentalLatitudeAgentStatusResponseBodyData {
	s.PageNum = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) SetPageSize(v int32) *GetDepartmentalLatitudeAgentStatusResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) SetRows(v string) *GetDepartmentalLatitudeAgentStatusResponseBodyData {
	s.Rows = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) SetTotalNum(v int32) *GetDepartmentalLatitudeAgentStatusResponseBodyData {
	s.TotalNum = &v
	return s
}

func (s *GetDepartmentalLatitudeAgentStatusResponseBodyData) Validate() error {
	return dara.Validate(s)
}
