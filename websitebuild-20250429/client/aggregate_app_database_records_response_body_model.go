// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAppDatabaseRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AggregateAppDatabaseRecordsResponseBody
	GetCode() *string
	SetData(v *AggregateAppDatabaseRecordsResponseBodyData) *AggregateAppDatabaseRecordsResponseBody
	GetData() *AggregateAppDatabaseRecordsResponseBodyData
	SetMessage(v string) *AggregateAppDatabaseRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *AggregateAppDatabaseRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AggregateAppDatabaseRecordsResponseBody
	GetSuccess() *bool
}

type AggregateAppDatabaseRecordsResponseBody struct {
	Code      *string                                      `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      *AggregateAppDatabaseRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                                      `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                      `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                        `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s AggregateAppDatabaseRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AggregateAppDatabaseRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetData() *AggregateAppDatabaseRecordsResponseBodyData {
	return s.Data
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AggregateAppDatabaseRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetCode(v string) *AggregateAppDatabaseRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetData(v *AggregateAppDatabaseRecordsResponseBodyData) *AggregateAppDatabaseRecordsResponseBody {
	s.Data = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetMessage(v string) *AggregateAppDatabaseRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetRequestId(v string) *AggregateAppDatabaseRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) SetSuccess(v bool) *AggregateAppDatabaseRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AggregateAppDatabaseRecordsResponseBodyData struct {
	Rows   []map[string]interface{} `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
	Specs  []map[string]interface{} `json:"Specs,omitempty" xml:"Specs,omitempty" type:"Repeated"`
	Values []interface{}            `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s AggregateAppDatabaseRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s AggregateAppDatabaseRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) GetRows() []map[string]interface{} {
	return s.Rows
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) GetSpecs() []map[string]interface{} {
	return s.Specs
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) GetValues() []interface{} {
	return s.Values
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) SetRows(v []map[string]interface{}) *AggregateAppDatabaseRecordsResponseBodyData {
	s.Rows = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) SetSpecs(v []map[string]interface{}) *AggregateAppDatabaseRecordsResponseBodyData {
	s.Specs = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) SetValues(v []interface{}) *AggregateAppDatabaseRecordsResponseBodyData {
	s.Values = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
